package controllers

import (
	"net/http"
	"time"

	"github.com/Chuan81/ClickBlog/global"
	"github.com/Chuan81/ClickBlog/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RecordView(c *gin.Context) {
	id, ok := articleID(c)
	if !ok {
		return
	}
	db := global.Db.WithContext(c.Request.Context())
	// INSERT ... SELECT keeps publication checks and the increment in one statement.
	source := publishedArticles(db.Model(&models.Article{})).
		Select("articles.id, ?, 1", time.Now().UTC().Format(time.DateOnly)).
		Where("articles.id = ?", id)
	conflict := " ON CONFLICT(article_id, day) DO UPDATE SET views = views + 1"
	if db.Dialector.Name() == "mysql" {
		conflict = " ON DUPLICATE KEY UPDATE views = article_views.views + 1"
	}
	result := db.Exec("INSERT INTO article_views (article_id, day, views) ?"+conflict, source)
	if result.Error != nil {
		articleError(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		articleError(c, gorm.ErrRecordNotFound)
		return
	}
	c.Status(http.StatusNoContent)
}

type dailyViews struct {
	Date  string `json:"date"`
	Views int64  `json:"views"`
}

type topArticle struct {
	ID    uint   `json:"id"`
	Title string `json:"title"`
	Views int64  `json:"views"`
}

type viewStats struct {
	Total int64         `json:"total"`
	Today int64         `json:"today"`
	Daily [7]dailyViews `json:"daily"`
	Top   []topArticle  `json:"top"`
}

func GetStats(c *gin.Context) {
	var stats viewStats
	now := time.Now().UTC()
	for i := range stats.Daily {
		stats.Daily[i].Date = now.AddDate(0, 0, i-6).Format(time.DateOnly)
	}
	err := global.Db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.ArticleView{}).Select("COALESCE(SUM(views), 0)").Scan(&stats.Total).Error; err != nil {
			return err
		}
		var days []dailyViews
		if err := tx.Model(&models.ArticleView{}).Select("day AS date, SUM(views) AS views").
			Where("day BETWEEN ? AND ?", stats.Daily[0].Date, stats.Daily[6].Date).
			Group("day").Scan(&days).Error; err != nil {
			return err
		}
		for _, day := range days {
			for i := range stats.Daily {
				if stats.Daily[i].Date == day.Date {
					stats.Daily[i] = day
					break
				}
			}
		}
		stats.Today = stats.Daily[6].Views
		// Only rank articles that still have a public link.
		return publishedArticles(tx.Model(&models.Article{})).
			Select("article_views.article_id AS id, articles.title, SUM(article_views.views) AS views").
			Joins("JOIN article_views ON articles.id = article_views.article_id").
			Group("article_views.article_id, articles.title").
			Order("SUM(article_views.views) DESC, article_views.article_id ASC").
			Limit(5).Find(&stats.Top).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取浏览统计失败"})
		return
	}
	c.JSON(http.StatusOK, stats)
}
