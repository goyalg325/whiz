package jobs

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/jackc/pgx/v5"

	"whiz/backend/internal/events"
	"whiz/backend/internal/messages"
)

type AIService interface {
	ProcessMessageEmbedding(ctx context.Context, messageID string) error
	ProcessContextSuggestion(ctx context.Context, channelID, userID, messageID string) (*messages.AISuggestion, error)
	ProcessUnreadSummary(ctx context.Context, channelID, userID string) (*messages.ChannelSummary, error)
}

type Publisher interface {
	PublishChannel(channelID string, event events.Event)
	PublishUser(userID string, event events.Event)
}

type Processor struct {
	repo        *Repository
	ai          AIService
	publisher   Publisher
	maxAttempts int
}

func NewProcessor(repo *Repository, ai AIService, publisher Publisher) *Processor {
	return &Processor{
		repo:        repo,
		ai:          ai,
		publisher:   publisher,
		maxAttempts: 3,
	}
}

func (p *Processor) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := p.ProcessOnce(ctx); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("ai job processor error: %v", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (p *Processor) ProcessOnce(ctx context.Context) error {
	job, err := p.repo.ReserveNext(ctx)
	if err != nil {
		return err
	}

	switch job.Type {
	case messages.JobMessageEmbedding:
		err = p.ai.ProcessMessageEmbedding(ctx, job.MessageID)
	case messages.JobContextSuggestion:
		err = p.processContextSuggestion(ctx, job)
	case messages.JobUnreadSummary:
		err = p.processUnreadSummary(ctx, job)
	default:
		err = errors.New("unknown AI job type: " + job.Type)
	}

	if err != nil {
		log.Printf("ai job failed type=%s message_id=%s attempt=%d: %v", job.Type, job.MessageID, job.Attempts, err)
		return p.repo.Fail(ctx, job, err, p.maxAttempts)
	}
	return p.repo.Complete(ctx, job.ID)
}

func (p *Processor) processContextSuggestion(ctx context.Context, job Job) error {
	suggestion, err := p.ai.ProcessContextSuggestion(ctx, job.ChannelID, job.UserID, job.MessageID)
	if err != nil {
		return err
	}
	if suggestion == nil {
		return nil
	}

	if p.publisher != nil {
		event := events.New(events.AISuggestionCreated, suggestion)
		event.ChannelID = job.ChannelID
		p.publisher.PublishChannel(job.ChannelID, event)
	}
	return nil
}

func (p *Processor) processUnreadSummary(ctx context.Context, job Job) error {
	summary, err := p.ai.ProcessUnreadSummary(ctx, job.ChannelID, job.UserID)
	if err != nil {
		return err
	}
	if summary == nil {
		return nil
	}

	if p.publisher != nil {
		event := events.New(events.SummaryReady, summary)
		event.ChannelID = job.ChannelID
		event.UserID = job.UserID
		p.publisher.PublishUser(job.UserID, event)
	}
	return nil
}
