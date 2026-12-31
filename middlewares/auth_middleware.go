package middlewares

import (
	"net/http"
	"strings"

	"github.com/Chuan81/ClickBlog/utils"

	"github.com/gin-gonic/gin"
)

func RequireAuth() gin.HandlerFunc { return authenticate(true) }

// OptionalAuth treats missing or expired sessions as anonymous on public routes.
func OptionalAuth() gin.HandlerFunc { return authenticate(false) }

func authenticate(required bool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		fields := strings.Fields(ctx.GetHeader("Authorization"))
		if len(fields) == 2 && strings.EqualFold(fields[0], "Bearer") {
			if username, err := utils.ParseJWT(fields[1]); err == nil {
				ctx.Set("username", username)
				ctx.Next()
				return
			}
		}
		if required {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "请先登录或重新登录"})
			return
		}
		ctx.Next()
	}
}
