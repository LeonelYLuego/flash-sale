package application

import (
	"context"

	"github.com/flash-sale/backend/internal/domain"
)

type SessionService struct {
	repo domain.SessionRepository
}

func NewSessionService(repo domain.SessionRepository) *SessionService {
	return &SessionService{repo: repo}
}

func (s *SessionService) CreateSession(ctx context.Context) (*domain.Session, error) {
	return s.repo.Create(ctx)
}

func (s *SessionService) ValidateSession(ctx context.Context, id string) error {
	_, err := s.repo.GetByID(ctx, id)
	return err
}
