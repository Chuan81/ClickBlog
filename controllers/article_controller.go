package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Chuan81/ClickBlog/global"
	"github.com/Chuan81/ClickBlog/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ArticleFields struct {
	Title    string `json:"title"`
	Preview  string `json:"preview"`
	Content  string `json:"content"`
	Category string `json:"category" binding:"oneof=技术 设计 随笔"`
}

type articleResponse struct {
	ID uint `json:"id"`
	ArticleFields
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"createdAt"`
	LikeStatus
}

func bindArticle(c *gin.Context) (ArticleFields, bool) {
	var fields ArticleFields
	if err := c.ShouldBindJSON(&fields); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请检查文章格式和分类"})
		return fields, false
	}
	fields.Title = strings.TrimSpace(fields.Title)
	if fields.Title == "" || strings.TrimSpace(fields.Content) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "标题和正文不能为空"})
		return fields, false
	}
	return fields, true
}

func articleID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文章编号无效"})
		return 0, false
	}
	return uint(id), true
}

func articleUser(c *gin.Context) (string, bool) {
	user := c.GetString("username")
	if strings.TrimSpace(user) == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return "", false
	}
	return user, true
}

var errNotAuthor = errors.New("只有作者可以修改或删除文章")

func articleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
	case errors.Is(err, errNotAuthor):
		c.JSON(http.StatusForbidden, gin.H{"error": errNotAuthor.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "文章操作失败"})
	}
}

func CreateArticle(c *gin.Context) {
	user, ok := articleUser(c)
	if !ok {
		return
	}
	fields, ok := bindArticle(c)
	if !ok {
		return
	}
	article := models.Article{
		Title: fields.Title, Preview: fields.Preview, Content: fields.Content,
		Category: fields.Category, Author: user,
	}
	if err := global.Db.Create(&article).Error; err != nil {
		articleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, articleResponse{
		ID: article.ID, ArticleFields: fields, Author: user, CreatedAt: article.CreatedAt,
	})
}

func GetArticles(c *gin.Context) {
	articles := make([]articleResponse, 0)
	err := articlesWithLikes(global.Db, c.GetString("username")).
		Order("articles.created_at DESC, articles.id DESC").Find(&articles).Error
	if err != nil {
		articleError(c, err)
		return
	}
	c.JSON(http.StatusOK, articles)
}

func GetArticlesByID(c *gin.Context) {
	id, ok := articleID(c)
	if !ok {
		return
	}
	var article articleResponse
	if err := articlesWithLikes(global.Db, c.GetString("username")).Take(&article, id).Error; err != nil {
		articleError(c, err)
		return
	}
	c.JSON(http.StatusOK, article)
}

// Serialize changes to an article and its likes on the same row.
func lockArticle(tx *gorm.DB, id uint, owner string) error {
	var article models.Article
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id", "author").Take(&article, id).Error; err != nil {
		return err
	}
	if owner != "" && article.Author != owner {
		return errNotAuthor
	}
	return nil
}

func UpdateArticle(c *gin.Context) {
	user, ok := articleUser(c)
	if !ok {
		return
	}
	id, ok := articleID(c)
	if !ok {
		return
	}
	fields, ok := bindArticle(c)
	if !ok {
		return
	}
	var article articleResponse
	err := global.Db.Transaction(func(tx *gorm.DB) error {
		if err := lockArticle(tx, id, user); err != nil {
			return err
		}
		err := tx.Model(&models.Article{}).Where("id = ?", id).
			Select("Title", "Preview", "Content", "Category", "UpdatedAt").Updates(fields).Error
		if err != nil {
			return err
		}
		return articlesWithLikes(tx, user).Take(&article, id).Error
	})
	if err != nil {
		articleError(c, err)
		return
	}
	c.JSON(http.StatusOK, article)
}

func DeleteArticle(c *gin.Context) {
	user, ok := articleUser(c)
	if !ok {
		return
	}
	id, ok := articleID(c)
	if !ok {
		return
	}
	err := global.Db.Transaction(func(tx *gorm.DB) error {
		if err := lockArticle(tx, id, user); err != nil {
			return err
		}
		if err := tx.Where("article_id = ?", id).Delete(&models.ArticleLike{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Article{}, id).Error
	})
	if err != nil {
		articleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id})
}
