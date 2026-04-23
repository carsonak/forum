package services

type PostStorage interface{}

type PostService struct {
	Db PostStorage
}
