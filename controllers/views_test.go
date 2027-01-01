package controllers

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Chuan81/ClickBlog/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func viewsDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := publishingDB(t)
	if err := db.AutoMigrate(&models.ArticleView{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestRecordViewVisibilityAndHistory(t *testing.T) {
	db := viewsDB(t)
	router := gin.New()
	router.POST("/articles/:id/view", RecordView)
	record := func(code int) {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("POST", "/articles/1/view", nil))
		if w.Code != code || (code == 204 && w.Body.Len() != 0) {
			t.Fatalf("got %d, want %d: %s", w.Code, code, w.Body)
		}
	}
	record(404)
	article := models.Article{Title: "文章", Status: "draft"}
	if err := db.Create(&article).Error; err != nil {
		t.Fatal(err)
	}
	record(404)
	status := func(value string) {
		t.Helper()
		if err := db.Model(&article).Update("status", value).Error; err != nil {
			t.Fatal(err)
		}
	}
	status("published")
	record(204)
	record(204)
	var rows []models.ArticleView
	if err := db.Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].ArticleID != article.ID || rows[0].Day != time.Now().UTC().Format(time.DateOnly) || rows[0].Views != 2 {
		t.Fatalf("unexpected counters: %+v", rows)
	}
	checkHidden := func() {
		t.Helper()
		record(404)
		var stats viewStats
		publishingRequest(t, GetStats, "GET", "", 200, &stats)
		if stats.Top == nil || len(stats.Top) != 0 || stats.Total != 2 || stats.Today != 2 || stats.Daily[6].Views != 2 {
			t.Fatalf("hidden article stats: %+v", stats)
		}
	}
	status("draft")
	checkHidden()
	status("published")
	if err := db.Delete(&article).Error; err != nil {
		t.Fatal(err)
	}
	checkHidden()
}

func TestGetStatsWindowAndRanking(t *testing.T) {
	db := viewsDB(t)
	var empty viewStats
	publishingRequest(t, GetStats, "GET", "", 200, &empty)
	if empty.Top == nil || len(empty.Top) != 0 || empty.Total != 0 || empty.Today != 0 {
		t.Fatal(empty)
	}
	now := time.Now().UTC()
	date := func(offset int) string { return now.AddDate(0, 0, offset).Format(time.DateOnly) }
	for i := 1; i <= 6; i++ {
		article := models.Article{Title: "同名文章"}
		if err := db.Create(&article).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Create(&models.ArticleView{ArticleID: article.ID, Day: date(0), Views: int64(i)}).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Create(&[]models.ArticleView{
		{ArticleID: 1, Day: date(-7), Views: 10},
		{ArticleID: 2, Day: date(-6), Views: 4},
	}).Error; err != nil {
		t.Fatal(err)
	}
	var stats viewStats
	publishingRequest(t, GetStats, "GET", "", 200, &stats)
	if stats.Total != 35 || stats.Today != 21 || len(stats.Top) != 5 {
		t.Fatal(stats)
	}
	for i, views := range []int64{4, 0, 0, 0, 0, 0, 21} {
		if stats.Daily[i] != (dailyViews{Date: date(i - 6), Views: views}) {
			t.Fatal(stats.Daily)
		}
	}
	for i, id := range []uint{1, 2, 6, 5, 4} {
		if stats.Top[i] != (topArticle{ID: id, Title: "同名文章", Views: []int64{11, 6, 6, 5, 4}[i]}) {
			t.Fatal(stats.Top)
		}
	}
}
