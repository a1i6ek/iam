package model

import (
	"slices"
	"strings"
)

// How a person proved who they are, as an ID token's amr claim says it (RFC
// 8176). A session keeps the methods its sign-in used; mfa is worked out from
// them.
const (
	AMRPassword     = "pwd"
	AMROneTimeCode  = "otp"
	AMRHardwareKey  = "hwk"
	AMRSoftwareKey  = "swk"
	AMRUserPresence = "user"
	AMRMultiFactor  = "mfa"
)

const MethodSecondFactor = "second_factor"

const methodSocialPrefix = "social:"

func SocialMethod(slug string) string {
	return methodSocialPrefix + slug
}

func SocialProviderOf(methods []string) string {
	for _, method := range methods {
		if slug, ok := strings.CutPrefix(method, methodSocialPrefix); ok {
			return slug
		}
	}
	return ""
}

var amrKind = map[string]string{
	AMRPassword:     "knowledge",
	AMROneTimeCode:  "possession",
	AMRHardwareKey:  "possession",
	AMRSoftwareKey:  "possession",
	AMRUserPresence: "verification",
}

func AMR(methods []string) []string {
	out := []string{}
	for _, method := range methods {
		if _, ok := amrKind[method]; ok && !slices.Contains(out, method) {
			out = append(out, method)
		}
	}
	if len(out) == 0 {
		return nil
	}
	if ProvedSecondFactor(methods) {
		out = append(out, AMRMultiFactor)
	}
	return out
}

func ProvedSecondFactor(methods []string) bool {
	return slices.Contains(methods, MethodSecondFactor)
}

func PasskeyAMR(backupEligible, userVerified bool) []string {
	proved := []string{AMRHardwareKey}
	if backupEligible {
		proved[0] = AMRSoftwareKey
	}
	if userVerified {
		proved = append(proved, AMRUserPresence)
	}
	return proved
}

func WithSecondFactor(methods []string, proved ...string) StringList {
	out := slices.Clone(StringList(methods))
	for _, method := range append(slices.Clone(proved), MethodSecondFactor) {
		if method != "" && !slices.Contains(out, method) {
			out = append(out, method)
		}
	}
	return out
}

// The ways in a sign-in is counted under, by the first method it proved.
const (
	SignInByPassword = "password"
	SignInByCode     = "code"
	SignInByPasskey  = "passkey"
	SignInBySocial   = "social"
)

// SignInRecord is what the activity log keeps of how a sign-in proved
// itself: the way in, the social provider's slug for that way, and whether
// a second factor was met. Names only, never what was typed or sent.
func SignInRecord(methods []string) map[string]any {
	record := map[string]any{}
	for _, method := range methods {
		way := ""
		switch {
		case method == AMRPassword:
			way = SignInByPassword
		case method == AMROneTimeCode:
			way = SignInByCode
		case method == AMRHardwareKey || method == AMRSoftwareKey:
			way = SignInByPasskey
		case strings.HasPrefix(method, methodSocialPrefix):
			way = SignInBySocial
			record["provider"] = strings.TrimPrefix(method, methodSocialPrefix)
		}
		if way != "" {
			record["method"] = way
			break
		}
	}
	if ProvedSecondFactor(methods) {
		record["two_step"] = true
	}
	if len(record) == 0 {
		return nil
	}
	return record
}
