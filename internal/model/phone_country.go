package model

import (
	"slices"

	"github.com/nyaruka/phonenumbers"
)

var phoneCountries = func() []string {
	regions := make([]string, 0, 250)
	for region := range phonenumbers.GetSupportedRegions() {
		regions = append(regions, region)
	}
	slices.Sort(regions)
	return regions
}()

func IsPhoneCountry(code string) bool {
	_, found := slices.BinarySearch(phoneCountries, code)
	return found
}

func PhoneCountry(number string) string {
	parsed, err := phonenumbers.Parse(number, "")
	if err != nil {
		return ""
	}
	region := phonenumbers.GetRegionCodeForNumber(parsed)
	if region == phonenumbers.UNKNOWN_REGION || region == "001" {
		return ""
	}
	return region
}
