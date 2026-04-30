package model

import (
	"time"
)

type Comment struct {
	ID            int64     `gorm:"primaryKey;column:id" json:"id"`
	PostID        int64     `gorm:"column:post_id;index" json:"post_id"`
	UserID        int64     `gorm:"column:user_id;index" json:"user_id"`
	ParentID      int64     `gorm:"column:parent_id;index" json:"parent_id"`
	ReplyToUserID int64     `gorm:"column:reply_to_user_id" json:"reply_to_user_id"`
	Content       string    `gorm:"column:content" json:"content"`
	Status        string    `gorm:"column:status;default:active" json:"status"`
	LikeCount     int       `gorm:"column:like_count;default:0" json:"like_count"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	Author        *User     `gorm:"foreignKey:UserID" json:"author,omitempty"`
	ReplyToUser   *User     `gorm:"foreignKey:ReplyToUserID" json:"reply_to_user,omitempty"`
}

func (Comment) TableName() string {
	return "comments"
}

type CommentCreateReq struct {
	PostID        int64  `json:"post_id" validate:"required"`
	ParentID      int64  `json:"parent_id"`
	ReplyToUserID int64  `json:"reply_to_user_id"`
	Content       string `json:"content" validate:"required,min=1,max=1000"`
}

type CommentUpdateReq struct {
	Content string `json:"content" validate:"required,min=1,max=1000"`
}

type CommentDetailResp struct {
	ID            int64           `json:"id"`
	PostID        int64           `json:"post_id"`
	UserID        int64           `json:"user_id"`
	ParentID      int64           `json:"parent_id"`
	ReplyToUserID int64           `json:"reply_to_user_id"`
	Content       string          `json:"content"`
	Status        string          `json:"status"`
	LikeCount     int             `json:"like_count"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
	Author        *UserInfo       `json:"author"`
	ReplyToUser   *UserInfo       `json:"reply_to_user,omitempty"`
	Replies       []*CommentReply `json:"replies,omitempty"`
	IsLiked       bool            `json:"is_liked"`
}

type CommentReply struct {
	ID            int64     `json:"id"`
	PostID        int64     `json:"post_id"`
	UserID        int64     `json:"user_id"`
	ParentID      int64     `json:"parent_id"`
	ReplyToUserID int64     `json:"reply_to_user_id"`
	Content       string    `json:"content"`
	Status        string    `json:"status"`
	LikeCount     int       `json:"like_count"`
	CreatedAt     time.Time `json:"created_at"`
	Author        *UserInfo `json:"author"`
	ReplyToUser   *UserInfo `json:"reply_to_user,omitempty"`
	IsLiked       bool      `json:"is_liked"`
}

type CommentListResp struct {
	Comments []*CommentDetailResp `json:"comments"`
	Total    int64                `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"page_size"`
}
