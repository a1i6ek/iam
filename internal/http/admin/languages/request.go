package languages

import (
	"net/http"

	"github.com/a1i6ek/iam/internal/http/respond"
	"github.com/a1i6ek/iam/internal/http/validate"
	"github.com/a1i6ek/iam/internal/model"
)

const targetType = "language"

var (
	codeTaken          = respond.Define(http.StatusConflict, "language_code_taken", respond.Admin)
	nothingToCopy      = respond.Define(http.StatusBadRequest, "language_copy_missing", respond.Admin)
	keepADefault       = respond.Define(http.StatusBadRequest, "language_default_required", respond.Admin)
	defaultStays       = respond.Define(http.StatusBadRequest, "language_default_protected", respond.Admin)
	baseStays          = respond.Define(http.StatusBadRequest, "language_base_protected", respond.Admin)
	shippedStays       = respond.Define(http.StatusBadRequest, "language_built_in", respond.Admin)
	noSuchApp          = respond.Define(http.StatusNotFound, "translation_app_not_found", respond.Admin)
	translationTooLong = respond.Define(http.StatusBadRequest, "translation_too_long", respond.Admin)
)

func init() {
	validate.Register("languagetag", func(value string) bool {
		return (model.Language{Code: value, Name: "-", NativeName: "-"}).Validate() == nil
	})
}

type createRequest struct {
	Code       string `json:"code" validate:"required,max=16,languagetag"`
	Name       string `json:"name" validate:"required,max=64"`
	NativeName string `json:"native_name" validate:"required,max=64"`
	IsEnabled  *bool  `json:"is_enabled"`
	IsDefault  *bool  `json:"is_default"`
	CopyFrom   string `json:"copy_from"`
}

type languageRequest struct {
	Name       *string `json:"name" validate:"omitnil,min=1,max=64"`
	NativeName *string `json:"native_name" validate:"omitnil,min=1,max=64"`
	IsEnabled  *bool   `json:"is_enabled"`
	IsDefault  *bool   `json:"is_default"`
	Position   *int    `json:"position" validate:"omitnil,min=0"`
}

type translationRequest struct {
	Messages map[string]string `json:"messages" validate:"required"`
}
