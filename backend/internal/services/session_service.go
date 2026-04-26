package services

import (
	"time"

	"forum/backend/internal/models"
)

type SessionStorer interface {
	CreateSession(userID int, duration time.Duration) (string, error)
	DeleteSession(sessionID string) error
	DeleteExpiredSessions() error

	GetSessionByID(sessionID string) (*models.Session, error)
	GetUserSessions(userID int) ([]models.Session, error)
	ValidateSession(sessionID string) (int, bool)
}

type SessionService struct {
	Db              SessionStorer
	SessionDuration time.Duration
}

func (s *SessionService) CreateUserSession(userID int) (string, error) {
	panic("Not Implemented")
}

func (s *SessionService) GetSessionByID(sessionID string) (*models.Session, error) {
	panic("Not Implemented")
}

func (s *SessionService) GetUserSessions(userID int) ([]models.Session, error) {
	panic("Not Implemented")
}

func (s *SessionService) ValidateSession(sessionID string) (int, bool) {
	panic("Not Implemented")
}

func (s *SessionService) Logout(sessionID string) error {
	panic("Not Implemented")
}

func (s *SessionService) CleanupExpiredSessions() error {
	panic("Not Implemented")
}
