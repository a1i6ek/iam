package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/iam/internal/http/respond"
)

const MaxBodyBytes = 1 << 20

var BodyTooLarge = respond.Define(http.StatusRequestEntityTooLarge, "body_too_large", respond.Both)

func BodyLimit(max int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > max {
			respond.Abort(c, BodyTooLarge)
			return
		}

		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max)

		c.Next()
	}
}
