package model

import (
	"time"
)

type Like struct {
	ID         int64     `gorm:"primaryKey;column:id" json:"id"`
	UserID     int64     `gorm:"column:user_id;index" json:"user_id"`
	TargetType string    `gorm:"column:target_type;index" json:"target_type"`
	TargetID   int64     `gorm:"column:target_id;index" json:"target_id"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (Like) TableName() string {
	return "likes"
}
