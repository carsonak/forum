package services

type CommentStorage interface {
	// GetAll() ([]Comment, error)
}

type CommentService struct {
	Db CommentStorage
}
