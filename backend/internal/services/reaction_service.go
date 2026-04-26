package services

import "forum/backend/internal/models"

type ReactionStorer interface {
	VoteOnPost(userID, postID, voteType int) error
	VoteOnComment(userID, commentID, voteType int) error

	GetUserPostVote(userID, postID int) (int, error)
	GetUserCommentVote(userID, commentID int) (int, error)

	GetPostByID(postID int) (*models.Post, error)
	GetCommentByID(commentID int) (*models.Comment, error)
}

type ReactionService struct {
	Db ReactionStorer
}

func (s *ReactionService) ReactToPost(userID, postID int, reactionType string) (*models.Post, error) {
	panic("Not Implemented")
}

func (s *ReactionService) RemovePostReaction(userID, postID int) (*models.Post, error) {
	panic("Not Implemented")
}

func (s *ReactionService) ReactToComment(userID, postID, commentID int, reactionType string) (*models.Comment, error) {
	panic("Not Implemented")
}

func (s *ReactionService) RemoveCommentReaction(userID, commentID int) (*models.Comment, error) {
	panic("Not Implemented")
}
