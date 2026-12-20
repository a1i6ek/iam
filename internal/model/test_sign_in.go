package model

import (
	"fmt"
	"slices"
)

// Test numbers (PhoneSettings.TestNumbers) and test addresses
// (MailSettings.TestAddresses) sign in with the fixed code
// (DevelopmentOTPCode) and are sent nothing, so developers can sign in to
// their own accounts all day without a code being paid for. Only what the
// panel lists: every other number and address is sent a random code. The
// code is still single use, counted and throttled.

// MaxTestIdentifiers bounds each list: a few developers' accounts, not a way
// round sending codes.
const MaxTestIdentifiers = 20

// IsTestNumber says whether a number in E.164 form is one the panel listed.
func (p PhoneSettings) IsTestNumber(number string) bool {
	return number != "" && slices.Contains(p.TestNumbers, number)
}

// IsTestAddress says whether an address is one the panel listed.
func (m MailSettings) IsTestAddress(email string) bool {
	email = NormalizeEmail(email)
	return email != "" && slices.Contains(m.TestAddresses, email)
}

// TestNumberList is the list never nil, for the panel.
func (p PhoneSettings) TestNumberList() []string {
	if p.TestNumbers == nil {
		return []string{}
	}
	return p.TestNumbers
}

// TestAddressList is the list never nil, for the panel.
func (m MailSettings) TestAddressList() []string {
	if m.TestAddresses == nil {
		return []string{}
	}
	return m.TestAddresses
}

// checkTestIdentifiers holds a list to the form ParseIdentifier gives the
// kind it names, so what is listed is exactly what a sign-in compares.
func checkTestIdentifiers(field string, kind IdentifierKind, listed []string, example string) error {
	if len(listed) > MaxTestIdentifiers {
		return fmt.Errorf("%s holds at most %d", field, MaxTestIdentifiers)
	}
	seen := map[string]bool{}
	for _, one := range listed {
		parsed, normalized, err := ParseIdentifier(one)
		if err != nil || parsed != kind || normalized != one {
			return fmt.Errorf("%s: %q is not one, written as %s", field, one, example)
		}
		if seen[one] {
			return fmt.Errorf("%s lists %s twice", field, one)
		}
		seen[one] = true
	}
	return nil
}
