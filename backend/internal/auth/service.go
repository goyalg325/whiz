package auth

import (
	"context"
	"strings"
	"time"

	"whiz/backend/internal/apperrors"
	"whiz/backend/internal/users"
)

type Service struct {
	users  *users.Service
	tokens *TokenManager
}

type AuthResult struct {
	AccessToken string           `json:"access_token"`
	TokenType   string           `json:"token_type"`
	ExpiresAt   int64            `json:"expires_at"`
	User        users.PublicUser `json:"user"`
}

func NewService(users *users.Service, tokens *TokenManager) *Service {
	return &Service{users: users, tokens: tokens}
}

func (s *Service) Register(ctx context.Context, name, email, password string) (AuthResult, error) {
	passwordHash, err := HashPassword(password)
	if err != nil {
		return AuthResult{}, apperrors.BadRequest(err.Error())
	}

	user, err := s.users.Create(ctx, name, email, passwordHash)
	if err != nil {
		return AuthResult{}, err
	}
	return s.issue(user)
}

func (s *Service) Login(ctx context.Context, email, password string) (AuthResult, error) {
	user, err := s.users.FindByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		return AuthResult{}, apperrors.Unauthorized("invalid email or password")
	}
	if !VerifyPassword(password, user.PasswordHash) {
		return AuthResult{}, apperrors.Unauthorized("invalid email or password")
	}
	return s.issue(user)
}

func (s *Service) issue(user users.User) (AuthResult, error) {
	token, claims, err := s.tokens.Issue(user.ID, user.Email, user.Name)
	if err != nil {
		return AuthResult{}, apperrors.Internal("failed to issue access token", err)
	}
	return AuthResult{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresAt:   claims.ExpiresAt,
		User:        user.Public(),
	}, nil
}

func DefaultTokenTTL() time.Duration {
	return 24 * time.Hour
}
