package user

import (
	"careZone-backend/internal/infrastructure/httpx"
	"context"
	"errors"
)

// Service holds the business logic the HTTP handler exposes. Repo is held as
// a struct field — small, single concrete implementation, no need for an
// interface here. Tests pass a fake repo by satisfying the methods used.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// FindLogged returns the authenticated user's record.
func (s *Service) FindLogged(ctx context.Context, userID string) (*User, error) {
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, httpx.NotFound("المستخدم غير موجود")
		}
		return nil, err
	}
	return u, nil
}
