package models

// ArticleView stores one counter per article and UTC calendar day.
type ArticleView struct {
	ArticleID uint   `gorm:"primaryKey;autoIncrement:false"`
	Day       string `gorm:"primaryKey;size:10;index"`
	Views     int64  `gorm:"not null"`
}
