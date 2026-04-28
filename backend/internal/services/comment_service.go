package services

import "forum/backend/internal/models"

type CommentStorer interface {
	CreateComment(postID, userID int, content string) (*models.Comment, error)
	UpdateComment(commentID int, content string) error
	DeleteComment(commentID int) error

	GetCommentByID(commentID int) (*models.Comment, error)
	GetCommentsByPostID(postID int) ([]models.Comment, error)
}

type CommentService struct {
	Db CommentStorer
}

func (s *CommentService) CreateComment(postID, userID int, content string) (*models.Comment, error) {
	if postID <= 0 {
		return nil, NewValidationError("Invalidation post ID")
	}
	if userID <= 0 {
		return nil, NewValidationError("Invalid user ID")
	}
	if content == "" {
		return nil, NewValidationError("content cannot be empty")
	}
	comment, err := s.Db.CreateComment(postID, userID, content)
	if err != nil {
		return nil, NewInternalError("error while creating comment", err)
	}
	return comment, nil
}

func (s *CommentService) GetCommentByID(commentID int) (*models.Comment, error) {
	if commentID <= 0 {
		return nil, NewValidationError("Invalid comment ID")
	}
	comment, err := s.Db.GetCommentByID(commentID)
	if err != nil {
		return nil, NewInternalError("error while querying DB", err)
	}
	if comment == nil {
		return nil, NewInternalError("error while querying DB", err)
	}
	return comment, nil
}

func (s *CommentService) GetCommentsByPostID(postID int) ([]models.Comment, error) {
	if postID <= 0 {
		return nil, NewValidationError("invalid post ID")
	}

	comments, err := s.Db.GetCommentsByPostID(postID)
	if err != nil {
		return nil, NewInternalError("error while querying DB", err)
	}
	return comments, nil
}

func (s *CommentService) UpdateComment(commentID, userID int, content string) (*models.Comment, error) {
	if commentID <= 0 {
		return nil, NewValidationError("invalid comment ID")
	}
	if userID <= 0 {
		return nil, NewValidationError("invalid user ID")
	}
	if content == "" {
		return nil, NewValidationError("content cannot be empty")
	}

	comment, err := s.Db.GetCommentByID(commentID)
	if err != nil {
		return nil, NewInternalError("error while querying DB", err)
	}
	if comment == nil {
		return nil, NewNotFoundError("comment not found")
	}
	if comment.UserID != userID {
		return nil, NewValidationError("not allowed to update comment")
	}

	if err := s.Db.UpdateComment(commentID, content); err != nil {
		return nil, NewInternalError("error while updating comment", err)
	}

	return s.GetCommentByID(commentID)
}

func (s *CommentService) DeleteComment(commentID, userID int) error {
	if commentID <= 0 {
		return NewValidationError("invalid comment ID")
	}
	if userID <= 0 {
		return NewValidationError("invalid user ID")
	}

	comment, err := s.Db.GetCommentByID(commentID)
	if err != nil {
		return NewInternalError("error while querying DB", err)
	}
	if comment == nil {
		return NewNotFoundError("comment not found")
	}
	if comment.UserID != userID {
		return NewValidationError("not allowed to delete comment")
	}

	if err := s.Db.DeleteComment(commentID); err != nil {
		return NewInternalError("error while deleting comment", err)
	}
	return nil
}
