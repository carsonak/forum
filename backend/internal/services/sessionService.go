package services

type SessionStorage interface{}

type SessionService struct {
	Db SessionStorage
}
