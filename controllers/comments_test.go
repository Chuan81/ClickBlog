package controllers

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Chuan81/ClickBlog/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func setupComments(t *testing.T) *gorm.DB {
	t.Helper()
	db := publishingDB(t)
	if err := db.AutoMigrate(&models.Comment{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.Article{Title: "原文"}).Error; err != nil {
		t.Fatal(err)
	}
	return db
}

func TestCommentLifecycle(t *testing.T) {
	db := setupComments(t)
	var first commentResponse
	publishingRequest(t, CreateComment, "POST", `{"id":9,"articleId":2,"articleTitle":"假","author":"fake","status":"approved","content":" 留言 "}`, 201, &first)
	if first.ID != 1 || first.ArticleID != 1 || first.ArticleTitle != "原文" || first.Author != "owner" || first.Content != "留言" || first.Status != "pending" || first.CreatedAt.IsZero() {
		t.Fatalf("created: %+v", first)
	}
	var list []commentResponse
	publishingRequest(t, GetComments, "GET", "", 200, &list)
	if list == nil || len(list) != 0 {
		t.Fatal(list)
	}
	if err := db.Model(&models.Article{}).Where("id = ?", 1).Update("title", "新标题").Error; err != nil {
		t.Fatal(err)
	}
	publishingRequest(t, CreateComment, "POST", `{"content":"二"}`, 201, nil)
	var updated commentResponse
	publishingRequest(t, ModerateComment, "PUT", `{"status":"approved","content":"改写","author":"fake"}`, 200, &updated)
	if updated.Status != "approved" || updated.Author != "owner" || updated.Content != "留言" || updated.ArticleTitle != "新标题" {
		t.Fatal(updated)
	}
	publishingRequest(t, GetComments, "GET", "", 200, &list)
	if len(list) != 1 || list[0] != updated {
		t.Fatal(list)
	}
	publishingRequest(t, ModerateComment, "PUT", `{"status":"rejected"}`, 200, nil)
	publishingRequest(t, GetComments, "GET", "", 200, &list)
	if len(list) != 0 {
		t.Fatal(list)
	}
	publishingRequest(t, ManageComments, "GET", "", 200, &list)
	if len(list) != 2 || list[0].ID != 2 || list[0].Status != "pending" || list[1].Status != "rejected" {
		t.Fatal(list)
	}
	publishingRequest(t, DeleteComment, "DELETE", "", 200, nil)
	publishingRequest(t, DeleteComment, "DELETE", "", 404, nil)
	publishingRequest(t, ModerateComment, "PUT", `{"status":"approved"}`, 404, nil)
}

func TestCommentArticleVisibility(t *testing.T) {
	db := setupComments(t)
	publishingRequest(t, CreateComment, "POST", `{"content":"一"}`, 201, nil)
	publishingRequest(t, ModerateComment, "PUT", `{"status":"approved"}`, 200, nil)
	checkHidden := func() {
		t.Helper()
		publishingRequest(t, GetComments, "GET", "", 404, nil)
		publishingRequest(t, CreateComment, "POST", `{"content":"二"}`, 404, nil)
		var list []commentResponse
		publishingRequest(t, ManageComments, "GET", "", 200, &list)
		if list == nil || len(list) != 0 {
			t.Fatal(list)
		}
		publishingRequest(t, ModerateComment, "PUT", `{"status":"rejected"}`, 404, nil)
		publishingRequest(t, DeleteComment, "DELETE", "", 404, nil)
	}
	for _, status := range []string{"draft", "published"} {
		if err := db.Model(&models.Article{}).Where("id = ?", 1).Update("status", status).Error; err != nil {
			t.Fatal(err)
		}
		if status == "published" {
			if err := db.Delete(&models.Article{}, 1).Error; err != nil {
				t.Fatal(err)
			}
		}
		checkHidden()
	}
}

func TestCommentValidation(t *testing.T) {
	setupComments(t)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	CreateComment(c)
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
	c, _ = gin.CreateTestContext(httptest.NewRecorder())
	c.Params = gin.Params{{Key: "id", Value: "0"}}
	DeleteComment(c)
	if c.Writer.Status() != 400 {
		t.Fatal(c.Writer.Status())
	}
	for _, body := range []string{`{`, `{}`, `{"content":3}`, `{"content":"　 "}`, `{"content":"` + strings.Repeat("字", 501) + `"}`} {
		publishingRequest(t, CreateComment, "POST", body, 400, nil)
	}
	publishingRequest(t, CreateComment, "POST", `{"content":"`+strings.Repeat("字", 500)+`"}`, 201, nil)
	for _, body := range []string{`{}`, `{"status":"pending"}`, `{"status":"other"}`} {
		publishingRequest(t, ModerateComment, "PUT", body, 400, nil)
	}
}
