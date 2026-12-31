package config

import (
	"crypto/rand"
	"errors"
	"github.com/Chuan81/ClickBlog/global"
	"os"
)

func InitConfig() error {
	global.JWTSecret = []byte(os.Getenv("JWT_SECRET"))
	if len(global.JWTSecret) == 0 {
		global.JWTSecret = make([]byte, 32)
		rand.Read(global.JWTSecret)
	} else if len(global.JWTSecret) < 32 {
		return errors.New("JWT_SECRET must be at least 32 bytes")
	}
	return initDB()
}
