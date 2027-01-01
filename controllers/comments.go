package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Chuan81/ClickBlog/global"
	"github.com/Chuan81/ClickBlog/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type commentResponse struct {
	models.Comment
	ArticleTitle string `json:"articleTitle"`
}

// Resolve the current title and visibility even for previously approved comments.
func visibleArticleComments(db *gorm.DB) *gorm.DB {
	return publishedArticles(db.Model(&models.Comment{}).
		Select("comments.*, articles.title AS article_title").
		Joins("JOIN articles ON articles.id = comments.article_id AND articles.deleted_at IS NULL"))
}

func commentError(c *gin.Context, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "评论不存在"})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": "评论操作失败"})
}

func listComments(c *gin.Context, db *gorm.DB) {
	comments := make([]commentResponse, 0)
	if err := db.Order("comments.created_at DESC, comments.id DESC").Find(&comments).Error; err != nil {
		commentError(c, err)
		return
	}
	c.JSON(http.StatusOK, comments)
}

func GetComments(c *gin.Context) {
	id, ok := articleID(c)
	if !ok {
		return
	}
	if err := publishedArticles(global.Db).Select("id").Take(&models.Article{}, id).Error; err != nil {
		articleError(c, err)
		return
	}
	listComments(c, visibleArticleComments(global.Db).Where("comments.article_id = ? AND comments.status = ?", id, "approved"))
}

func ManageComments(c *gin.Context) {
	listComments(c, visibleArticleComments(global.Db))
}

func CreateComment(c *gin.Context) {
	user, ok := articleUser(c)
	if !ok {
		return
	}
	id, ok := articleID(c)
	if !ok {
		return
	}
	var input struct {
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "评论格式无效"})
		return
	}
	content := strings.TrimSpace(input.Content)
	if content == "" || utf8.RuneCountInString(content) > 500 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "评论须为 1 至 500 个字符"})
		return
	}
	result := commentResponse{Comment: models.Comment{ArticleID: id, Author: user, Content: content, Status: "pending"}}
	err := global.Db.Transaction(func(tx *gorm.DB) error {
		var article models.Article
		if err := publishedArticles(tx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("title").Take(&article, id).Error; err != nil {
			return err
		}
		result.ArticleTitle = article.Title
		return tx.Create(&result.Comment).Error
	})
	if err != nil {
		articleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

func commentID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "评论编号无效"})
		return 0, false
	}
	return uint(id), true
}

func ModerateComment(c *gin.Context) {
	id, ok := commentID(c)
	if !ok {
		return
	}
	var input struct {
		Status string `json:"status" binding:"required,oneof=approved rejected"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "审核状态无效"})
		return
	}
	var result commentResponse
	err := global.Db.Transaction(func(tx *gorm.DB) error {
		if err := visibleArticleComments(tx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("comments.id = ?", id).Take(&result).Error; err != nil {
			return err
		}
		return tx.Model(&result.Comment).Update("status", input.Status).Error
	})
	if err != nil {
		commentError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func DeleteComment(c *gin.Context) {
	id, ok := commentID(c)
	if !ok {
		return
	}
	articles := publishedArticles(global.Db.Model(&models.Article{})).Select("id")
	result := global.Db.Where("article_id IN (?)", articles).Delete(&models.Comment{}, id)
	if result.Error != nil {
		commentError(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		commentError(c, gorm.ErrRecordNotFound)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id})
}
