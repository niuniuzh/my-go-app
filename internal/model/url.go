package model

import "time"

// URL represents a short URL record stored in the database.
type URL struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	LongURL   string    `gorm:"type:text;not null" json:"long_url"`
	ShortKey  string    `gorm:"size:64;uniqueIndex" json:"short_key"`
	Clicks    int64     `gorm:"default:0" json:"clicks"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName sets a custom table name for GORM.
func (URL) TableName() string {
	return "urls"
}
