package users

import (
	"context"
	"net/mail"
	"strings"
	"time"

	"whiz/backend/internal/apperrors"
	"whiz/backend/internal/id"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, name, email, passwordHash string) (User, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	if name == "" {
		return User{}, apperrors.BadRequest("name is required")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return User{}, apperrors.BadRequest("valid email is required")
	}
	if passwordHash == "" {
		return User{}, apperrors.BadRequest("password hash is required")
	}

	userID, err := id.New()
	if err != nil {
		return User{}, apperrors.Internal("failed to generate user id", err)
	}

	user := User{
		ID:           userID,
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now().UTC(),
	}
	if err := s.repo.Create(ctx, user); err != nil {
		return User{}, err
	}
	return user, nil
}

func (s *Service) FindByEmail(ctx context.Context, email string) (User, error) {
	return s.repo.FindByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
}

func (s *Service) FindByID(ctx context.Context, userID string) (User, error) {
	return s.repo.FindByID(ctx, userID)
}
