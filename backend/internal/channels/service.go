package channels

import (
	"context"
	"strings"
	"time"

	"whiz/backend/internal/apperrors"
	"whiz/backend/internal/events"
	"whiz/backend/internal/id"
)

type Publisher interface {
	PublishAll(event events.Event)
}

type Service struct {
	repo      *Repository
	publisher Publisher
}

func NewService(repo *Repository, publisher Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (Channel, error) {
	name := strings.TrimSpace(input.Name)
	description := strings.TrimSpace(input.Description)
	if name == "" {
		return Channel{}, apperrors.BadRequest("channel name is required")
	}
	if len(name) > 80 {
		return Channel{}, apperrors.BadRequest("channel name must be 80 characters or fewer")
	}
	if input.CreatedBy == "" {
		return Channel{}, apperrors.Unauthorized("missing authenticated user")
	}

	channelID, err := id.New()
	if err != nil {
		return Channel{}, apperrors.Internal("failed to generate channel id", err)
	}

	channel := Channel{
		ID:          channelID,
		Name:        name,
		Description: description,
		CreatedBy:   input.CreatedBy,
		CreatedAt:   time.Now().UTC(),
		Joined:      true,
		MemberCount: 1,
	}
	if err := s.repo.CreateWithCreator(ctx, channel, input.CreatedBy); err != nil {
		return Channel{}, err
	}
	if s.publisher != nil {
		publicPayload := channel
		publicPayload.Joined = false
		event := events.New(events.ChannelCreated, publicPayload)
		s.publisher.PublishAll(event)
	}
	return channel, nil
}

func (s *Service) ListPublic(ctx context.Context, viewerID string) ([]Channel, error) {
	return s.repo.ListPublic(ctx, viewerID)
}

func (s *Service) Join(ctx context.Context, channelID, userID string) (Channel, error) {
	if strings.TrimSpace(channelID) == "" {
		return Channel{}, apperrors.BadRequest("channel id is required")
	}
	if err := s.repo.Join(ctx, channelID, userID); err != nil {
		return Channel{}, err
	}
	return s.repo.FindByID(ctx, channelID, userID)
}

func (s *Service) EnsureMember(ctx context.Context, channelID, userID string) error {
	isMember, err := s.repo.IsMember(ctx, channelID, userID)
	if err != nil {
		return err
	}
	if !isMember {
		exists, err := s.repo.Exists(ctx, channelID)
		if err != nil {
			return err
		}
		if !exists {
			return apperrors.NotFound("channel not found")
		}
		return apperrors.Forbidden("join the channel before posting")
	}
	return nil
}

func (s *Service) UpdateLastRead(ctx context.Context, channelID, userID, messageID string) error {
	return s.repo.UpdateLastRead(ctx, channelID, userID, messageID)
}
