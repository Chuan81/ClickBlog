package controllers_test

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Chuan81/ClickBlog/config"
	"github.com/Chuan81/ClickBlog/controllers"
	"github.com/Chuan81/ClickBlog/global"
	"github.com/Chuan81/ClickBlog/middlewares"
	"github.com/Chuan81/ClickBlog/models"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestOwnerHandlers(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatal(err)
	}
	oldDB, oldSecret := global.Db, global.JWTSecret
	defer func() {
		global.Db, global.JWTSecret = oldDB, oldSecret
		t.Setenv("OWNER_USERNAME", "")
		t.Setenv("OWNER_PASSWORD", "")
		if err := config.EnsureOwner(db); err != nil {
			t.Error(err)
		}
	}()
	global.Db, global.JWTSecret = db, []byte("test-only-key-for-owner-handlers")
	t.Setenv("OWNER_USERNAME", "Admin")
	t.Setenv("OWNER_PASSWORD", "admin-password")
	t.Setenv("ALLOW_REGISTRATION", "true")
	r := gin.New()
	r.POST("/register", controllers.Register)
	r.POST("/login", controllers.Login)
	r.GET("/site", middlewares.OptionalAuth(), controllers.SiteInfo)
	r.POST("/write", middlewares.RequireAuth(), middlewares.RequireOwner(), func(c *gin.Context) { c.Status(204) })

	request := func(path, body, token string, status int) map[string]any {
		t.Helper()
		method := "POST"
		if path == "/site" {
			method = "GET"
		}
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s got %d, want %d", path, w.Code, status)
		}
		var result map[string]any
		if status == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
		}
		return result
	}
	const reader = `{"username":"reader","password":"reader-password"}`
	request("/register", reader, "", 403)
	guest := request("/site", "", "", 200)
	if guest["registrationOpen"] != false || guest["isOwner"] != false {
		t.Fatal(guest)
	}
	t.Setenv("ALLOW_REGISTRATION", "1")
	request("/register", `{"username":" admin ","password":"reader-password"}`, "", 400)
	first := request("/register", reader, "", 200)
	if first["isOwner"] != false {
		t.Fatal("first registration must be ordinary")
	}
	if err := config.EnsureOwner(db); err != nil {
		t.Fatal(err)
	}
	owner := request("/login", `{"username":"Admin","password":"admin-password"}`, "", 200)
	if owner["isOwner"] != true {
		t.Fatal("missing owner flag")
	}
	request("/write", "", "", 401)
	for _, tc := range []struct {
		user   map[string]any
		status int
	}{{first, 403}, {owner, 204}} {
		token, ok := tc.user["token"].(string)
		if !ok || token == "" {
			t.Fatal("missing token")
		}
		site := request("/site", "", token, 200)
		if site["registrationOpen"] != true || site["isOwner"] != tc.user["isOwner"] {
			t.Fatal(site)
		}
		request("/write", "", token, tc.status)
	}
}
