package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	CtxUserID   = "userID"
	CtxEmail    = "email"
	CtxFullName = "fullName"
	CtxRole     = "role"
)

// Required validates the Bearer JWT and stashes claims in the request context.
// Reject before any DB lookup — keeps unauthenticated traffic cheap.
func Required(jwt *JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if h == "" || !strings.HasPrefix(h, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}
		claims, err := jwt.Parse(strings.TrimPrefix(h, "Bearer "))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxEmail, claims.Email)
		c.Set(CtxFullName, claims.FullName)
		c.Set(CtxRole, claims.Role)
		c.Next()
	}
}

// AdminOnly is the second wall after Required — every admin route mounts both.
// Returning 404 instead of 403 hides whether the endpoint exists at all.
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get(CtxRole)
		if role != "admin" {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.Next()
	}
}

// CurrentUserID returns the authed user id (empty string if no auth — should
// only happen if the caller forgot to wrap the route in Required).
func CurrentUserID(c *gin.Context) string {
	v, _ := c.Get(CtxUserID)
	s, _ := v.(string)
	return s
}

func CurrentRole(c *gin.Context) string {
	v, _ := c.Get(CtxRole)
	s, _ := v.(string)
	return s
}
