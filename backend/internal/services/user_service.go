package services

import (
	"forum/backend/internal/models"
	"forum/backend/internal/utils"
)

type UserStorer interface {
	CreateUser(email, username, avatarPath, passwordHash string) (int64, error)
	UpdateUser(userID int, username, email, avatarPath, passwordHash *string) error
	DeleteUser(userID int) error

	GetAllUsers() ([]models.User, error)
	GetUserByEmail(email string) (*models.User, error)
	GetUserByID(userID int) (*models.User, error)
	GetUserByUsername(username string) (*models.User, error)
	GetUserComments(userID int) ([]models.Comment, error)
	GetUserLikes(userID int) ([]models.Post, error)
	GetUserPosts(userID int) ([]models.Post, error)
}

type UserService struct {
	Db UserStorer
}

func (s *UserService) SignUp(email, username, password, avatarPath string) (*models.User, error) {
	// - Validate required fields (email, username, password)
	if email == "" {
		return nil, NewValidationError("email cannot be empty")
	}

	if username == "" {
		return nil, NewValidationError("username cannot be empty")
	}

	if password == "" {
		return nil, NewValidationError("password cannot be empty")
	}

	// - Check if email/username already exists
	userInDB, err := s.Db.GetUserByEmail(email)
	if err != nil {
		return nil, NewInternalError("error while querying DB", err)
	}

	if userInDB != nil {
		return nil, NewConflictError("email already exists")
	}

	userInDB, err = s.Db.GetUserByUsername(username)
	if err != nil {
		return nil, NewInternalError("error while querying DB", err)
	}

	if userInDB != nil {
		return nil, NewConflictError("username already exists")
	}

	// - Hash password
	password, err = utils.HashPassword(password)
	if err != nil {
		return nil, NewInternalError("error while hashing password", err)
	}

	// - Create user in database
	userID, err := s.Db.CreateUser(email, username, avatarPath, password)
	if err != nil {
		return nil, NewInternalError("error while creating user", err)
	}

	user, err := s.Db.GetUserByID(int(userID))
	if err != nil {
		return nil, NewInternalError("error while querying database", err)
	}

	return user, nil
}

func (s *UserService) Login(email, password string) (*models.User, error) {
	// Validate required fields
	if email == "" {
		return nil, NewValidationError("email cannot be empty")
	}
	if password == "" {
		return nil, NewNotFoundError("password cannot be empty")
	}

	// Get user form database by email
	user, err := s.Db.GetUserByEmail(email)
	if err != nil {
		return nil, NewInternalError("error while querrying DB", err)
	}

	// Check if user exists
	if user == nil {
		return nil, NewValidationError("user not found")
	}
	// Compare password with hash using the checkpasswordHash function from utils
	if !utils.CheckPasswordHash(password, user.Password) {
		return nil, NewValidationError("Invalid password")
	}
	return user, nil
}

func (s *UserService) GetAllUsers() ([]models.User, error) {
	panic("Not Implemented")
}

func (s *UserService) GetUserByID(userID int) (*models.User, error) {
	panic("Not Implemented")
}

func (s *UserService) GetMe(userID int) (*models.User, error) {
	panic("Not Implemented")
}

func (s *UserService) UpdateMe(userID int, username, email, avatarPath, password *string) (*models.User, error) {
	panic("Not Implemented")
}

func (s *UserService) DeleteMe(userID int) error {
	panic("Not Implemented")
}

func (s *UserService) GetMePosts(userID int) ([]models.Post, error) {
	panic("Not Implemented")
}

func (s *UserService) GetMeComments(userID int) ([]models.Comment, error) {
	panic("Not Implemented")
}

func (s *UserService) GetMeLikes(userID int) ([]models.Post, error) {
	panic("Not Implemented")
}
