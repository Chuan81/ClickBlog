package router

import (
	"github.com/Chuan81/ClickBlog/controllers"
	"github.com/Chuan81/ClickBlog/middlewares"
	"github.com/gin-gonic/gin"
	"net/http"
	"os"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.SetTrustedProxies(nil)
	r.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20)
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "same-origin")
	})
	api := r.Group("/api")
	auth := middlewares.RequireAuth()
	optional := middlewares.OptionalAuth()
	api.POST("/auth/login", controllers.Login)
	api.POST("/auth/register", controllers.Register)
	api.GET("/exchangeRates", controllers.GetExchangeRate)
	api.POST("/exchangeRates", auth, controllers.CreateExchangeRate)
	a := api.Group("/articles")
	a.GET("", optional, controllers.GetArticles)
	a.POST("", auth, controllers.CreateArticle)
	a.GET("/:id", optional, controllers.GetArticlesByID)
	a.PUT("/:id", auth, controllers.UpdateArticle)
	a.DELETE("/:id", auth, controllers.DeleteArticle)
	a.POST("/:id/like", auth, controllers.LikeArticle)
	a.GET("/:id/like", optional, controllers.GetArticleLikes)
	if _, err := os.Stat("web/dist/index.html"); err == nil {
		r.Static("/assets", "web/dist/assets")
		r.StaticFile("/mark.svg", "web/dist/mark.svg")
		r.StaticFile("/", "web/dist/index.html")
	}
	return r
}
