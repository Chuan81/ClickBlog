package utils

import (
	"testing"
	"time"

	"github.com/Chuan81/ClickBlog/global"

	"github.com/golang-jwt/jwt/v5"
)

func TestJWTValidation(t *testing.T) {
	old := global.JWTSecret
	t.Cleanup(func() { global.JWTSecret = old })
	global.JWTSecret = nil
	if _, err := GenerateJWT("alice"); err == nil {
		t.Fatal("signed without a secret")
	}
	global.JWTSecret = []byte("test-only-key-for-validation-123")
	future := time.Now().Add(time.Hour).Unix()
	for _, tc := range []struct {
		name    string
		method  jwt.SigningMethod
		payload jwt.MapClaims
	}{
		{"expired", jwt.SigningMethodHS256, jwt.MapClaims{"username": "alice", "exp": time.Now().Add(-time.Hour).Unix()}},
		{"no expiry", jwt.SigningMethodHS256, jwt.MapClaims{"username": "alice"}},
		{"no username", jwt.SigningMethodHS256, jwt.MapClaims{"exp": future}},
		{"wrong method", jwt.SigningMethodHS512, jwt.MapClaims{"username": "alice", "exp": future}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := jwt.NewWithClaims(tc.method, tc.payload).SignedString(global.JWTSecret)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := ParseJWT(raw); err == nil {
				t.Fatal("accepted invalid token")
			}
		})
	}
}
