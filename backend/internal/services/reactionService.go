package services

type ReactionStorage interface{}

type ReactionService struct {
	Db ReactionStorage
}
