package controllers

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Chuan81/ClickBlog/global"
	"github.com/Chuan81/ClickBlog/models"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func publishingDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	pool.SetMaxOpenConns(1)
	old := global.Db
	t.Cleanup(func() { global.Db = old; pool.Close() })
	if err := db.AutoMigrate(&models.Article{}, &models.ArticleLike{}); err != nil {
		t.Fatal(err)
	}
	global.Db = db
	return db
}

func publishingRequest(t *testing.T, handler gin.HandlerFunc, method, body string, want int, out any) {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("username", "owner")
	c.Params = gin.Params{{Key: "id", Value: "1"}}
	c.Request = httptest.NewRequest(method, "/", strings.NewReader(body))
	handler(c)
	if w.Code != want {
		t.Fatalf("got %d, want %d: %s", w.Code, want, w.Body)
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
}

const postFields = `{"title":"新标题","content":"正文","category":"技术"`

func TestPublishingVisibility(t *testing.T) {
	db := publishingDB(t)
	if err := db.Create(&models.Article{Author: "seed", Status: "draft"}).Error; err != nil {
		t.Fatal(err)
	}
	var post articleResponse
	publishingRequest(t, UpdateArticle, "PUT", postFields+"}", 200, &post)
	if post.Status != "draft" || post.Author != "seed" || post.Title != "新标题" {
		t.Fatalf("edited: %+v", post)
	}

	var posts []articleResponse
	publishingRequest(t, GetArticles, "GET", "", 200, &posts)
	if len(posts) != 0 {
		t.Fatal(posts)
	}
	publishingRequest(t, GetManagedArticles, "GET", "", 200, &posts)
	if len(posts) != 1 || posts[0].Status != "draft" {
		t.Fatal(posts)
	}
	publishingRequest(t, GetArticlesByID, "GET", "", 404, nil)
	publishingRequest(t, GetArticleLikes, "GET", "", 404, nil)
	publishingRequest(t, LikeArticle, "POST", "", 404, nil)

	publishingRequest(t, UpdateArticle, "PUT", postFields+`,"status":"published"}`, 200, nil)
	publishingRequest(t, LikeArticle, "POST", "", 200, nil)
	publishingRequest(t, GetArticlesByID, "GET", "", 200, &post)
	if post.Status != "published" || !post.Liked || post.Likes != 1 || post.Author != "seed" {
		t.Fatal(post)
	}
	publishingRequest(t, UpdateArticle, "PUT", postFields+`,"status":"draft"}`, 200, nil)
	publishingRequest(t, GetArticleLikes, "GET", "", 404, nil)
	publishingRequest(t, DeleteArticle, "DELETE", "", 200, nil)
	publishingRequest(t, GetManagedArticles, "GET", "", 200, &posts)
	if len(posts) != 0 {
		t.Fatal(posts)
	}
}

func TestPublishingValidation(t *testing.T) {
	publishingDB(t)
	var post articleResponse
	publishingRequest(t, CreateArticle, "POST", postFields+"}", 201, &post)
	if post.Status != "published" {
		t.Fatal(post)
	}
	publishingRequest(t, CreateArticle, "POST", postFields+`,"status":"draft"}`, 201, &post)
	if post.Status != "draft" {
		t.Fatal(post)
	}
	for _, status := range []string{`""`, `"private"`, `"DRAFT"`, "null", "1"} {
		body := postFields + `,"status":` + status + "}"
		publishingRequest(t, CreateArticle, "POST", body, 400, nil)
		publishingRequest(t, UpdateArticle, "PUT", body, 400, nil)
	}
	var posts []articleResponse
	publishingRequest(t, GetArticles, "GET", "", 200, &posts)
	if len(posts) != 1 || posts[0].ID != 1 || posts[0].Status != "published" {
		t.Fatal(posts)
	}
}

func TestPublishingLegacyRows(t *testing.T) {
	db := publishingDB(t)
	if err := db.Exec("INSERT INTO articles (author, status) VALUES ('seed', NULL), ('seed', ''), ('seed', 'unknown')").Error; err != nil {
		t.Fatal(err)
	}
	var posts []articleResponse
	publishingRequest(t, GetArticles, "GET", "", 200, &posts)
	if len(posts) != 2 {
		t.Fatal(posts)
	}
	for _, post := range posts {
		if post.Status != "published" {
			t.Fatal(post)
		}
	}
	publishingRequest(t, GetArticlesByID, "GET", "", 200, nil)
	publishingRequest(t, GetArticleLikes, "GET", "", 200, nil)
	publishingRequest(t, LikeArticle, "POST", "", 200, nil)
}
