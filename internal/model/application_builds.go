package model

import (
	"fmt"
	"regexp"
)

type AndroidApp struct {
	PackageName  string   `json:"package_name"`
	Fingerprints []string `json:"sha256_cert_fingerprints"`
}

type AndroidApps []AndroidApp

const MaxAppBuilds = 10

func (a Application) checkAppBuilds() error {
	if len(a.IOSAppIDs) > MaxAppBuilds || len(a.AndroidApps) > MaxAppBuilds {
		return fmt.Errorf("at most %d iOS app IDs and %d Android packages", MaxAppBuilds, MaxAppBuilds)
	}
	for _, id := range a.IOSAppIDs {
		if !iosAppIDPattern.MatchString(id) {
			return fmt.Errorf("%q is not an iOS app ID: the team ID, a dot, and the bundle ID (ABCDE12345.com.example.app)", id)
		}
	}
	for _, app := range a.AndroidApps {
		if !androidPackagePattern.MatchString(app.PackageName) {
			return fmt.Errorf("%q is not an Android package name", app.PackageName)
		}
		if len(app.Fingerprints) == 0 || len(app.Fingerprints) > MaxAppBuilds {
			return fmt.Errorf("%s needs between 1 and %d certificate fingerprints", app.PackageName, MaxAppBuilds)
		}
		for _, fingerprint := range app.Fingerprints {
			if !fingerprintPattern.MatchString(fingerprint) {
				return fmt.Errorf("%q is not a SHA-256 certificate fingerprint (32 hex pairs separated by colons)", fingerprint)
			}
		}
	}
	return nil
}

var (
	iosAppIDPattern       = regexp.MustCompile(`^[A-Z0-9]{10}\.[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)*$`)
	androidPackagePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*(\.[a-zA-Z][a-zA-Z0-9_]*)+$`)
	fingerprintPattern    = regexp.MustCompile(`^[0-9A-F]{2}(:[0-9A-F]{2}){31}$`)
)
