package controllers

import (
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/Chuan81/ClickBlog/models"
	"github.com/gin-gonic/gin"
)

func TestArticleTagLifecycle(t *testing.T) {
	db := publishingDB(t)
	long := strings.Repeat("字", 24)
	var post articleResponse
	check := func(want ...string) {
		t.Helper()
		if post.Tags == nil || !slices.Equal(post.Tags, want) {
			t.Fatalf("tags = %#v, want %v", post.Tags, want)
		}
		post = articleResponse{}
	}
	publishingRequest(t, CreateArticle, "POST", postFields+`,"tags":[" Go ","go",""," `+long+` "]}`, 201, &post)
	check("Go", long)
	publishingRequest(t, UpdateArticle, "PUT", postFields+"}", 200, &post)
	check("Go", long)
	publishingRequest(t, UpdateArticle, "PUT", postFields+`,"tags":["C++","A&B"]}`, 200, &post)
	check("C++", "A&B")
	publishingRequest(t, GetArticlesByID, "GET", "", 200, &post)
	check("C++", "A&B")
	publishingRequest(t, UpdateArticle, "PUT", postFields+`,"tags":[]}`, 200, &post)
	check()
	var stored models.Article
	if err := db.First(&stored).Error; err != nil || stored.Tags == nil || len(stored.Tags) != 0 {
		t.Fatalf("stored tags = %#v, err = %v", stored.Tags, err)
	}
	for _, tags := range []string{`["` + long + `字"]`, `["1","2","3","4","5","6","7","8","9"]`, `"go"`} {
		publishingRequest(t, UpdateArticle, "PUT", postFields+`,"tags":`+tags+"}", 400, nil)
	}
}

func TestArticleSearch(t *testing.T) {
	db := publishingDB(t)
	rows := []models.Article{
		{Title: "Go 并发实践", Tags: []string{"Go"}, Category: "技术"},
		{Preview: "并发", Author: "Go", Tags: []string{"Go"}, Category: "随笔"},
		{Content: "并发 Go", Tags: []string{"Golang"}, Category: "技术"},
		{Title: "并发", Tags: []string{"Go"}, Category: "技术"},
		{Title: "Go 并发", Tags: []string{"Go"}, Category: "技术", Status: "draft"},
		{Title: "并发"},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("UPDATE articles SET tags = NULL, status = '' WHERE id = 6").Error; err != nil {
		t.Fatal(err)
	}
	search := func(q, tag, category string, want ...uint) {
		t.Helper()
		var posts []articleResponse
		publishingRequest(t, func(c *gin.Context) {
			c.Request = httptest.NewRequest("GET", "/?"+url.Values{"q": {q}, "tag": {tag}, "category": {category}}.Encode(), nil)
			GetArticles(c)
		}, "GET", "", 200, &posts)
		ids := make([]uint, 0, len(posts))
		for _, p := range posts {
			if p.Tags == nil || p.Status != "published" {
				t.Fatal(p)
			}
			ids = append(ids, p.ID)
		}
		if posts == nil || !slices.Equal(ids, want) {
			t.Fatalf("search %q %q %q = %v, want %v", q, tag, category, ids, want)
		}
	}
	search("GO  并发", "", "", 1, 4, 2, 3)
	search("并发", "go", "技术", 4, 1)
	search("Go 并发", "Go", "技术", 1, 4)
	search("", "G", "")
	search("并发", "", "", 6, 4, 1, 2, 3)
	search("%_", "", "")
}
