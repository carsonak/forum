package services

import (
	"forum/backend/internal/models"
	"forum/backend/internal/transport"
)

type UserStorage interface {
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
	Db UserStorage
}

func userToPublicUser(user models.User) *transport.PublicUser {
	return &transport.PublicUser{
		ID:         user.ID,
		Username:   user.Username,
		AvatarPath: user.AvatarPath,
		CreatedAt:  user.CreatedAt,
	}
}

func userToPrivateUser(user models.User) *transport.PrivateUser {
	return &transport.PrivateUser{
		ID:         user.ID,
		Username:   user.Username,
		Email:      user.Email,
		Password:   user.Password,
		AvatarPath: user.AvatarPath,
		CreatedAt:  user.CreatedAt,
	}
}

func (s *UserService) SignUp(email, username, password string) (*models.User, error) {
	panic("Not Implemented")
}

func (s *UserService) Login(email, password string) (*models.User, error) {
	panic("Not Implemented")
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
