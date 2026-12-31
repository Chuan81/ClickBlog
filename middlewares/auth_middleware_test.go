package middlewares

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Chuan81/ClickBlog/global"
	"github.com/Chuan81/ClickBlog/utils"

	"github.com/gin-gonic/gin"
)

func TestAuthMiddleware(t *testing.T) {
	old := global.JWTSecret
	t.Cleanup(func() { global.JWTSecret = old })
	global.JWTSecret = []byte("test-only-key-for-middleware-1234")
	raw, err := utils.GenerateJWT("小明")
	if err != nil || strings.Contains(raw, " ") {
		t.Fatal("expected raw JWT", err)
	}
	for _, tc := range []struct {
		name     string
		handler  gin.HandlerFunc
		header   string
		status   int
		username string
	}{
		{"required", RequireAuth(), "Bearer " + raw, 200, "小明"},
		{"missing", RequireAuth(), "", 401, ""},
		{"raw", RequireAuth(), raw, 401, ""},
		{"extra", RequireAuth(), "Bearer " + raw + " extra", 401, ""},
		{"invalid", RequireAuth(), "Bearer invalid", 401, ""},
		{"optional", OptionalAuth(), "bearer " + raw, 200, "小明"},
		{"guest", OptionalAuth(), "", 200, ""},
		{"stale", OptionalAuth(), "Bearer invalid", 200, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			called := false
			r.GET("/", tc.handler, func(c *gin.Context) {
				called = true
				if c.GetString("username") != tc.username {
					t.Errorf("unexpected identity %q", c.GetString("username"))
				}
			})
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", tc.header)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.status || called != (tc.status == 200) {
				t.Fatalf("status %d, called %v", w.Code, called)
			}
		})
	}
}
