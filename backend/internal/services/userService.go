package services

type UserStorage interface{}

type UserService struct {
	Db UserStorage
}
