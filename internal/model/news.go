package model

import (
	"time"
)

type ImageStatus string

const (
	ImageStatusPending  ImageStatus = "pending"
	ImageStatusUploaded ImageStatus = "uploaded"
	ImageStatusFailed   ImageStatus = "failed"
)

type News struct {
	ID               uint64       `gorm:"primaryKey" json:"id"`
	Title            string       `gorm:"type:varchar(500);not null" json:"title"`
	SourceURL        string       `gorm:"type:varchar(1000);not null" json:"source_url"`
	ThumbnailURL     string       `gorm:"type:varchar(1000)" json:"thumbnail_url"`
	InternalImagePath string      `gorm:"type:varchar(500)" json:"-"`
	ImageStatus      ImageStatus  `gorm:"type:varchar(20);default:'pending'" json:"image_status"`
	CreatedAt        time.Time    `json:"created_at"`
	UpdatedAt        time.Time    `json:"updated_at"`
}

func (News) TableName() string {
	return "news"
}
