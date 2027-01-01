package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func respondError(c *gin.Context, status int, code, message string) {
	body := gin.H{"error": code}
	if message != "" {
		body["message"] = message
	}
	c.AbortWithStatusJSON(status, body)
}

func respondInternalError(c *gin.Context, logger *slog.Logger, operation string, err error) {
	if logger != nil {
		logger.Error(operation, "error", err)
	}
	respondError(c, http.StatusInternalServerError, "internal_error", "internal server error")
}
