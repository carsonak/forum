package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"forum/backend/internal/dto"
	"forum/backend/internal/middleware"
	"forum/backend/internal/models"
	"forum/backend/internal/services"
)

// --- Mocks ---

type mockUserService struct {
	signUpFunc        func(user *dto.PrivateUser) (*models.User, error)
	loginFunc         func(email, password string) (*models.User, error)
	getAllUsersFunc   func() ([]models.User, error)
	getUserByIDFunc   func(userID int) (*models.User, error)
	getMeFunc         func(userID int) (*models.User, error)
	updateMeFunc      func(userID int, username, email, avatarPath, password *string) (*models.User, error)
	deleteMeFunc      func(userID int) error
	getMePostsFunc    func(userID int) ([]models.Post, error)
	getMeCommentsFunc func(userID int) ([]models.Comment, error)
	getMeLikesFunc    func(userID int) ([]models.Post, error)
}

func (m *mockUserService) SignUp(user *dto.PrivateUser) (*models.User, error) {
	return m.signUpFunc(user)
}

func (m *mockUserService) Login(email, password string) (*models.User, error) {
	return m.loginFunc(email, password)
}
func (m *mockUserService) GetAllUsers() ([]models.User, error) { return m.getAllUsersFunc() }
func (m *mockUserService) GetUserByID(userID int) (*models.User, error) {
	return m.getUserByIDFunc(userID)
}
func (m *mockUserService) GetMe(userID int) (*models.User, error) { return m.getMeFunc(userID) }
func (m *mockUserService) UpdateMe(userID int, username, email, avatarPath, password *string) (*models.User, error) {
	return m.updateMeFunc(userID, username, email, avatarPath, password)
}
func (m *mockUserService) DeleteMe(userID int) error { return m.deleteMeFunc(userID) }
func (m *mockUserService) GetMePosts(userID int) ([]models.Post, error) {
	return m.getMePostsFunc(userID)
}

func (m *mockUserService) GetMeComments(userID int) ([]models.Comment, error) {
	return m.getMeCommentsFunc(userID)
}

func (m *mockUserService) GetMeLikes(userID int) ([]models.Post, error) {
	return m.getMeLikesFunc(userID)
}

type mockSessionService struct {
	createSessionFunc     func(userID int) (*models.Session, error)
	validateSessionFunc   func(sessionID string) (int, bool)
	logoutFunc            func(sessionID string) error
	deleteUserSessionsFunc func(userID int) error
}

func (m *mockSessionService) CreateUserSession(userID int) (*models.Session, error) {
	return m.createSessionFunc(userID)
}

func (m *mockSessionService) ValidateSession(sessionID string) (int, bool) {
	return m.validateSessionFunc(sessionID)
}
func (m *mockSessionService) Logout(sessionID string) error { return m.logoutFunc(sessionID) }
func (m *mockSessionService) DeleteUserSessions(userID int) error {
	return m.deleteUserSessionsFunc(userID)
}

type mockPostService struct {
	createPostFunc         func(post *models.Post) (*models.Post, error)
	getAllPostsFunc        func() ([]models.Post, error)
	getPostByIDFunc        func(postID int) (*models.Post, error)
	updatePostFunc         func(post *models.Post) (*models.Post, error)
	deletePostFunc         func(postID, userID int) error
	getAllCategoriesFunc   func() ([]models.Category, error)
	getPostsByCategoryFunc func(categoryID int) ([]models.Post, error)
}

func (m *mockPostService) CreatePost(post *models.Post) (*models.Post, error) {
	return m.createPostFunc(post)
}
func (m *mockPostService) GetAllPosts() ([]models.Post, error) { return m.getAllPostsFunc() }
func (m *mockPostService) GetPostByID(postID int) (*models.Post, error) {
	return m.getPostByIDFunc(postID)
}

func (m *mockPostService) UpdatePost(post *models.Post) (*models.Post, error) {
	return m.updatePostFunc(post)
}

func (m *mockPostService) DeletePost(postID, userID int) error {
	return m.deletePostFunc(postID, userID)
}

func (m *mockPostService) GetAllCategories() ([]models.Category, error) {
	return m.getAllCategoriesFunc()
}

func (m *mockPostService) GetPostsByCategory(categoryID int) ([]models.Post, error) {
	return m.getPostsByCategoryFunc(categoryID)
}

type mockCommentService struct {
	createCommentFunc       func(comment *models.Comment) (*models.Comment, error)
	getCommentByIDFunc      func(commentID int) (*models.Comment, error)
	getCommentsByPostIDFunc func(postID int) ([]models.Comment, error)
	updateCommentFunc       func(comment *models.Comment) (*models.Comment, error)
	deleteCommentFunc       func(commentID, userID int) error
}

func (m *mockCommentService) CreateComment(comment *models.Comment) (*models.Comment, error) {
	return m.createCommentFunc(comment)
}

func (m *mockCommentService) GetCommentByID(commentID int) (*models.Comment, error) {
	return m.getCommentByIDFunc(commentID)
}

func (m *mockCommentService) GetCommentsByPostID(postID int) ([]models.Comment, error) {
	return m.getCommentsByPostIDFunc(postID)
}

func (m *mockCommentService) UpdateComment(comment *models.Comment) (*models.Comment, error) {
	return m.updateCommentFunc(comment)
}

func (m *mockCommentService) DeleteComment(commentID, userID int) error {
	return m.deleteCommentFunc(commentID, userID)
}

type mockReactionService struct {
	reactToPostFunc           func(userID, postID int, reactionType string) (*models.Post, error)
	removePostReactionFunc    func(userID, postID int) (*models.Post, error)
	reactToCommentFunc        func(userID, postID, commentID int, reactionType string) (*models.Comment, error)
	removeCommentReactionFunc func(userID, commentID int) (*models.Comment, error)
}

func (m *mockReactionService) ReactToPost(userID, postID int, reactionType string) (*models.Post, error) {
	return m.reactToPostFunc(userID, postID, reactionType)
}

func (m *mockReactionService) RemovePostReaction(userID, postID int) (*models.Post, error) {
	return m.removePostReactionFunc(userID, postID)
}

func (m *mockReactionService) ReactToComment(userID, postID, commentID int, reactionType string) (*models.Comment, error) {
	return m.reactToCommentFunc(userID, postID, commentID, reactionType)
}

func (m *mockReactionService) RemoveCommentReaction(userID, commentID int) (*models.Comment, error) {
	return m.removeCommentReactionFunc(userID, commentID)
}

// --- Tests ---

func TestAuthHandler_HandleSignUp(t *testing.T) {
	mUser := &mockUserService{
		signUpFunc: func(user *dto.PrivateUser) (*models.User, error) {
			return &models.User{ID: 1, Username: user.Username, Email: user.Email}, nil
		},
	}
	mSession := &mockSessionService{
		createSessionFunc: func(userID int) (*models.Session, error) {
			return &models.Session{ID: "session-id", UserID: userID, ExpiresAt: time.Now().Add(time.Hour)}, nil
		},
	}
	h := &AuthHandler{UserService: mUser, SessionService: mSession}

	userReq := dto.PrivateUser{Username: "test", Email: "test@test.com", Password: "password"}
	body, _ := json.Marshal(userReq)
	req := httptest.NewRequest("POST", "/signup", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	err := h.HandleSignUp(rr, req)
	if err != nil {
		t.Errorf("HandleSignUp returned error: %v", err)
	}

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", rr.Code)
	}

	var resp dto.Response
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if resp.Status != "success" {
		t.Errorf("expected success status, got %s", resp.Status)
	}
}

func TestCategoryHandler_HandleGetCategories(t *testing.T) {
	mPost := &mockPostService{
		getAllCategoriesFunc: func() ([]models.Category, error) {
			return []models.Category{{ID: 1, Name: "Tech"}}, nil
		},
	}
	h := &CategoryHandler{PostService: mPost}

	req := httptest.NewRequest("GET", "/categories", nil)
	rr := httptest.NewRecorder()

	err := h.HandleGetCategories(rr, req)
	if err != nil {
		t.Errorf("HandleGetCategories returned error: %v", err)
	}

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}

func TestContentHandler_HandleGetPosts(t *testing.T) {
	mPost := &mockPostService{
		getAllPostsFunc: func() ([]models.Post, error) {
			return []models.Post{{ID: 1, Content: "Hello"}}, nil
		},
	}
	mUser := &mockUserService{
		getUserByIDFunc: func(userID int) (*models.User, error) {
			return nil, nil
		},
	}
	h := &ContentHandler{PostService: mPost, UserService: mUser}

	req := httptest.NewRequest("GET", "/posts", nil)
	rr := httptest.NewRecorder()

	err := h.HandleGetPosts(rr, req)
	if err != nil {
		t.Errorf("HandleGetPosts returned error: %v", err)
	}

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}

func TestUserHandler_HandleGetMe(t *testing.T) {
	mUser := &mockUserService{
		getMeFunc: func(userID int) (*models.User, error) {
			return &models.User{ID: userID, Username: "me"}, nil
		},
	}
	h := &UserHandler{UserService: mUser}

	req := httptest.NewRequest("GET", "/me", nil)
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, 1)
	req = req.WithContext(ctx)
	rr := httptest.NewRecorder()

	err := h.HandleGetMe(rr, req)
	if err != nil {
		t.Errorf("HandleGetMe returned error: %v", err)
	}

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}

func TestHelpers(t *testing.T) {
	t.Run("getAPIError", func(t *testing.T) {
		err := &services.ValidationError{Msg: "invalid"}
		status, msg := getAPIError(err)
		if status != http.StatusBadRequest || msg != "invalid" {
			t.Errorf("getAPIError() = %d, %s", status, msg)
		}
	})
}
