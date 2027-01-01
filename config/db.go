package config

import (
	"github.com/Chuan81/ClickBlog/global"
	"github.com/Chuan81/ClickBlog/models"
	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"os"
	"time"
)

func initDB() error {
	dsn := os.Getenv("MYSQL_DSN")
	path := os.Getenv("SQLITE_PATH")
	if path == "" {
		path = "clickblog.db"
	}
	var driver gorm.Dialector = sqlite.Open(path)
	if dsn != "" {
		driver = mysql.Open(dsn)
	}
	db, err := gorm.Open(driver, &gorm.Config{})
	if err != nil {
		return err
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	if dsn == "" {
		pool.SetMaxOpenConns(1)
	} else {
		pool.SetMaxIdleConns(5)
		pool.SetMaxOpenConns(25)
		pool.SetConnMaxLifetime(time.Hour)
	}
	if err = db.AutoMigrate(&models.User{}, &models.Article{}, &models.ArticleLike{}, &models.ExchangeRate{}, &models.Comment{}, &models.ArticleView{}); err != nil {
		return err
	}
	if err := EnsureOwner(db); err != nil {
		return err
	}
	global.Db = db
	if os.Getenv("SEED_DEMO") == "1" {
		return Seed(db)
	}
	return nil
}
