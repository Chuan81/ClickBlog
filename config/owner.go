package config

import (
	"errors"
	"os"
	"strings"

	"github.com/Chuan81/ClickBlog/models"
	"github.com/Chuan81/ClickBlog/utils"
	"gorm.io/gorm"
)

var verifiedOwner string

// EnsureOwner must run before serving requests. Only a verified account gets privileges.
func EnsureOwner(db *gorm.DB) error {
	verifiedOwner = ""
	name := strings.TrimSpace(os.Getenv("OWNER_USERNAME"))
	password := os.Getenv("OWNER_PASSWORD")
	if name == "" && password == "" {
		return nil
	}
	if name == "" || password == "" {
		return errors.New("请同时设置 OWNER_USERNAME 和 OWNER_PASSWORD")
	}
	if strings.EqualFold(name, "ClickBlog") || len(name) > 128 || len(password) < 8 || len(password) > 72 {
		return errors.New("站主用户名不能为 ClickBlog 或超过 128 字节，密码须为 8 至 72 字节")
	}
	var user models.User
	err := db.Where("username = ?", name).Take(&user).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		hash, err := utils.HashPassword(password)
		if err != nil {
			return err
		}
		if err := db.Create(&models.User{Username: name, Password: hash}).Error; err != nil {
			return err
		}
	case err != nil:
		return err
	case user.Username != name || !utils.CheckPassword(password, user.Password):
		return errors.New("站主配置与已有账号不匹配，请核对用户名和原密码")
	}
	verifiedOwner = name
	return nil
}

func IsOwner(username string) bool {
	return username != "" && username == verifiedOwner
}

func ReservedUsername(username string) bool {
	name := strings.TrimSpace(username)
	return strings.EqualFold(name, "ClickBlog") || strings.EqualFold(name, strings.TrimSpace(os.Getenv("OWNER_USERNAME")))
}

func RegistrationOpen() bool { return os.Getenv("ALLOW_REGISTRATION") == "1" }
