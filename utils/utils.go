package utils

import (
	"errors"
	"strings"
	"time"

	"github.com/Chuan81/ClickBlog/global"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(pwd string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pwd), 12)
	return string(hash), err
}

func CheckPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

type claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

var errMissingSecret = errors.New("JWT secret is not configured")

func GenerateJWT(username string) (string, error) {
	if len(global.JWTSecret) == 0 {
		return "", errMissingSecret
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
		},
	})
	return token.SignedString(global.JWTSecret)
}

func ParseJWT(raw string) (string, error) {
	if len(global.JWTSecret) == 0 {
		return "", errMissingSecret
	}
	var c claims
	token, err := jwt.ParseWithClaims(raw, &c, func(*jwt.Token) (any, error) {
		return global.JWTSecret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil {
		return "", err
	}
	if !token.Valid || strings.TrimSpace(c.Username) == "" {
		return "", errors.New("invalid user token")
	}
	return c.Username, nil
}
