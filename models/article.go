package models

import "gorm.io/gorm"

type Article struct {
	gorm.Model
	Title    string
	Preview  string
	Content  string `gorm:"type:longtext"`
	Category string
	Author   string
	Tags     []string `json:"tags" gorm:"type:text;serializer:json"`
	Status   string   `json:"status" gorm:"size:16;default:published"`
}

// Likes are removed physically so the same user can like again.
type ArticleLike struct {
	ArticleID uint   `gorm:"primaryKey;autoIncrement:false"`
	Username  string `gorm:"primaryKey;size:191"`
}
