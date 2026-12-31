package middlewares

import (
	"net/http"

	"github.com/Chuan81/ClickBlog/config"
	"github.com/gin-gonic/gin"
)

func RequireOwner() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !config.IsOwner(ctx.GetString("username")) {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "仅站主可执行此操作"})
			return
		}
		ctx.Next()
	}
}
