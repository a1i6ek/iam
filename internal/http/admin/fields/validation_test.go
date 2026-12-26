package fields

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/model"
)

func status(err error) int {
	if fault, ok := errors.AsType[respond.Fault](err); ok {
		return fault.Status
	}

	return 0
}

func TestNewField(t *testing.T) {
	tests := []struct {
		name       string
		request    fieldRequest
		wantStatus int
	}{
		{
			name:    "a plain text field",
			request: fieldRequest{Name: "nickname", Type: "text", rulesRequest: rulesRequest{Label: "Nickname"}},
		},
		{
			name:    "the name is trimmed and lowered",
			request: fieldRequest{Name: "  Nickname  ", Type: "text"},
		},
		{
			name:       "a name that starts with a digit",
			request:    fieldRequest{Name: "1st_name", Type: "text"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "a name with a dash",
			request:    fieldRequest{Name: "nick-name", Type: "text"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "no name at all",
			request:    fieldRequest{Type: "text"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "a type nobody has heard of",
			request:    fieldRequest{Name: "nickname", Type: "blob"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "a rule the type cannot keep",
			request:    fieldRequest{Name: "active", Type: "bool", rulesRequest: rulesRequest{StartsWith: "+"}},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "a label nobody could read",
			request:    fieldRequest{Name: "nickname", Type: "text", rulesRequest: rulesRequest{Label: strings.Repeat("x", 101)}},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := tt.request
			field, err := request.newField()

			if got := status(err); got != tt.wantStatus {
				t.Fatalf("newField() = status %d (%v), want %d", got, err, tt.wantStatus)
			}

			if tt.wantStatus != 0 {
				return
			}

			if field.Name != "nickname" && field.Name != "active" {
				t.Errorf("name = %q, want it trimmed and lowered", field.Name)
			}
		})
	}
}

func TestApplyToFallsBackToTheName(t *testing.T) {
	field := &model.UserField{Name: "phone", Type: model.FieldText}

	request := rulesRequest{Label: "   "}
	if err := request.applyTo(field); err != nil {
		t.Fatalf("applyTo() = %v", err)
	}

	if field.Label != "phone" {
		t.Errorf("label = %q, want %q", field.Label, "phone")
	}
}

func TestApplyToLeavesNameAndType(t *testing.T) {
	field := &model.UserField{Name: "phone", Type: model.FieldText, Label: "Phone"}

	request := rulesRequest{Label: "Phone number"}
	if err := request.applyTo(field); err != nil {
		t.Fatalf("applyTo() = %v", err)
	}

	if field.Name != "phone" || field.Type != model.FieldText {
		t.Errorf("field = %s/%s, want phone/text", field.Name, field.Type)
	}
	if field.Label != "Phone number" {
		t.Errorf("label = %q, want it updated", field.Label)
	}
}

func TestNewFieldAcceptsEveryKnownType(t *testing.T) {
	for _, known := range model.FieldTypes {
		t.Run(string(known), func(t *testing.T) {
			request := fieldRequest{Name: "probe", Type: string(known)}

			if _, err := request.newField(); err != nil {
				t.Errorf("newField() = %v, want it accepted", err)
			}
		})
	}
}
