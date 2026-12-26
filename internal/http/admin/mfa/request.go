package mfa

import (
	"encoding/json"

	"github.com/gin-gonic/gin"
)

type codeRequest struct {
	Code string `json:"code" binding:"required,max=32"`
}

type optionalCodeRequest struct {
	Code string `json:"code" binding:"max=32"`
}

func bindOptional(c *gin.Context, into *optionalCodeRequest) error {
	if c.Request.ContentLength == 0 {
		return nil
	}
	return c.ShouldBindJSON(into)
}

type passkeyRequest struct {
	Label    string          `json:"label" binding:"max=100"`
	Response json.RawMessage `json:"response" binding:"required"`
}
