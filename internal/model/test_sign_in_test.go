package model

import (
	"fmt"
	"testing"
)

// A list is held to exactly the form a sign-in compares, so nothing listed
// can match more, or other, than it says.
func TestTestNumbersAndAddressesAreWhatASignInCompares(t *testing.T) {
	tooMany := make([]string, MaxTestIdentifiers+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("+99670000%04d", i)
	}

	tests := []struct {
		name      string
		numbers   []string
		addresses []string
		ok        bool
	}{
		{name: "none", ok: true},
		{name: "a number in E.164 and an address in lower case", numbers: []string{"+996700000001"}, addresses: []string{"dev@example.com"}, ok: true},
		{name: "a number with spaces", numbers: []string{"+996 700 000 001"}},
		{name: "a number with no country code", numbers: []string{"0700000001"}},
		{name: "an address as a number", numbers: []string{"dev@example.com"}},
		{name: "a number twice", numbers: []string{"+996700000001", "+996700000001"}},
		{name: "too many numbers", numbers: tooMany},
		{name: "an address in capitals", addresses: []string{"Dev@example.com"}},
		{name: "an address with a name", addresses: []string{"Dev <dev@example.com>"}},
		{name: "a number as an address", addresses: []string{"+996700000001"}},
		{name: "an address twice", addresses: []string{"dev@example.com", "dev@example.com"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			phone := DefaultPhoneSettings()
			phone.TestNumbers = tt.numbers
			mail := DefaultMailSettings()
			mail.TestAddresses = tt.addresses

			phoneErr, mailErr := phone.Validate(), mail.Validate()
			if ok := phoneErr == nil && mailErr == nil; ok != tt.ok {
				t.Errorf("Validate() = %v, %v; want ok = %v", phoneErr, mailErr, tt.ok)
			}
		})
	}
}

func TestOnlyWhatIsListedIsATestNumberOrAddress(t *testing.T) {
	phone := PhoneSettings{TestNumbers: []string{"+996700000001"}}
	mail := MailSettings{TestAddresses: []string{"dev@example.com"}}

	tests := []struct {
		name string
		got  bool
		want bool
	}{
		{name: "the listed number", got: phone.IsTestNumber("+996700000001"), want: true},
		{name: "another number", got: phone.IsTestNumber("+996700000002")},
		{name: "no number", got: phone.IsTestNumber("")},
		{name: "the listed address", got: mail.IsTestAddress("dev@example.com"), want: true},
		{name: "the listed address in capitals", got: mail.IsTestAddress(" DEV@example.com "), want: true},
		{name: "another address", got: mail.IsTestAddress("other@example.com")},
		{name: "no address", got: mail.IsTestAddress("")},
		{name: "nothing listed", got: DefaultPhoneSettings().IsTestNumber("+996700000001")},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}
