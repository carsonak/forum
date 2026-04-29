package services

import "forum/backend/internal/models"

type PostStorer interface {
    CreatePost(userID int, title, content string) (*models.Post, error)
    UpdatePost(postID int, title, content *string) error
    DeletePost(postID int) error

    GetPostByID(postID int) (*models.Post, error)
    GetAllPosts() ([]models.Post, error)
    GetPostsByUserID(userID int) ([]models.Post, error)

    GetAllCategories()([]models.Category, error)
    GetPostsByCategoryID(categoryID int) ([]models.Post, error)
}

type PostService struct {
    Db PostStorer
}

func (s *PostService) CreatePost(userID int, title, content string) (*models.Post, error) {
    if userID <= 0 {
        return nil, NewValidationError("invalid user ID")
    }
    if title == "" {
        return nil, NewValidationError("title cannot be empty")
    }
    if content == "" {
        return nil, NewValidationError("content cannot be empty")
    }

    post, err := s.Db.CreatePost(userID, title, content)
    if err != nil {
        return nil, NewInternalError("error while creating post", err)
    }
    return post, nil
}

func (s *PostService) GetPostByID(postID int) (*models.Post, error) {
    if postID <= 0 {
        return nil, NewValidationError("invalid post ID")
    }

    post, err := s.Db.GetPostByID(postID)
    if err != nil {
        return nil, NewInternalError("error while querying DB", err)
    }
    if post == nil {
        return nil, NewNotFoundError("post not found")
    }
    return post, nil
}

func (s *PostService) GetAllPosts() ([]models.Post, error) {
    posts, err := s.Db.GetAllPosts()
    if err != nil {
        return nil, NewInternalError("error while querying DB", err)
    }
    return posts, nil
}

func (s *PostService) UpdatePost(postID, userID int, title, content *string) (*models.Post, error) {
    if postID <= 0 {
        return nil, NewValidationError("invalid post ID")
    }
    if userID <= 0 {
        return nil, NewValidationError("invalid user ID")
    }
    if title != nil && *title == "" {
        return nil, NewValidationError("title cannot be empty")
    }
    if content != nil && *content == "" {
        return nil, NewValidationError("content cannot be empty")
    }

    post, err := s.Db.GetPostByID(postID)
    if err != nil {
        return nil, NewInternalError("error while querying DB", err)
    }
    if post == nil {
        return nil, NewNotFoundError("post not found")
    }
    if post.UserID != userID {
        return nil, NewValidationError("not allowed to update post")
    }

    if err := s.Db.UpdatePost(postID, title, content); err != nil {
        return nil, NewInternalError("error while updating post", err)
    }

    return s.GetPostByID(postID)
}

func (s *PostService) DeletePost(postID, userID int) error {
    if postID <= 0 {
        return NewValidationError("invalid post ID")
    }
    if userID <= 0 {
        return NewValidationError("invalid user ID")
    }

    post, err := s.Db.GetPostByID(postID)
    if err != nil {
        return NewInternalError("error while querying DB", err)
    }
    if post == nil {
        return NewNotFoundError("post not found")
    }
    if post.UserID != userID {
        return NewValidationError("not allowed to delete post")
    }

    if err := s.Db.DeletePost(postID); err != nil {
        return NewInternalError("error while deleting post", err)
    }
    return nil
}

func (s *PostService) GetPostsByUserID(userID int) ([]models.Post, error) {
    if userID <= 0 {
        return nil, NewValidationError("invalid user ID")
    }

    posts, err := s.Db.GetPostsByUserID(userID)
    if err != nil {
        return nil, NewInternalError("error while querying DB", err)
    }
    return posts, nil
}
func (s *PostService) GetAllCategories() ([]models.Category, error) {
    categories, err := s.Db.GetAllCategories()
    if err != nil {
        return nil, NewInternalError("error while querying DB", err)
    }
    return categories, nil
}

func (s *PostService) GetPostsByCategoryID(categoryID int) ([]models.Post, error) {
    if categoryID <= 0 {
        return nil, NewValidationError("invalid category ID")
    }

    posts, err := s.Db.GetPostsByCategoryID(categoryID)
    if err != nil {
        return nil, NewInternalError("error while querying DB", err)
    }
    return posts, nil
}