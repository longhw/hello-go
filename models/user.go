package models

import "gorm.io/gorm"

type User struct {
	ID        uint   `gorm:"primaryKey"`
	Username  string `gorm:"size:50;not null;unique"`
	Email     string `gorm:"size:50;not null;unique"`
	Password  string `gorm:"size:500;not null"`
	Phone     string `gorm:"size:20"`
	Posts     []Post
	PostCount uint `gorm:"default:0"`
}

type Post struct {
	ID           uint `gorm:"primaryKey"`
	UserID       uint
	Title        string `gorm:"size:100;not null"`
	Content      string `gorm:"not null"`
	Comments     []Comment
	HasCommented bool `gorm:"default:false"` // 是否有评论，默认为 false
}

type Comment struct {
	ID      uint `gorm:"primaryKey"`
	PostID  uint
	Content string `gorm:"not null"`
}

// AfterCreate 钩子：创建文章后自动更新用户的文章计数
func (p *Post) AfterCreate(tx *gorm.DB) error {
	// 方法1：使用 Update 增加计数
	return tx.Model(&User{}).
		Where("id = ?", p.UserID).
		UpdateColumn("post_count", gorm.Expr("post_count + ?", 1)).Error
}

func (c *Comment) AfterDelete(tx *gorm.DB) error {
	// 检查文章的评论数量，如果评论数量为 0，则更新文章的评论状态为 "无评论"
	var count int64
	if err := tx.Model(&Comment{}).Where("post_id = ?", c.PostID).Count(&count).Error; err != nil {
		return err
	}

	if count == 0 {
		return tx.Model(&Post{}).
			Where("id = ?", c.PostID).
			UpdateColumn("has_commented", false).Error
	}
	return nil
}

func (c *Comment) AfterCreate(tx *gorm.DB) error {
	// 创建评论后，更新文章的评论状态为 "有评论"
	return tx.Model(&Post{}).
		Where("id = ?", c.PostID).
		UpdateColumn("has_commented", true).Error
}
