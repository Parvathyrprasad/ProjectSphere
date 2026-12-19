package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorEnvelope struct {
	Error ErrorDetail `json:"error"`
}

// WriteError sends a consistent JSON error response.
func WriteError(
	c *gin.Context,
	status int,
	code string,
	message string,
) {
	c.AbortWithStatusJSON(status, ErrorEnvelope{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}

// BadRequest represents an invalid request.
func BadRequest(c *gin.Context, message string) {
	WriteError(c, http.StatusBadRequest, "BAD_REQUEST", message)
}

// Unauthorized represents an authentication failure.
func Unauthorized(c *gin.Context, message string) {
	WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", message)
}

// Forbidden represents an authorization failure.
func Forbidden(c *gin.Context, message string) {
	WriteError(c, http.StatusForbidden, "FORBIDDEN", message)
}

// NotFound represents a missing resource.
func NotFound(c *gin.Context, message string) {
	WriteError(c, http.StatusNotFound, "NOT_FOUND", message)
}

// InternalServerError represents an unexpected server failure.
func InternalServerError(c *gin.Context) {
	WriteError(
		c,
		http.StatusInternalServerError,
		"INTERNAL_SERVER_ERROR",
		"An unexpected error occurred",
	)
}
