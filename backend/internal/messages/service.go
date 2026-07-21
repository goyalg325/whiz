package messages

import (
	"context"
	"strings"
	"time"

	"whiz/backend/internal/apperrors"
	"whiz/backend/internal/events"
	"whiz/backend/internal/id"
)

const (
	JobMessageEmbedding  = "message_embedding"
	JobContextSuggestion = "context_suggestion"
	JobUnreadSummary     = "unread_summary"
)

type ChannelGuard interface {
	EnsureMember(ctx context.Context, channelID, userID string) error
	UpdateLastRead(ctx context.Context, channelID, userID, messageID string) error
}

type JobDispatcher interface {
	Enqueue(ctx context.Context, jobType, channelID, userID, messageID string, payload map[string]any) error
}

type Publisher interface {
	PublishChannel(channelID string, event events.Event)
	PublishUser(userID string, event events.Event)
}

type Service struct {
	repo      *Repository
	channels  ChannelGuard
	jobs      JobDispatcher
	publisher Publisher
}

func NewService(repo *Repository, channels ChannelGuard, jobs JobDispatcher, publisher Publisher) *Service {
	return &Service{
		repo:      repo,
		channels:  channels,
		jobs:      jobs,
		publisher: publisher,
	}
}

func (s *Service) Send(ctx context.Context, input SendInput) (Message, error) {
	if err := s.validateSendInput(input); err != nil {
		return Message{}, err
	}
	if err := s.channels.EnsureMember(ctx, input.ChannelID, input.UserID); err != nil {
		return Message{}, err
	}

	if input.ParentMessageID != nil {
		parent, err := s.repo.FindByID(ctx, *input.ParentMessageID)
		if err != nil {
			return Message{}, err
		}
		if parent.ChannelID != input.ChannelID || parent.ParentMessageID != nil {
			return Message{}, apperrors.BadRequest("parent message must be a top-level message in this channel")
		}
	}

	messageID, err := id.New()
	if err != nil {
		return Message{}, apperrors.Internal("failed to generate message id", err)
	}

	message := Message{
		ID:              messageID,
		ChannelID:       input.ChannelID,
		UserID:          input.UserID,
		UserName:        input.UserName,
		Body:            strings.TrimSpace(input.Body),
		ParentMessageID: input.ParentMessageID,
		CreatedAt:       time.Now().UTC(),
	}
	if err := s.repo.Create(ctx, message); err != nil {
		return Message{}, err
	}
	_ = s.channels.UpdateLastRead(ctx, input.ChannelID, input.UserID, message.ID)

	if s.jobs != nil {
		_ = s.jobs.Enqueue(ctx, JobMessageEmbedding, input.ChannelID, input.UserID, message.ID, map[string]any{})
		_ = s.jobs.Enqueue(ctx, JobContextSuggestion, input.ChannelID, input.UserID, message.ID, map[string]any{})
	}
	if s.publisher != nil {
		event := events.New(events.MessageCreated, message)
		event.ChannelID = input.ChannelID
		s.publisher.PublishChannel(input.ChannelID, event)
	}
	return message, nil
}

func (s *Service) ListChannelMessages(ctx context.Context, channelID, userID string, limit int, before *time.Time) ([]Message, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if err := s.channels.EnsureMember(ctx, channelID, userID); err != nil {
		return nil, err
	}
	messages, err := s.repo.ListByChannel(ctx, channelID, limit, before)
	if err != nil {
		return nil, err
	}
	if len(messages) > 0 {
		_ = s.channels.UpdateLastRead(ctx, channelID, userID, messages[len(messages)-1].ID)
	}
	return messages, nil
}

func (s *Service) ListThreadReplies(ctx context.Context, channelID, userID, parentMessageID string, limit int) ([]Message, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if err := s.channels.EnsureMember(ctx, channelID, userID); err != nil {
		return nil, err
	}
	parent, err := s.repo.FindByID(ctx, parentMessageID)
	if err != nil {
		return nil, err
	}
	if parent.ChannelID != channelID || parent.ParentMessageID != nil {
		return nil, apperrors.BadRequest("parent message must be a top-level message in this channel")
	}
	return s.repo.ListThreadReplies(ctx, channelID, parentMessageID, limit)
}

func (s *Service) ListSuggestions(ctx context.Context, channelID, userID, messageID string) ([]AISuggestion, error) {
	if err := s.channels.EnsureMember(ctx, channelID, userID); err != nil {
		return nil, err
	}
	msg, err := s.repo.FindByID(ctx, messageID)
	if err != nil {
		return nil, err
	}
	if msg.ChannelID != channelID {
		return nil, apperrors.NotFound("message not found in this channel")
	}
	return s.repo.ListSuggestions(ctx, messageID)
}

func (s *Service) RequestSuggestion(ctx context.Context, channelID, userID, messageID string) error {
	if err := s.channels.EnsureMember(ctx, channelID, userID); err != nil {
		return err
	}
	msg, err := s.repo.FindByID(ctx, messageID)
	if err != nil {
		return err
	}
	if msg.ChannelID != channelID {
		return apperrors.NotFound("message not found in this channel")
	}
	if s.jobs == nil {
		return apperrors.Internal("AI job dispatcher is unavailable", nil)
	}
	return s.jobs.Enqueue(ctx, JobContextSuggestion, channelID, userID, messageID, map[string]any{
		"requested_by": "context_button",
	})
}

func (s *Service) RequestSummary(ctx context.Context, channelID, userID string) error {
	if err := s.channels.EnsureMember(ctx, channelID, userID); err != nil {
		return err
	}
	if s.jobs == nil {
		return apperrors.Internal("AI job dispatcher is unavailable", nil)
	}
	return s.jobs.Enqueue(ctx, JobUnreadSummary, channelID, userID, "", map[string]any{})
}

func (s *Service) LatestSummary(ctx context.Context, channelID, userID string) (ChannelSummary, error) {
	if err := s.channels.EnsureMember(ctx, channelID, userID); err != nil {
		return ChannelSummary{}, err
	}
	return s.repo.LatestSummary(ctx, channelID, userID)
}

func (s *Service) validateSendInput(input SendInput) error {
	if strings.TrimSpace(input.ChannelID) == "" {
		return apperrors.BadRequest("channel id is required")
	}
	if strings.TrimSpace(input.UserID) == "" {
		return apperrors.Unauthorized("missing authenticated user")
	}
	body := strings.TrimSpace(input.Body)
	if body == "" {
		return apperrors.BadRequest("message body is required")
	}
	if len([]rune(body)) > 4000 {
		return apperrors.BadRequest("message body must be 4000 characters or fewer")
	}
	return nil
}
