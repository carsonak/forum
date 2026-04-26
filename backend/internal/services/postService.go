package services

import "forum/backend/internal/models"

type PostStorage interface {
	CreatePost(userID int, imagePath, content string, categoryIDs []int) (int64, error)
	UpdatePost(postID int, imagePath, content string) error
	DeletePost(postID int) error

	GetAllPostsOrdered() ([]models.Post, error)
	GetPostByID(postID int) (*models.Post, error)
	GetPostCategories(postID int) ([]string, error)
	GetAllCategories() ([]models.Category, error)
	GetPostsByCategory(categoryID int) ([]models.Post, error)
	GetPostStats(postID int) (likes, dislikes, comments int, err error)
}

type PostService struct {
	Db PostStorage
}

func (s *PostService) CreatePost(userID int, imagePath, content string, categoryIDs []int) (*models.Post, error) {
	panic("Not Implemented")
}

func (s *PostService) GetAllPosts(categoryID *int) ([]models.Post, error) {
	panic("Not Implemented")
}

func (s *PostService) GetPostByID(postID int) (*models.Post, error) {
	panic("Not Implemented")
}

func (s *PostService) UpdatePost(postID, userID int, imagePath, content string, categoryIDs []int) (*models.Post, error) {
	panic("Not Implemented")
}

func (s *PostService) DeletePost(postID, userID int) error {
	panic("Not Implemented")
}

func (s *PostService) GetAllCategories() ([]models.Category, error) {
	panic("Not Implemented")
}

func (s *PostService) GetPostsByCategory(categoryID int) ([]models.Post, error) {
	panic("Not Implemented")
}
