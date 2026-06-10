package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"moneynote/internal/service"
)

// Auth rejects requests without a valid bearer token.
func Auth(auth *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		token, found := strings.CutPrefix(header, "Bearer ")
		if !found || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "error": "缺少认证令牌"})
			return
		}
		claims, err := auth.ParseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "error": "认证令牌无效或已过期"})
			return
		}
		if claims.MemberID != 0 {
			c.Set("memberId", claims.MemberID)
		}
		c.Next()
	}
}
