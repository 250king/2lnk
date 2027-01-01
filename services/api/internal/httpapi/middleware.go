package httpapi

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const userIDContextKey = "userID"

// requireUserID trusts the X-User-Id header injected by the API Gateway.
// The API must not be exposed directly to the public internet; the gateway
// must strip any client-supplied X-User-Id before forwarding requests.
func requireUserID() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := strings.TrimSpace(c.GetHeader("X-User-Id"))
		if userID == "" || len(userID) > maxUserIDLength {
			respondError(c, http.StatusUnauthorized, "unauthorized", "X-User-Id header is required")
			return
		}
		c.Set(userIDContextKey, userID)
		c.Next()
	}
}

func currentUserID(c *gin.Context) string {
	value, ok := c.Get(userIDContextKey)
	if !ok {
		return ""
	}
	userID, _ := value.(string)
	return userID
}
