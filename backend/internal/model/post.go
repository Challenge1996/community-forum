package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

type StringArray []string

func (a StringArray) Value() (driver.Value, error) {
	if len(a) == 0 {
		return nil, nil
	}
	return json.Marshal(a)
}

func (a *StringArray) Scan(value interface{}) error {
	if value == nil {
		*a = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, a)
}

type Post struct {
	ID              int64       `gorm:"primaryKey;column:id" json:"id"`
	UserID          int64       `gorm:"column:user_id;index" json:"user_id"`
	CategoryID      int64       `gorm:"column:category_id;index;default:0" json:"category_id"`
	Title           string      `gorm:"column:title" json:"title"`
	Content         string      `gorm:"column:content" json:"content"`
	CoverImage      string      `gorm:"column:cover_image" json:"cover_image"`
	Images          StringArray `gorm:"column:images;type:json" json:"images"`
	Status          string      `gorm:"column:status;default:published" json:"status"`
	ViewCount       int         `gorm:"column:view_count;default:0" json:"view_count"`
	LikeCount       int         `gorm:"column:like_count;default:0" json:"like_count"`
	CommentCount    int         `gorm:"column:comment_count;default:0" json:"comment_count"`
	IsTop           bool        `gorm:"column:is_top;default:false" json:"is_top"`
	LastCommentedAt *time.Time  `gorm:"column:last_commented_at" json:"last_commented_at"`
	CreatedAt       time.Time   `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time   `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	Author          *User       `gorm:"foreignKey:UserID" json:"author,omitempty"`
	Category        *Category   `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

func (Post) TableName() string {
	return "posts"
}

type PostCreateReq struct {
	CategoryID int64    `json:"category_id" validate:"min=0"`
	Title      string   `json:"title" validate:"required,min=1,max=200"`
	Content    string   `json:"content" validate:"required"`
	CoverImage string   `json:"cover_image"`
	Images     []string `json:"images"`
	Status     string   `json:"status" validate:"omitempty,oneof=draft published"`
}

type PostUpdateReq struct {
	CategoryID int64    `json:"category_id" validate:"min=0"`
	Title      string   `json:"title" validate:"omitempty,min=1,max=200"`
	Content    string   `json:"content"`
	CoverImage string   `json:"cover_image"`
	Images     []string `json:"images"`
	Status     string   `json:"status" validate:"omitempty,oneof=draft published archived deleted"`
}

type PostDetailResp struct {
	ID              int64          `json:"id"`
	UserID          int64          `json:"user_id"`
	CategoryID      int64          `json:"category_id"`
	Title           string         `json:"title"`
	Content         string         `json:"content"`
	CoverImage      string         `json:"cover_image"`
	Images          []string       `json:"images"`
	Status          string         `json:"status"`
	ViewCount       int            `json:"view_count"`
	LikeCount       int            `json:"like_count"`
	CommentCount    int            `json:"comment_count"`
	IsTop           bool           `json:"is_top"`
	LastCommentedAt *time.Time     `json:"last_commented_at"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	Author          *UserInfo      `json:"author"`
	Category        *CategoryInfo  `json:"category"`
	IsLiked         bool           `json:"is_liked"`
}

type PostListResp struct {
	ID              int64          `json:"id"`
	UserID          int64          `json:"user_id"`
	CategoryID      int64          `json:"category_id"`
	Title           string         `json:"title"`
	CoverImage      string         `json:"cover_image"`
	Status          string         `json:"status"`
	ViewCount       int            `json:"view_count"`
	LikeCount       int            `json:"like_count"`
	CommentCount    int            `json:"comment_count"`
	IsTop           bool           `json:"is_top"`
	LastCommentedAt *time.Time     `json:"last_commented_at"`
	CreatedAt       time.Time      `json:"created_at"`
	Author          *UserInfo      `json:"author"`
	Category        *CategoryInfo  `json:"category"`
}

type UserInfo struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Role     string `json:"role"`
}

type CategoryInfo struct {
	ID       int64  `json:"id"`
	ParentID int64  `json:"parent_id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Icon     string `json:"icon"`
}

type PostCountResp struct {
	Total       int64 `json:"total"`
	Published   int64 `json:"published"`
	Draft       int64 `json:"draft"`
	Archived    int64 `json:"archived"`
}

type LikeReq struct {
	TargetType string `json:"target_type" validate:"required,oneof=post comment"`
	TargetID   int64  `json:"target_id" validate:"required"`
}

type LikeResp struct {
	IsLiked   bool `json:"is_liked"`
	LikeCount int  `json:"like_count"`
}

type PostTopReq struct {
	PostID int64 `json:"post_id" validate:"required"`
	IsTop  bool  `json:"is_top"`
}
