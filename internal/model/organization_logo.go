package model

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"slices"
)

const LogoMaxBytes = 512 << 10

const (
	logoMinSide = 16
	logoMaxSide = 4096
)

var (
	ErrLogoTooLarge  = errors.New("the logo is larger than 512 KB")
	ErrLogoType      = errors.New("the logo is not a PNG or JPEG")
	ErrLogoDimension = errors.New("the logo is too small or too large")
)

// logoTypes are the formats accepted. No SVG: it can carry script, and a
// picture served from the apps' own origin would run it.
var logoTypes = []string{"image/png", "image/jpeg"}

const OrganizationLogoPath = "/api/v1/auth/organization/logo"

type OrganizationLogo struct {
	Base

	ContentType string `gorm:"size:32;not null;default:''" json:"content_type"`

	Data []byte `gorm:"not null" json:"-"`

	// Version is a digest of Data, put in the logo's address so a browser can
	// keep it for as long as it likes and still sees a new one at once.
	Version string `gorm:"size:16;not null;default:''" json:"version"`
}

func (OrganizationLogo) TableName() string {
	return "organization_logos"
}

func NewOrganizationLogo(data []byte) (OrganizationLogo, error) {
	contentType, version, err := checkPicture(data)
	if err != nil {
		return OrganizationLogo{}, err
	}

	return OrganizationLogo{ContentType: contentType, Data: data, Version: version}, nil
}

func checkPicture(data []byte) (contentType, version string, err error) {
	if len(data) > LogoMaxBytes {
		return "", "", ErrLogoTooLarge
	}

	contentType = http.DetectContentType(data)
	if !slices.Contains(logoTypes, contentType) {
		return "", "", ErrLogoType
	}

	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", "", ErrLogoType
	}

	for _, side := range []int{config.Width, config.Height} {
		if side < logoMinSide || side > logoMaxSide {
			return "", "", ErrLogoDimension
		}
	}

	digest := sha256.Sum256(data)

	return contentType, hex.EncodeToString(digest[:8]), nil
}
