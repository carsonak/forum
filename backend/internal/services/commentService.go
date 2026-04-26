package services

import "forum/backend/internal/models"

type CommentStorage interface {
	CreateComment(postID, userID int, content string) (int64, error)
	UpdateComment(commentID int, content string) error
	DeleteComment(commentID int) error

	GetCommentByID(commentID int) (*models.Comment, error)
	GetCommentsByPostID(postID int) ([]models.Comment, error)
}

type CommentService struct {
	Db CommentStorage
}

func (s *CommentService) CreateComment(postID, userID int, content string) (*models.Comment, error) {
	panic("Not Implemented")
}

func (s *CommentService) GetCommentByID(commentID int) (*models.Comment, error) {
	panic("Not Implemented")
}

func (s *CommentService) GetCommentsByPostID(postID int) ([]models.Comment, error) {
	panic("Not Implemented")
}

func (s *CommentService) UpdateComment(commentID, userID int, content string) (*models.Comment, error) {
	panic("Not Implemented")
}

func (s *CommentService) DeleteComment(commentID, userID int) error {
	panic("Not Implemented")
}
