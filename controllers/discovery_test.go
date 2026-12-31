package controllers

import (
	"encoding/xml"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Chuan81/ClickBlog/global"
	"github.com/Chuan81/ClickBlog/models"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestDiscoveryPublicRoutes(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetMaxOpenConns(1)
	previous := global.Db
	global.Db = db
	defer func() { global.Db = previous }()
	if err := db.AutoMigrate(&models.Article{}); err != nil {
		t.Fatal(err)
	}
	if !db.Migrator().HasColumn(&models.Article{}, "status") {
		if err := db.Exec("ALTER TABLE articles ADD COLUMN status TEXT").Error; err != nil {
			t.Fatal(err)
		}
	}
	posts := []models.Article{
		{Title: "公开 & </title><script>alert(1)</script>", Preview: "摘要\"><img>", Content: "正文 <script>test()</script>"},
		{Title: "秘密草稿", Content: "秘密"},
		{Title: "秘密删除", Content: "秘密"},
	}
	for i, status := range []string{"published", "draft", "published"} {
		if err := db.Create(&posts[i]).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&posts[i]).UpdateColumn("status", status).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Delete(&posts[2]).Error; err != nil {
		t.Fatal(err)
	}

	t.Setenv("SITE_URL", "https://blog.example/")
	router := gin.New()
	for _, path := range []string{"/", "/archive", "/about", "/posts/:id"} {
		router.GET(path, Page)
	}
	router.GET("/rss.xml", RSS)
	router.GET("/sitemap.xml", Sitemap)
	router.GET("/robots.txt", Robots)
	get := func(path string, code int) string {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "http://untrusted.example"+path, nil))
		body := w.Body.String()
		if w.Code != code || strings.Contains(body, "秘密") || strings.Contains(body, "untrusted.example") || strings.Contains(body, "<script>") || strings.Contains(body, "<img>") {
			t.Fatalf("%s: %d %s", path, w.Code, body)
		}
		return body
	}
	for _, id := range []string{"0", "2", "3", "4", "bad", "18446744073709551615"} {
		get("/posts/"+id, 404)
	}
	for _, path := range []string{"/", "/archive", "/about"} {
		body := get(path, 200)
		if !strings.Contains(body, `rel="canonical" href="https://blog.example`+path+`"`) || (path != "/about" && !strings.Contains(body, `href="/posts/1"`)) {
			t.Error(body)
		}
	}
	article := get("/posts/1?x=1", 200)
	for _, part := range []string{"正文 &lt;script&gt;", "摘要&#34;&gt;&lt;img&gt;", `rel="canonical" href="https://blog.example/posts/1"`, `property="og:type" content="article"`} {
		if !strings.Contains(article, part) {
			t.Errorf("missing %q in %s", part, article)
		}
	}
	var feed rssFeed
	if err := xml.Unmarshal([]byte(get("/rss.xml", 200)), &feed); err != nil || len(feed.Items) != 1 || feed.Items[0].Title != posts[0].Title || feed.Items[0].Link != "https://blog.example/posts/1" {
		t.Fatalf("RSS: %+v %v", feed, err)
	}
	var sitemap sitemapDocument
	if err := xml.Unmarshal([]byte(get("/sitemap.xml", 200)), &sitemap); err != nil || len(sitemap.URLs) != 4 || sitemap.URLs[3].Location != "https://blog.example/posts/1" {
		t.Fatalf("sitemap: %+v %v", sitemap, err)
	}
	if robots := get("/robots.txt", 200); !strings.Contains(robots, "Sitemap: https://blog.example/sitemap.xml") {
		t.Error(robots)
	}
	t.Setenv("SITE_URL", "")
	if discoveryURL() != "http://127.0.0.1:8080" {
		t.Error(discoveryURL())
	}
}

func TestDiscoveryPreservesBundle(t *testing.T) {
	index := `<head><title>ClickBlog</title><script src="/assets/app.js"></script></head><body><div id="root"></div></body>`
	result := injectDiscoveryHTML(index, "<title>文章</title>", "正文")
	if strings.Count(result, "<title>") != 1 || !strings.Contains(result, `src="/assets/app.js"`) || !strings.Contains(result, `<div id="root">正文</div>`) {
		t.Error(result)
	}
}
