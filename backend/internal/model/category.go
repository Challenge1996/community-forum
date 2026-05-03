package model

import "time"

type Category struct {
	ID          int64      `gorm:"primaryKey;column:id" json:"id"`
	ParentID    int64      `gorm:"column:parent_id;index;default:0" json:"parent_id"`
	Name        string     `gorm:"column:name;size:100;not null" json:"name"`
	Slug        string     `gorm:"column:slug;size:100;uniqueIndex" json:"slug"`
	Description string     `gorm:"column:description;type:text" json:"description"`
	Icon        string     `gorm:"column:icon;size:255" json:"icon"`
	Sort        int        `gorm:"column:sort;default:0" json:"sort"`
	Status      string     `gorm:"column:status;default:active" json:"status"`
	PostCount   int        `gorm:"column:post_count;default:0" json:"post_count"`
	CreatedAt   time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	Children    []Category `gorm:"-" json:"children,omitempty"`
}

func (Category) TableName() string {
	return "categories"
}

type CategoryCreateReq struct {
	ParentID    int64  `json:"parent_id" validate:"min=0"`
	Name        string `json:"name" validate:"required,min=1,max=100"`
	Slug        string `json:"slug" validate:"required,min=1,max=100"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Sort        int    `json:"sort" validate:"min=0"`
}

type CategoryUpdateReq struct {
	ParentID    int64  `json:"parent_id" validate:"min=0"`
	Name        string `json:"name" validate:"omitempty,min=1,max=100"`
	Slug        string `json:"slug" validate:"omitempty,min=1,max=100"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Sort        int    `json:"sort" validate:"omitempty,min=0"`
	Status      string `json:"status" validate:"omitempty,oneof=active inactive"`
}

type CategoryDetailResp struct {
	ID          int64               `json:"id"`
	ParentID    int64               `json:"parent_id"`
	Name        string              `json:"name"`
	Slug        string              `json:"slug"`
	Description string              `json:"description"`
	Icon        string              `json:"icon"`
	Sort        int                 `json:"sort"`
	Status      string              `json:"status"`
	PostCount   int                 `json:"post_count"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
	Parent      *CategoryDetailResp `json:"parent,omitempty"`
	Children    []CategoryDetailResp `json:"children,omitempty"`
}

type CategoryTreeResp struct {
	ID          int64               `json:"id"`
	ParentID    int64               `json:"parent_id"`
	Name        string              `json:"name"`
	Slug        string              `json:"slug"`
	Description string              `json:"description"`
	Icon        string              `json:"icon"`
	Sort        int                 `json:"sort"`
	PostCount   int                 `json:"post_count"`
	Children    []CategoryTreeResp  `json:"children,omitempty"`
}
