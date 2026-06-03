package test

import (
	"encoding/json"
	"fmt"
	"hello-go/models"
	"hello-go/testutil"
	"testing"

	"gorm.io/gorm"
)

func TestQuery(t *testing.T) {
	db := testutil.NewTestDB(t, "query.db")

	if err := db.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{}); err != nil {
		t.Fatalf("failed to migrate database: %v", err)
	}

	db.Exec("delete from users")
	db.Exec("delete from posts")
	db.Exec("delete from comments")
	db.Exec("DELETE FROM sqlite_sequence WHERE name IN ('users', 'posts', 'comments')")

	users := []models.User{
		{
			Username: "testUser1",
			Email:    "jack423@126.com",
			Password: "123456",
			Phone:    "1234567890",
			Posts: []models.Post{
				{
					Title:   "First Post",
					Content: "This is the content of the first post.",
				},
				{
					Title:   "Second Post",
					Content: "This is the content of the second post.",
					Comments: []models.Comment{
						{Content: "First comment on second post."},
						{Content: "Second comment on second post."},
					},
				},
			},
		},
		{
			Username: "testUser2",
			Email:    "lily345@163.com",
			Password: "123456",
			Phone:    "13623416754",
			Posts: []models.Post{
				{
					Title:   "First Post",
					Content: "This is the content of the first post.",
					Comments: []models.Comment{
						{Content: "First comment on second post."},
						{Content: "Second comment on second post."},
						{Content: "Third comment on second post."},
					},
				},
				{
					Title:   "Second Post",
					Content: "This is the content of the second post.",
				},
			},
		},
	}

	if err := db.Session(&gorm.Session{FullSaveAssociations: true}).Create(&users).Error; err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	var result []models.User
	if err := db.Preload("Posts").Preload("Posts.Comments").Find(&result, 1).Error; err != nil {
		t.Fatalf("failed to query user: %v", err)
	}

	jsonStr, error := json.MarshalIndent(result, "", "  ")
	if error != nil {
		panic(error)
	}
	fmt.Println(string(jsonStr))

	var post models.Post
	if err := db.Model(&models.Post{}).
		Select("posts.*, COUNT(comments.id) AS comment_count").
		Joins("LEFT JOIN comments ON comments.post_id = posts.id").
		Group("posts.id").
		Order("comment_count DESC").
		Limit(1).
		Find(&post).Error; err != nil {
		t.Fatalf("failed to query post with comment count: %v", err)
	}
	jsonStr2, error := json.MarshalIndent(post, "", "  ")
	if error != nil {
		panic(error)
	}
	fmt.Println(string(jsonStr2))
}
