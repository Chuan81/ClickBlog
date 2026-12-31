package controllers

import (
	"net/http"

	"github.com/Chuan81/ClickBlog/global"
	"github.com/Chuan81/ClickBlog/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LikeStatus struct {
	Likes int64 `json:"likes"`
	Liked bool  `json:"liked"`
}

// Both subqueries use the composite primary key beginning with article_id.
const likeColumns = `
    (SELECT COUNT(*) FROM article_likes WHERE article_id = articles.id) AS likes,
    EXISTS (SELECT 1 FROM article_likes WHERE article_id = articles.id AND username = ?) AS liked`

func articlesWithLikes(db *gorm.DB, user string) *gorm.DB {
	const columns = `articles.id, articles.title, articles.preview, articles.content,
        articles.category, articles.author, articles.created_at, ` + effectiveStatus + " AS status, " + likeColumns
	return db.Model(&models.Article{}).Select(columns, user)
}

func GetArticleLikes(c *gin.Context) {
	id, ok := articleID(c)
	if !ok {
		return
	}
	var status LikeStatus
	err := publishedArticles(global.Db).Model(&models.Article{}).Select(likeColumns, c.GetString("username")).
		Where("articles.id = ?", id).Take(&status).Error
	if err != nil {
		articleError(c, err)
		return
	}
	c.JSON(http.StatusOK, status)
}

func LikeArticle(c *gin.Context) {
	user, ok := articleUser(c)
	if !ok {
		return
	}
	id, ok := articleID(c)
	if !ok {
		return
	}
	var status LikeStatus
	err := global.Db.Transaction(func(tx *gorm.DB) error {
		if err := lockArticle(publishedArticles(tx), id); err != nil {
			return err
		}
		like := models.ArticleLike{ArticleID: id, Username: user}
		result := tx.Delete(&like)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			if err := tx.Create(&like).Error; err != nil {
				return err
			}
			status.Liked = true
		}
		return tx.Model(&models.ArticleLike{}).Where("article_id = ?", id).Count(&status.Likes).Error
	})
	if err != nil {
		articleError(c, err)
		return
	}
	c.JSON(http.StatusOK, status)
}
