package test

import (
	"fmt"
	"hello-go/models"
	"hello-go/testutil"
	"testing"

	"gorm.io/gorm"
)

func TestHooks(t *testing.T) {
	db := testutil.NewTestDB(t, "hooks.db")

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
				{
					Title:   "Third Post",
					Content: "This is the content of the third post.",
					Comments: []models.Comment{
						{Content: "First comment on third post."},
						{Content: "Second comment on third post."},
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
						{Content: "First comment on first post."},
						{Content: "Second comment on first post."},
						{Content: "Third comment on first post."},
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

	commentIds := make([]uint, 0)
	commentIds = append(commentIds, users[1].Posts[0].Comments[0].ID)
	fmt.Printf("commentID: %+v\n", users[1].Posts[0].Comments[0].ID)

	commentIds = append(commentIds, users[1].Posts[0].Comments[1].ID)
	fmt.Printf("commentID: %+v\n", users[1].Posts[0].Comments[1].ID)

	commentIds = append(commentIds, users[1].Posts[0].Comments[2].ID)
	fmt.Printf("commentID: %+v\n", users[1].Posts[0].Comments[2].ID)

	fmt.Printf("commentIds: %+v\n", commentIds)

	// if err := db.Delete(&users[1].Posts[0].Comments[0]).Error; err != nil {
	// 	t.Fatalf("failed to delete comment: %v", err)
	// }
	// if err := db.Delete(&users[1].Posts[0].Comments[1]).Error; err != nil {
	// 	t.Fatalf("failed to delete comment: %v", err)
	// }
	// if err := db.Delete(&users[1].Posts[0].Comments[2]).Error; err != nil {
	// 	t.Fatalf("failed to delete comment: %v", err)
	// }

	comments := []*models.Comment{}
	comments = append(comments, &users[1].Posts[0].Comments[0])
	comments = append(comments, &users[1].Posts[0].Comments[1])
	comments = append(comments, &users[1].Posts[0].Comments[2])

	if err := db.Delete(comments).Error; err != nil {
		t.Fatalf("failed to delete comment: %v", err)
	}

}
