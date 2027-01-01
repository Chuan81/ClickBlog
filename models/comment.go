package models

import "time"

type Comment struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	ArticleID uint      `json:"articleId" gorm:"not null;index:idx_comments_article_status"`
	Author    string    `json:"author" gorm:"size:191;not null"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	CreatedAt time.Time `json:"createdAt"`
	Status    string    `json:"status" gorm:"size:16;not null;default:pending;index:idx_comments_article_status"`
}
