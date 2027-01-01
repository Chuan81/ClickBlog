package controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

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
	Tags     []string      `json:"tags" gorm:"type:text;serializer:json"`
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
	if fields.Tags != nil {
		tags := make([]string, 0, 8)
		for _, raw := range fields.Tags {
			tag := strings.TrimSpace(raw)
			if tag == "" || hasTag(tags, tag) {
				continue
			}
			if len(tags) == 8 || utf8.RuneCountInString(tag) > 24 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "最多添加 8 个标签，每个标签最多 24 个字符"})
				return fields, false
			}
			tags = append(tags, tag)
		}
		fields.Tags = tags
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
	if fields.Tags == nil {
		fields.Tags = []string{}
	}
	article := models.Article{
		Tags:   fields.Tags,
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

func hasTag(tags []string, tag string) bool {
	return slices.ContainsFunc(tags, func(t string) bool { return strings.EqualFold(t, tag) })
}

func articleQuery(db *gorm.DB, user string) *gorm.DB {
	const columns = `articles.id, articles.title, articles.preview, articles.content,
 articles.category, articles.author, articles.created_at,
 COALESCE(NULLIF(NULLIF(articles.tags, ''), 'null'), '[]') AS tags, ` + effectiveStatus + " AS status, " + likeColumns
	return db.Model(&models.Article{}).Select(columns, user)
}

func GetArticles(c *gin.Context) {
	db := publishedArticles(global.Db)
	if category := strings.TrimSpace(c.Query("category")); category != "" {
		db = db.Where("articles.category = ?", category)
	}
	listArticles(c, db, strings.TrimSpace(c.Query("tag")), strings.Fields(strings.ToLower(c.Query("q"))))
}

func GetManagedArticles(c *gin.Context) {
	listArticles(c, global.Db, "", nil)
}

func listArticles(c *gin.Context, db *gorm.DB, tag string, terms []string) {
	articles := make([]articleResponse, 0)
	err := articleQuery(db, c.GetString("username")).
		Order("articles.created_at DESC, articles.id DESC").Find(&articles).Error
	if err != nil {
		articleError(c, err)
		return
	}
	// Match decoded tags and Unicode text consistently across SQLite and MySQL.
	if tag != "" {
		articles = slices.DeleteFunc(articles, func(a articleResponse) bool { return !hasTag(a.Tags, tag) })
	}
	if len(terms) > 0 {
		scores := make(map[uint]int)
		articles = slices.DeleteFunc(articles, func(a articleResponse) bool {
			score := articleScore(a, terms)
			if score == 0 {
				return true
			}
			scores[a.ID] = score
			return false
		})
		sort.SliceStable(articles, func(i, j int) bool { return scores[articles[i].ID] > scores[articles[j].ID] })
	}
	c.JSON(http.StatusOK, articles)
}

// All terms must match, possibly in different fields. Count each term's strongest match.
func articleScore(a articleResponse, terms []string) int {
	title, tags := strings.ToLower(a.Title), strings.ToLower(strings.Join(a.Tags, " "))
	preview, author := strings.ToLower(a.Preview), strings.ToLower(a.Author)
	content := strings.ToLower(a.Content)
	score := 0
	for _, term := range terms {
		switch {
		case strings.Contains(title, term):
			score += 5
		case strings.Contains(tags, term):
			score += 4
		case strings.Contains(preview, term):
			score += 3
		case strings.Contains(author, term):
			score += 2
		case strings.Contains(content, term):
			score++
		default:
			return 0
		}
	}
	return score
}

func GetArticlesByID(c *gin.Context) {
	id, ok := articleID(c)
	if !ok {
		return
	}
	var article articleResponse
	if err := articleQuery(publishedArticles(global.Db), c.GetString("username")).Take(&article, id).Error; err != nil {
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
		if fields.Tags != nil {
			columns = append(columns, "Tags")
		}
		if fields.Status != "" {
			columns = append(columns, "Status")
		}
		err := tx.Model(&models.Article{}).Where("id = ?", id).
			Select(columns).Updates(fields).Error
		if err != nil {
			return err
		}
		return articleQuery(tx, user).Take(&article, id).Error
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
