package router_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Chuan81/ClickBlog/config"
	"github.com/Chuan81/ClickBlog/global"
	"github.com/Chuan81/ClickBlog/models"
	"github.com/Chuan81/ClickBlog/router"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type object map[string]any

type testAPI struct {
	t       *testing.T
	handler http.Handler
}

// Tests share application globals and must run serially.
func newTestAPI(t *testing.T) testAPI {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	// Each SQLite :memory: connection has its own database.
	pool.SetMaxOpenConns(1)
	oldDB, oldSecret := global.Db, global.JWTSecret
	t.Cleanup(func() {
		global.Db, global.JWTSecret = oldDB, oldSecret
		if err := pool.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := db.AutoMigrate(&models.User{}, &models.Article{}, &models.ArticleLike{}, &models.ExchangeRate{}, &models.Comment{}, &models.ArticleView{}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OWNER_USERNAME", "alice")
	t.Setenv("OWNER_PASSWORD", "TestPass123!")
	t.Setenv("ALLOW_REGISTRATION", "1")
	if err := config.EnsureOwner(db); err != nil {
		t.Fatal(err)
	}
	global.Db, global.JWTSecret = db, []byte("integration-test-only-signing-secret")
	return testAPI{t, router.SetupRouter()}
}

func (a testAPI) request(method, path, token string, body object, dest any, statuses ...int) {
	a.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			a.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	for _, status := range statuses {
		if rec.Code == status {
			if dest != nil {
				if err := json.Unmarshal(rec.Body.Bytes(), dest); err != nil {
					a.t.Fatalf("%s %s: invalid JSON response: %v", method, path, err)
				}
			}
			return
		}
	}
	a.t.Fatalf("%s %s: got %d, want %v: %s", method, path, rec.Code, statuses, rec.Body.String())
}

func (a testAPI) reject(method, path, token string, body object, statuses ...int) {
	a.t.Helper()
	var result object
	a.request(method, path, token, body, &result, statuses...)
	if msg, _ := result["error"].(string); strings.TrimSpace(msg) == "" {
		a.t.Fatalf("%s %s: missing error message: %v", method, path, result)
	}
}

func (a testAPI) result(method, path, token string, body object) object {
	a.t.Helper()
	var result object
	a.request(method, path, token, body, &result, 200, 201)
	return result
}

func (a testAPI) auth(action, username string) string {
	a.t.Helper()
	res := a.result("POST", "/api/auth/"+action, "", object{"username": username, "password": "TestPass123!"})
	token, _ := res["token"].(string)
	parts := strings.Split(token, ".")
	if res["username"] != username || len(parts) != 3 || strings.ContainsAny(token, " \t\r\n") || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		a.t.Fatalf("%s: expected username %q and raw JWT", action, username)
	}
	if _, ok := res["password"]; ok {
		a.t.Fatal("auth response exposed password")
	}
	return token
}

const articles = "/api/articles"

func draft(title, category string) object {
	return object{"title": title, "category": category, "preview": "摘要 " + title, "content": "## " + title + "\n\n正文"}
}

func checkFields(t *testing.T, got, want object) {
	t.Helper()
	for key, value := range want {
		if got[key] != value {
			t.Fatalf("field %s: got %#v, want %#v", key, got[key], value)
		}
	}
}

func checkArticle(t *testing.T, got, fields object, author string, likes int, liked bool) string {
	t.Helper()
	checkFields(t, got, fields)
	checkFields(t, got, object{"author": author, "likes": float64(likes), "liked": liked})
	id, _ := got["id"].(float64)
	if id <= 0 || id != float64(uint64(id)) {
		t.Fatalf("invalid article id: %v", got["id"])
	}
	created, _ := got["createdAt"].(string)
	if ts, err := time.Parse(time.RFC3339, created); err != nil || ts.IsZero() {
		t.Fatalf("invalid createdAt: %q", created)
	}
	return fmt.Sprintf("%s/%.0f", articles, id)
}

func TestAuthentication(t *testing.T) {
	a := newTestAPI(t)
	a.auth("register", "carol")
	a.reject("POST", "/api/auth/register", "", object{"username": "carol", "password": "OtherPass123!"}, 400, 409)
	a.reject("POST", "/api/auth/login", "", object{"username": "alice", "password": "WrongPass123!"}, 400, 401)
	a.reject("POST", articles, "invalid", draft("测试", "技术"), 401)
	token := a.auth("login", "alice")
	fields := draft("测试", "技术")
	checkArticle(t, a.result("POST", articles, token, fields), fields, "alice", 0, false)
}

func TestArticleLifecycle(t *testing.T) {
	a := newTestAPI(t)
	alice := a.auth("login", "alice")
	bob := a.auth("register", "bob")
	var list []object
	a.request("GET", articles, "", nil, &list, 200)
	if list == nil || len(list) != 0 {
		t.Fatalf("expected empty article array, got %#v", list)
	}
	first := draft("第一篇", "技术")
	a.reject("POST", articles, "", first, 401)
	a.reject("POST", articles, alice, object{}, 400)
	original := a.result("POST", articles, alice, first)
	path := checkArticle(t, original, first, "alice", 0, false)
	second := draft("第二篇", "设计")
	a.reject("POST", articles, bob, second, 403)
	newer := a.result("POST", articles, alice, second)
	newerPath := checkArticle(t, newer, second, "alice", 0, false)
	a.request("GET", articles, "", nil, &list, 200)
	if len(list) != 2 || newerPath == path {
		t.Fatalf("expected two distinct articles, got %v", list)
	}
	if checkArticle(t, list[0], second, "alice", 0, false) != newerPath || checkArticle(t, list[1], first, "alice", 0, false) != path {
		t.Fatal("article list IDs differ from created IDs")
	}

	edit := draft("修改后", "随笔")
	a.reject("PUT", path, "", edit, 401)
	a.reject("DELETE", path, "", nil, 401)
	a.reject("PUT", path, bob, edit, 403)
	a.reject("DELETE", path, bob, nil, 403)
	checkArticle(t, a.result("GET", path, "", nil), first, "alice", 0, false)
	a.request("PUT", path, alice, edit, nil, 200, 204)
	updated := a.result("GET", path, "", nil)
	checkArticle(t, updated, edit, "alice", 0, false)
	checkFields(t, updated, object{"id": original["id"], "createdAt": original["createdAt"]})
	a.request("DELETE", path, alice, nil, nil, 200, 204)
	a.reject("GET", path, "", nil, 404)
	a.request("GET", articles, "", nil, &list, 200)
	if len(list) != 1 || list[0]["id"] != newer["id"] {
		t.Fatalf("unexpected list after deletion: %v", list)
	}
}

func TestArticleLikes(t *testing.T) {
	a := newTestAPI(t)
	alice := a.auth("login", "alice")
	bob := a.auth("register", "bob")
	fields := draft("点赞", "随笔")
	path := checkArticle(t, a.result("POST", articles, alice, fields), fields, "alice", 0, false)
	like := path + "/like"
	check := func(method, token string, likes int, liked bool) {
		t.Helper()
		checkFields(t, a.result(method, like, token, nil), object{"likes": float64(likes), "liked": liked})
	}
	a.reject("POST", like, "", nil, 401)
	check("GET", "", 0, false)
	check("POST", bob, 1, true)
	check("GET", "", 1, false)
	check("GET", bob, 1, true)
	check("GET", alice, 1, false)
	check("POST", alice, 2, true)
	check("POST", bob, 1, false)
	for _, viewer := range []struct {
		token string
		liked bool
	}{{"", false}, {alice, true}, {bob, false}} {
		check("GET", viewer.token, 1, viewer.liked)
		checkArticle(t, a.result("GET", path, viewer.token, nil), fields, "alice", 1, viewer.liked)
		var list []object
		a.request("GET", articles, viewer.token, nil, &list, 200)
		if len(list) != 1 {
			t.Fatalf("expected one article, got %v", list)
		}
		checkArticle(t, list[0], fields, "alice", 1, viewer.liked)
	}
	check("POST", alice, 0, false)
	check("GET", "", 0, false)
}

func TestLegacyExchangeRates(t *testing.T) {
	a := newTestAPI(t)
	const path = "/api/exchangeRates"
	rate := object{"fromCurrency": "USD", "toCurrency": "CNY", "rate": 7.25}
	a.reject("POST", path, "", rate, 401)
	token := a.auth("login", "alice")
	created := a.result("POST", path, token, rate)
	checkFields(t, created, rate)
	if id, _ := created["_id"].(float64); id <= 0 {
		t.Fatalf("invalid exchange rate ID: %v", created)
	}
	if date, _ := created["date"].(string); date == "" {
		t.Fatal("missing exchange rate date")
	}
	var rates []object
	a.request("GET", path, "", nil, &rates, 200)
	if len(rates) != 1 {
		t.Fatalf("expected one exchange rate, got %v", rates)
	}
	checkFields(t, rates[0], rate)
	checkFields(t, rates[0], object{"_id": created["_id"]})
}
func TestPrivateDraft(t *testing.T) {
	a := newTestAPI(t)
	writer := a.auth("login", "alice")
	reader := a.auth("register", "reader")
	t.Setenv("ALLOW_REGISTRATION", "0")
	a.reject("POST", "/api/auth/register", "", object{"username": "guest", "password": "TestPass123!"}, 403)
	a.reject("GET", "/api/manage/articles", reader, nil, 403)
	fields := draft("私密草稿", "技术")
	fields["status"] = "draft"
	path := checkArticle(t, a.result("POST", articles, writer, fields), fields, "alice", 0, false)
	var list []object
	a.request("GET", articles, "", nil, &list, 200)
	if len(list) != 0 {
		t.Fatal("public draft")
	}
	a.request("GET", "/api/manage/articles", writer, nil, &list, 200)
	if len(list) != 1 || list[0]["status"] != "draft" {
		t.Fatal("missing draft")
	}
	a.reject("GET", path, "", nil, 404)
	a.reject("GET", path+"/like", "", nil, 404)
	a.reject("POST", path+"/like", reader, nil, 404)
	fields["status"] = "published"
	a.request("PUT", path, writer, fields, nil, 200)
	checkFields(t, a.result("GET", path, "", nil), fields)
	fields["status"] = "draft"
	a.request("PUT", path, writer, fields, nil, 200)
	a.reject("GET", path, "", nil, 404)
}
