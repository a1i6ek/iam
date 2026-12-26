package validate

import (
	"errors"
	"net/http"
	"testing"

	"github.com/a1i6ek/iam/internal/http/respond"
)

func fault(err error) (respond.Fault, bool) {
	var f respond.Fault
	ok := errors.As(err, &f)

	return f, ok
}

type probe struct {
	Email string `json:"email" validate:"required,email"`
	Name  string `json:"name" validate:"max=4"`
	Kind  string `json:"kind" validate:"omitempty,oneof=one two"`
}

func TestStruct(t *testing.T) {
	tests := []struct {
		name       string
		value      probe
		want       string // the message, or "" when the value is fine
		wantCode   string
		wantParams map[string]any
	}{
		{
			name:  "everything in order",
			value: probe{Email: "a@b.com", Name: "Mira", Kind: "one"},
		},
		{
			name:       "a missing field",
			value:      probe{Name: "Mira"},
			want:       "email is required.",
			wantCode:   "validation.required",
			wantParams: map[string]any{"field": "email"},
		},
		{
			name:       "something that is not an address",
			value:      probe{Email: "not-an-address"},
			want:       "email must be an email address.",
			wantCode:   "validation.email",
			wantParams: map[string]any{"field": "email"},
		},
		{
			name:       "too long",
			value:      probe{Email: "a@b.com", Name: "Mirabel"},
			want:       "name must be at most 4 characters.",
			wantCode:   "validation.max",
			wantParams: map[string]any{"field": "name", "max": "4"},
		},
		{
			name:       "not one of the values allowed",
			value:      probe{Email: "a@b.com", Kind: "three"},
			want:       "kind must be one of: one, two.",
			wantCode:   "validation.oneof",
			wantParams: map[string]any{"field": "kind", "values": "one, two"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Struct(tt.value)

			if tt.want == "" {
				if err != nil {
					t.Fatalf("Struct() = %v, want nothing", err)
				}
				return
			}

			broken, ok := fault(err)
			if !ok {
				t.Fatalf("Struct() = %v, want a respond.Fault", err)
			}

			if broken.Status != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", broken.Status)
			}
			if broken.Message != tt.want {
				t.Errorf("message = %q, want %q", broken.Message, tt.want)
			}
			if broken.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", broken.Code, tt.wantCode)
			}
			for name, want := range tt.wantParams {
				if broken.Params[name] != want {
					t.Errorf("params[%s] = %v, want %v", name, broken.Params[name], want)
				}
			}
		})
	}
}

func TestStructNamesAFieldWithoutATag(t *testing.T) {
	type untagged struct {
		Reference string `validate:"required"`
	}

	broken, ok := fault(Struct(untagged{}))
	if !ok {
		t.Fatal("want a respond.Fault")
	}

	if broken.Message != "Reference is required." {
		t.Errorf("message = %q, want %q", broken.Message, "Reference is required.")
	}
}

func TestRegister(t *testing.T) {
	Register("shouty", func(value string) bool {
		return value == "LOUD"
	})

	type probe struct {
		Word string `json:"word" validate:"shouty"`
	}

	if err := Struct(probe{Word: "LOUD"}); err != nil {
		t.Fatalf("Struct() = %v, want it accepted", err)
	}

	broken, ok := fault(Struct(probe{Word: "quiet"}))
	if !ok {
		t.Fatal("want a respond.Fault")
	}

	if broken.Code != "validation.shouty" || broken.Params["field"] != "word" {
		t.Errorf("fault = %q %v, want validation.shouty naming word", broken.Code, broken.Params)
	}
}

func TestStructRefusesToBlameTheCaller(t *testing.T) {
	err := Struct("not a struct")

	if err == nil {
		t.Fatal("Struct() = nothing, want an error")
	}

	if _, ok := fault(err); ok {
		t.Errorf("Struct() = %v, want it not to be a Fault", err)
	}
}

func TestFlag(t *testing.T) {
	yes, no := true, false

	if !Flag(nil, true) || Flag(nil, false) {
		t.Error("Flag(nil, current) should be current")
	}
	if !Flag(&yes, false) || Flag(&no, true) {
		t.Error("Flag(sent, current) should be what was sent")
	}
}

func TestText(t *testing.T) {
	sent := func(value string) *string { return &value }

	tests := []struct {
		name    string
		sent    *string
		current string
		want    string
	}{
		{name: "nothing sent keeps what is stored", sent: nil, current: "Acme", want: "Acme"},
		{name: "a value sent replaces it", sent: sent("Acme Inc"), current: "Acme", want: "Acme Inc"},
		{name: "a value is trimmed", sent: sent("  Acme  "), current: "", want: "Acme"},
		{name: "an empty string clears the field", sent: sent(""), current: "Acme", want: ""},
		{name: "spaces alone clear it too", sent: sent("   "), current: "Acme", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Text(tt.sent, tt.current); got != tt.want {
				t.Errorf("Text() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLower(t *testing.T) {
	sent := func(value string) *string { return &value }

	if got := Lower(sent("  Example.COM "), ""); got != "example.com" {
		t.Errorf("Lower() = %q, want it trimmed and lower case", got)
	}
	if got := Lower(nil, "Example.COM"); got != "example.com" {
		t.Errorf("Lower(nil, current) = %q, want the stored value lower case", got)
	}
}

func TestNumber(t *testing.T) {
	sent := func(value int) *int { return &value }

	if got := Number(nil, 587); got != 587 {
		t.Errorf("Number(nil, current) = %d, want 587", got)
	}
	if got := Number(sent(465), 587); got != 465 {
		t.Errorf("Number() = %d, want what was sent", got)
	}
	if got := Number(sent(0), 587); got != 0 {
		t.Errorf("Number() = %d, want the zero that was sent", got)
	}
}
