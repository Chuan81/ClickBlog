package controllers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Chuan81/ClickBlog/config"
	"github.com/Chuan81/ClickBlog/global"
	"github.com/Chuan81/ClickBlog/models"
	"github.com/Chuan81/ClickBlog/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func readCredentials(ctx *gin.Context) (credentials, bool) {
	var input credentials
	if err := ctx.ShouldBindJSON(&input); err != nil || strings.TrimSpace(input.Username) == "" || input.Password == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "请输入用户名和密码"})
		return credentials{}, false
	}
	return input, true
}

func SiteInfo(ctx *gin.Context) {
	ctx.Header("Cache-Control", "no-store")
	ctx.JSON(http.StatusOK, gin.H{
		"registrationOpen": config.RegistrationOpen(),
		"isOwner":          config.IsOwner(ctx.GetString("username")),
	})
}

func Register(ctx *gin.Context) {
	if !config.RegistrationOpen() {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "本站暂未开放注册"})
		return
	}
	input, ok := readCredentials(ctx)
	if !ok {
		return
	}
	if config.ReservedUsername(input.Username) || len(input.Username) > 128 || len(input.Password) < 8 {
		ctx.JSON(400, gin.H{"error": "请更换用户名或使用至少 8 字节的密码"})
		return
	}
	if len(input.Password) > 72 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "密码不能超过 72 字节"})
		return
	}
	hash, err := utils.HashPassword(input.Password)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "注册失败"})
		return
	}
	user := models.User{Username: strings.TrimSpace(input.Username), Password: hash}
	token, err := utils.GenerateJWT(user.Username)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "无法创建登录凭证"})
		return
	}
	if err := global.Db.Create(&user).Error; err != nil {
		var mysqlErr *mysql.MySQLError
		var sqliteErr interface{ Code() int }
		if (errors.As(err, &sqliteErr) && sqliteErr.Code() == 2067) || errors.Is(err, gorm.ErrDuplicatedKey) || (errors.As(err, &mysqlErr) && mysqlErr.Number == 1062) {
			ctx.JSON(http.StatusConflict, gin.H{"error": "用户名已被使用"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "注册失败"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"token": token, "username": user.Username, "isOwner": config.IsOwner(user.Username)})
}

func Login(ctx *gin.Context) {
	input, ok := readCredentials(ctx)
	if !ok {
		return
	}
	var user models.User
	err := global.Db.Where("username = ?", input.Username).First(&user).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "登录失败"})
		return
	}
	if err != nil || !utils.CheckPassword(input.Password, user.Password) {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}
	token, err := utils.GenerateJWT(user.Username)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "无法创建登录凭证"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"token": token, "username": user.Username, "isOwner": config.IsOwner(user.Username)})
}
