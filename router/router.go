package router

import (
	"context"
	"github.com/Chuan81/ClickBlog/controllers"
	"github.com/Chuan81/ClickBlog/global"
	"github.com/Chuan81/ClickBlog/middlewares"
	"github.com/gin-gonic/gin"
	"net/http"
	"os"
	"time"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.SetTrustedProxies(nil)
	r.Use(func(c *gin.Context) {
		limit := int64(2 << 20)
		if c.Request.URL.Path == "/api/uploads" {
			limit = 6 << 20
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "same-origin")
	})
	r.GET("/healthz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := global.Db.WithContext(ctx).Exec("SELECT 1").Error; err != nil {
			c.Status(http.StatusServiceUnavailable)
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	api := r.Group("/api")
	auth := middlewares.RequireAuth()
	optional := middlewares.OptionalAuth()
	owner := middlewares.RequireOwner()
	api.Use(func(c *gin.Context) { c.Header("Cache-Control", "no-store") })
	api.GET("/quote", controllers.Quote)
	api.GET("/site", optional, controllers.SiteInfo)
	api.GET("/manage/articles", auth, owner, controllers.GetManagedArticles)
	api.GET("/manage/comments", auth, owner, controllers.ManageComments)
	api.PUT("/manage/comments/:id", auth, owner, controllers.ModerateComment)
	api.DELETE("/manage/comments/:id", auth, owner, controllers.DeleteComment)
	api.GET("/manage/stats", auth, owner, controllers.GetStats)
	api.POST("/auth/login", controllers.Login)
	api.POST("/auth/register", controllers.Register)
	api.GET("/exchangeRates", controllers.GetExchangeRate)
	api.POST("/exchangeRates", auth, owner, controllers.CreateExchangeRate)
	api.POST("/uploads", auth, owner, controllers.UploadImage)
	r.GET("/uploads/:name", controllers.ServeImage)
	a := api.Group("/articles")
	a.GET("", optional, controllers.GetArticles)
	a.POST("", auth, owner, controllers.CreateArticle)
	a.GET("/:id", optional, controllers.GetArticlesByID)
	a.PUT("/:id", auth, owner, controllers.UpdateArticle)
	a.DELETE("/:id", auth, owner, controllers.DeleteArticle)
	a.GET("/:id/comments", controllers.GetComments)
	a.POST("/:id/comments", auth, controllers.CreateComment)
	a.POST("/:id/view", controllers.RecordView)
	a.POST("/:id/like", auth, controllers.LikeArticle)
	a.GET("/:id/like", optional, controllers.GetArticleLikes)
	for _, path := range []string{"/", "/archive", "/about", "/posts/:id"} {
		r.GET(path, controllers.Page)
	}
	r.GET("/rss.xml", controllers.RSS)
	r.GET("/robots.txt", controllers.Robots)
	r.GET("/sitemap.xml", controllers.Sitemap)
	if _, err := os.Stat("web/dist/index.html"); err == nil {
		r.Static("/assets", "web/dist/assets")
		r.StaticFile("/mark.svg", "web/dist/mark.svg")
		for _, path := range []string{"/write", "/edit/:id", "/manage"} {
			r.GET(path, func(c *gin.Context) { c.Header("X-Robots-Tag", "noindex"); c.File("web/dist/index.html") })
		}
	}
	return r
}
