// Package middleware is what every request passes through, in order:
// metrics, the request log, recovery, security headers, CORS and the body
// limit.
package middleware

import (
	"log/slog"

	"github.com/gin-gonic/gin"
)

func Chain(router string, log *slog.Logger, cors gin.HandlerFunc, https bool) []gin.HandlerFunc {
	return []gin.HandlerFunc{
		Observe(router),
		RequestLogger(log),
		gin.Recovery(),
		SecurityHeaders(https),
		cors,
		BodyLimit(MaxBodyBytes),
	}
}
