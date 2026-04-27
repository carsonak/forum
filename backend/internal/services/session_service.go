package services

import (
	"time"

	"forum/backend/internal/models"
)

type SessionStorer interface {
	CreateSession(userID int, duration time.Duration) (*models.Session, error)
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

func (s *SessionService) CreateUserSession(userID int) (*models.Session, error) {
	if userID <= 0 {
		return nil, NewValidationError("invalid user id")
	}

	duration := s.SessionDuration
	if duration <= 0 {
		duration = 24 * time.Hour
	}

	session, err := s.Db.CreateSession(userID, duration)
	if err != nil {
		return nil, NewInternalError("failed to create user session", err)
	}

	return session, nil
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
