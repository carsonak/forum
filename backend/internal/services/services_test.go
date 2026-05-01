package services

import (
	"errors"
	"forum/backend/internal/dto"
	"forum/backend/internal/models"
	"testing"
	"time"
)

// --- Mocks ---

type mockUserStorer struct {
	createUserFunc        func(user *models.User) (*models.User, error)
	getUserByEmailFunc    func(email string) (*models.User, error)
	getUserByUsernameFunc func(username string) (*models.User, error)
	getUserByIDFunc       func(userID int) (*models.User, error)
	getAllUsersFunc       func() ([]models.User, error)
	updateUserFunc        func(userID int, username, email, avatarPath, passwordHash *string) error
	deleteUserFunc        func(userID int) error
	getUserCommentsFunc   func(userID int) ([]models.Comment, error)
	getUserLikesFunc      func(userID int) ([]models.Post, error)
	getPostsByUserIDFunc  func(userID int) ([]models.Post, error)
}

func (m *mockUserStorer) CreateUser(user *models.User) (*models.User, error) { return m.createUserFunc(user) }
func (m *mockUserStorer) GetUserByEmail(email string) (*models.User, error) {
	return m.getUserByEmailFunc(email)
}
func (m *mockUserStorer) GetUserByUsername(username string) (*models.User, error) {
	return m.getUserByUsernameFunc(username)
}
func (m *mockUserStorer) GetUserByID(userID int) (*models.User, error) { return m.getUserByIDFunc(userID) }
func (m *mockUserStorer) GetAllUsers() ([]models.User, error)           { return m.getAllUsersFunc() }
func (m *mockUserStorer) UpdateUser(userID int, username, email, avatarPath, passwordHash *string) error {
	return m.updateUserFunc(userID, username, email, avatarPath, passwordHash)
}
func (m *mockUserStorer) DeleteUser(userID int) error                      { return m.deleteUserFunc(userID) }
func (m *mockUserStorer) GetUserComments(userID int) ([]models.Comment, error) {
	return m.getUserCommentsFunc(userID)
}
func (m *mockUserStorer) GetUserLikes(userID int) ([]models.Post, error) { return m.getUserLikesFunc(userID) }
func (m *mockUserStorer) GetPostsByUserID(userID int) ([]models.Post, error) {
	return m.getPostsByUserIDFunc(userID)
}

type mockSessionStorer struct {
	createSessionFunc         func(userID int, duration time.Duration) (*models.Session, error)
	deleteSessionFunc         func(sessionID string) error
	deleteExpiredSessionsFunc func() error
	getSessionByIDFunc        func(sessionID string) (*models.Session, error)
	getUserSessionsFunc       func(userID int) ([]models.Session, error)
	validateSessionFunc       func(sessionID string) (int, bool)
}

func (m *mockSessionStorer) CreateSession(userID int, duration time.Duration) (*models.Session, error) {
	return m.createSessionFunc(userID, duration)
}
func (m *mockSessionStorer) DeleteSession(sessionID string) error { return m.deleteSessionFunc(sessionID) }
func (m *mockSessionStorer) DeleteExpiredSessions() error          { return m.deleteExpiredSessionsFunc() }
func (m *mockSessionStorer) GetSessionByID(sessionID string) (*models.Session, error) {
	return m.getSessionByIDFunc(sessionID)
}
func (m *mockSessionStorer) GetUserSessions(userID int) ([]models.Session, error) {
	return m.getUserSessionsFunc(userID)
}
func (m *mockSessionStorer) ValidateSession(sessionID string) (int, bool) {
	return m.validateSessionFunc(sessionID)
}

type mockPostStorer struct {
	createPostFunc         func(post *models.Post) (*models.Post, error)
	updatePostFunc         func(post *models.Post) error
	deletePostFunc         func(postID int) error
	getPostByIDFunc        func(postID int) (*models.Post, error)
	getAllPostsFunc        func() ([]models.Post, error)
	getPostsByUserIDFunc   func(userID int) ([]models.Post, error)
	getAllCategoriesFunc   func() ([]models.Category, error)
	getPostsByCategoryFunc func(categoryID int) ([]models.Post, error)
}

func (m *mockPostStorer) CreatePost(post *models.Post) (*models.Post, error) { return m.createPostFunc(post) }
func (m *mockPostStorer) UpdatePost(post *models.Post) error                { return m.updatePostFunc(post) }
func (m *mockPostStorer) DeletePost(postID int) error                       { return m.deletePostFunc(postID) }
func (m *mockPostStorer) GetPostByID(postID int) (*models.Post, error)        { return m.getPostByIDFunc(postID) }
func (m *mockPostStorer) GetAllPosts() ([]models.Post, error)                { return m.getAllPostsFunc() }
func (m *mockPostStorer) GetPostsByUserID(userID int) ([]models.Post, error) {
	return m.getPostsByUserIDFunc(userID)
}
func (m *mockPostStorer) GetAllCategories() ([]models.Category, error) { return m.getAllCategoriesFunc() }
func (m *mockPostStorer) GetPostsByCategory(categoryID int) ([]models.Post, error) {
	return m.getPostsByCategoryFunc(categoryID)
}

type mockCommentStorer struct {
	createCommentFunc      func(comment *models.Comment) (*models.Comment, error)
	getCommentByIDFunc     func(commentID int) (*models.Comment, error)
	getCommentsByPostIDFunc func(postID int) ([]models.Comment, error)
	updateCommentFunc      func(comment *models.Comment) (*models.Comment, error)
	deleteCommentFunc      func(commentID int) error
}

func (m *mockCommentStorer) CreateComment(comment *models.Comment) (*models.Comment, error) {
	return m.createCommentFunc(comment)
}
func (m *mockCommentStorer) GetCommentByID(commentID int) (*models.Comment, error) {
	return m.getCommentByIDFunc(commentID)
}
func (m *mockCommentStorer) GetCommentsByPostID(postID int) ([]models.Comment, error) {
	return m.getCommentsByPostIDFunc(postID)
}
func (m *mockCommentStorer) UpdateComment(comment *models.Comment) (*models.Comment, error) {
	return m.updateCommentFunc(comment)
}
func (m *mockCommentStorer) DeleteComment(commentID int) error { return m.deleteCommentFunc(commentID) }

type mockReactionStorer struct {
	reactToPostFunc          func(userID, postID int, reactionType int) error
	removePostReactionFunc   func(userID, postID int) error
	getPostStatsFunc         func(postID int) (*models.PostStats, error)
	reactToCommentFunc       func(userID, postID, commentID int, reactionType int) error
	removeCommentReactionFunc func(userID, commentID int) error
	getCommentStatsFunc       func(commentID int) (*models.CommentStats, error)
}

func (m *mockReactionStorer) ReactToPost(userID, postID int, reactionType int) error {
	return m.reactToPostFunc(userID, postID, reactionType)
}
func (m *mockReactionStorer) RemovePostReaction(userID, postID int) error {
	return m.removePostReactionFunc(userID, postID)
}
func (m *mockReactionStorer) GetPostStats(postID int) (*models.PostStats, error) {
	return m.getPostStatsFunc(postID)
}
func (m *mockReactionStorer) ReactToComment(userID, postID, commentID int, reactionType int) error {
	return m.reactToCommentFunc(userID, postID, commentID, reactionType)
}
func (m *mockReactionStorer) RemoveCommentReaction(userID, commentID int) error {
	return m.removeCommentReactionFunc(userID, commentID)
}
func (m *mockReactionStorer) GetCommentStats(commentID int) (*models.CommentStats, error) {
	return m.getCommentStatsFunc(commentID)
}

// --- Tests ---

func TestUserService_SignUp(t *testing.T) {
	m := &mockUserStorer{
		getUserByEmailFunc:    func(email string) (*models.User, error) { return nil, nil },
		getUserByUsernameFunc: func(username string) (*models.User, error) { return nil, nil },
		createUserFunc: func(user *models.User) (*models.User, error) {
			user.ID = 1
			return user, nil
		},
	}
	s := &UserService{Db: m}

	userDto := &dto.PrivateUser{
		Username: "testuser",
		Email:    "test@test.com",
		Password: "password123",
	}

	user, err := s.SignUp(userDto)
	if err != nil {
		t.Fatalf("SignUp failed: %v", err)
	}

	if user.ID != 1 {
		t.Errorf("expected ID 1, got %d", user.ID)
	}
}

func TestSessionService_CreateUserSession(t *testing.T) {
	m := &mockSessionStorer{
		createSessionFunc: func(userID int, duration time.Duration) (*models.Session, error) {
			return &models.Session{ID: "sess-1", UserID: userID}, nil
		},
	}
	s := &SessionService{Db: m, SessionDuration: time.Hour}

	sess, err := s.CreateUserSession(1)
	if err != nil {
		t.Fatalf("CreateUserSession failed: %v", err)
	}

	if sess.ID != "sess-1" {
		t.Errorf("expected ID sess-1, got %s", sess.ID)
	}
}

func TestPostService_CreatePost(t *testing.T) {
	m := &mockPostStorer{
		createPostFunc: func(post *models.Post) (*models.Post, error) {
			post.ID = 1
			return post, nil
		},
	}
	s := &PostService{Db: m}

	post := &models.Post{
		UserID:  1,
		Title:   "Title",
		Content: "Content",
	}

	created, err := s.CreatePost(post)
	if err != nil {
		t.Fatalf("CreatePost failed: %v", err)
	}

	if created.ID != 1 {
		t.Errorf("expected ID 1, got %d", created.ID)
	}
}

func TestCommentService_CreateComment(t *testing.T) {
	m := &mockCommentStorer{
		createCommentFunc: func(comment *models.Comment) (*models.Comment, error) {
			comment.ID = 1
			return comment, nil
		},
	}
	s := &CommentService{Db: m}

	comment := &models.Comment{
		PostID:  1,
		UserID:  1,
		Content: "Content",
	}

	created, err := s.CreateComment(comment)
	if err != nil {
		t.Fatalf("CreateComment failed: %v", err)
	}

	if created.ID != 1 {
		t.Errorf("expected ID 1, got %d", created.ID)
	}
}

func TestReactionService_ReactToPost(t *testing.T) {
	mr := &mockReactionStorer{
		reactToPostFunc: func(userID, postID, reactionType int) error { return nil },
		getPostStatsFunc: func(postID int) (*models.PostStats, error) {
			return &models.PostStats{Likes: 1}, nil
		},
	}
	mp := &mockPostStorer{
		getPostByIDFunc: func(postID int) (*models.Post, error) {
			return &models.Post{ID: postID}, nil
		},
	}
	s := &ReactionService{Db: mr, PostDb: mp}

	post, err := s.ReactToPost(1, 1, "like")
	if err != nil {
		t.Fatalf("ReactToPost failed: %v", err)
	}

	if post.Likes != 1 {
		t.Errorf("expected 1 like, got %d", post.Likes)
	}
}

func TestErrors(t *testing.T) {
	t.Run("ValidationError", func(t *testing.T) {
		err := NewValidationError("msg")
		if err.Error() != "msg" {
			t.Errorf("expected msg, got %s", err.Error())
		}
	})

	t.Run("InternalError", func(t *testing.T) {
		baseErr := errors.New("base")
		err := NewInternalError("msg", baseErr)
		if err.Error() != "msg: base" {
			t.Errorf("expected msg: base, got %s", err.Error())
		}
	})
}
