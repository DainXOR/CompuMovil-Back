package middleware

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthRequired is a simple JWT-extracting middleware.
// NOTE: This implementation does NOT validate signatures. It's intended for
// development/testing. Replace with proper JWK verification in production.
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing Authorization header"})
			return
		}

		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid Authorization header"})
			return
		}

		token := parts[1]
		// naive JWT parsing: header.payload.signature
		segs := strings.Split(token, ".")
		if len(segs) < 2 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token format"})
			return
		}

		payloadSeg := segs[1]
		// base64 URL decode (pad if necessary)
		if m := len(payloadSeg) % 4; m != 0 {
			payloadSeg += strings.Repeat("=", 4-m)
		}

		decoded, err := base64.URLEncoding.DecodeString(payloadSeg)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token payload"})
			return
		}

		var claims map[string]interface{}
		if err := json.Unmarshal(decoded, &claims); err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			return
		}

		// prefer `sub` claim, fallback to `user_id`
		var userId string
		if v, ok := claims["sub"]; ok {
			if s, ok := v.(string); ok {
				userId = s
			}
		}
		if userId == "" {
			if v, ok := claims["user_id"]; ok {
				if s, ok := v.(string); ok {
					userId = s
				}
			}
		}

		if userId == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user id not found in token"})
			return
		}

		c.Set("userId", userId)
		c.Next()
	}
}

// GetUserIDFromContext extracts the userId set by the middleware.
func GetUserIDFromContext(c *gin.Context) string {
	if v, ok := c.Get("userId"); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
