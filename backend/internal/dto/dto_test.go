package dto

import (
	"forum/backend/internal/models"
	"testing"
	"time"
)

func TestMappers(t *testing.T) {
	now := time.Now()
	user := &models.User{
		ID:         1,
		Username:   "testuser",
		Email:      "test@example.com",
		AvatarPath: "/path/to/avatar",
		CreatedAt:  now,
	}

	t.Run("ToPublicUser", func(t *testing.T) {
		got := ToPublicUser(user)
		if got.ID != user.ID || got.Username != user.Username || got.AvatarPath != user.AvatarPath || !got.CreatedAt.Equal(user.CreatedAt) {
			t.Errorf("ToPublicUser() = %+v, want same as user", got)
		}
	})

	t.Run("ToPrivateUser", func(t *testing.T) {
		got := ToPrivateUser(user)
		if got.ID != user.ID || got.Username != user.Username || got.Email != user.Email || got.AvatarPath != user.AvatarPath || !got.CreatedAt.Equal(user.CreatedAt) {
			t.Errorf("ToPrivateUser() = %+v, want same as user", got)
		}
	})

	t.Run("ToCategory", func(t *testing.T) {
		cat := models.Category{ID: 1, Name: "Tech"}
		got := ToCategory(cat)
		if got.ID != cat.ID || got.Name != cat.Name {
			t.Errorf("ToCategory() = %+v, want %+v", got, cat)
		}
	})

	t.Run("ToPost", func(t *testing.T) {
		post := &models.Post{
			ID:         1,
			UserID:     2,
			Content:    "content",
			Categories: []string{"Tech", "News"},
			CreatedAt:  now,
		}
		got := ToPost(post)
		if got.ID != post.ID || got.Author.ID != post.UserID || got.Content != post.Content || len(got.Categories) != 2 {
			t.Errorf("ToPost() = %+v", got)
		}
		if got.Categories[0].Name != "Tech" || got.Categories[1].Name != "News" {
			t.Errorf("ToPost() categories mismatch")
		}
	})

	t.Run("ToComment", func(t *testing.T) {
		comment := &models.Comment{
			ID:        1,
			PostID:    10,
			UserID:    2,
			Content:   "nice",
			CreatedAt: now,
		}
		got := ToComment(comment)
		if got.ID != comment.ID || got.PostID != comment.PostID || got.Author.ID != comment.UserID || got.Content != comment.Content {
			t.Errorf("ToComment() = %+v", got)
		}
	})
}

func TestPrivateUserValidate(t *testing.T) {
	tests := []struct {
		name    string
		user    PrivateUser
		wantErr bool
	}{
		{"valid", PrivateUser{Email: "a@b.com", Username: "user", Password: "pwd"}, false},
		{"empty email", PrivateUser{Username: "user", Password: "pwd"}, true},
		{"empty username", PrivateUser{Email: "a@b.com", Password: "pwd"}, true},
		{"empty password", PrivateUser{Email: "a@b.com", Username: "user"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.user.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("PrivateUser.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSliceMappers(t *testing.T) {
	t.Run("ToCategories", func(t *testing.T) {
		cats := []models.Category{{ID: 1, Name: "A"}, {ID: 2, Name: "B"}}
		got := ToCategories(cats)
		if len(got) != 2 {
			t.Errorf("expected 2 categories, got %d", len(got))
		}
	})

	t.Run("ToPosts", func(t *testing.T) {
		posts := []models.Post{{ID: 1}, {ID: 2}}
		got := ToPosts(posts)
		if len(got) != 2 {
			t.Errorf("expected 2 posts, got %d", len(got))
		}
	})

	t.Run("ToComments", func(t *testing.T) {
		comments := []models.Comment{{ID: 1}, {ID: 2}}
		got := ToComments(comments)
		if len(got) != 2 {
			t.Errorf("expected 2 comments, got %d", len(got))
		}
	})

	t.Run("ToPublicUsers", func(t *testing.T) {
		users := []models.User{{ID: 1}, {ID: 2}}
		got := ToPublicUsers(users)
		if len(got) != 2 {
			t.Errorf("expected 2 users, got %d", len(got))
		}
	})
}
