package test

import (
	"hello-go/models"
	"hello-go/testutil"
	"testing"

	"gorm.io/gorm"
)

func TestSetup(t *testing.T) {
	db := testutil.NewTestDB(t, "setup.db")

	if err := db.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{}); err != nil {
		t.Fatalf("failed to migrate database: %v", err)
	}

	db.Exec("delete from users")
	db.Exec("delete from posts")
	db.Exec("delete from comments")

	user := models.User{
		Username: "testUser",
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
	}

	if err := db.Session(&gorm.Session{FullSaveAssociations: true}).Create(&user).Error; err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

}
