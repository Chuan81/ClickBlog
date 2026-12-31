package controllers

import (
	"encoding/json"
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

// 省略状态时，创建文章默认发布，编辑文章保留原状态。
type articleStatus string

func (s *articleStatus) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if value != "draft" && value != "published" {
		return errors.New("文章状态无效")
	}
	*s = articleStatus(value)
	return nil
}

type ArticleFields struct {
	Status   articleStatus `json:"status"`
	Title    string        `json:"title"`
	Preview  string        `json:"preview"`
	Content  string        `json:"content"`
	Category string        `json:"category" binding:"oneof=技术 设计 随笔"`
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "请检查文章格式、分类和状态"})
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

func articleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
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
	if fields.Status == "" {
		fields.Status = "published"
	}
	article := models.Article{
		Status: string(fields.Status),
		Title:  fields.Title, Preview: fields.Preview, Content: fields.Content,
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

// 旧文章可能没有状态值。
const effectiveStatus = "COALESCE(NULLIF(articles.status, ''), 'published')"

func publishedArticles(db *gorm.DB) *gorm.DB {
	return db.Where(effectiveStatus+" = ?", "published")
}

func GetArticles(c *gin.Context) {
	listArticles(c, publishedArticles(global.Db))
}

func GetManagedArticles(c *gin.Context) {
	listArticles(c, global.Db)
}

func listArticles(c *gin.Context, db *gorm.DB) {
	articles := make([]articleResponse, 0)
	err := articlesWithLikes(db, c.GetString("username")).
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
	if err := articlesWithLikes(publishedArticles(global.Db), c.GetString("username")).Take(&article, id).Error; err != nil {
		articleError(c, err)
		return
	}
	c.JSON(http.StatusOK, article)
}

// Serialize changes to an article and its likes on the same row.
func lockArticle(tx *gorm.DB, id uint) error {
	return tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Take(&models.Article{}, id).Error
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
		if err := lockArticle(tx, id); err != nil {
			return err
		}
		columns := []string{"Title", "Preview", "Content", "Category", "UpdatedAt"}
		if fields.Status != "" {
			columns = append(columns, "Status")
		}
		err := tx.Model(&models.Article{}).Where("id = ?", id).
			Select(columns).Updates(fields).Error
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
	if _, ok := articleUser(c); !ok {
		return
	}
	id, ok := articleID(c)
	if !ok {
		return
	}
	err := global.Db.Transaction(func(tx *gorm.DB) error {
		if err := lockArticle(tx, id); err != nil {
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
