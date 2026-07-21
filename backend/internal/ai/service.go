package ai

import (
	"context"
	"log"
	"strings"
	"time"

	"whiz/backend/internal/id"
	"whiz/backend/internal/messages"
)

type Client interface {
	Suggest(ctx context.Context, trigger messages.Message, candidates []messages.Message) (SuggestionDecision, error)
	Summarize(ctx context.Context, unread []messages.Message) (SummaryDecision, error)
	EmbedDocument(ctx context.Context, message messages.Message) (EmbeddingResult, error)
	EmbedQuery(ctx context.Context, message messages.Message) (EmbeddingResult, error)
}

type Service struct {
	messages *messages.Repository
	client   Client
}

const (
	aiContextUnavailablePrefix = "AI context is unavailable: "
	aiSummaryUnavailablePrefix = "AI summary is unavailable: "
)

func NewService(messages *messages.Repository, client Client) *Service {
	return &Service{messages: messages, client: client}
}

func (s *Service) ProcessMessageEmbedding(ctx context.Context, messageID string) error {
	if s.client == nil || strings.TrimSpace(messageID) == "" {
		return nil
	}

	msg, err := s.messages.FindByID(ctx, messageID)
	if err != nil {
		return err
	}
	result, err := s.client.EmbedDocument(ctx, msg)
	if err != nil {
		return err
	}

	return s.messages.UpsertMessageEmbedding(ctx, messages.MessageEmbedding{
		MessageID:  msg.ID,
		Model:      result.Model,
		Dimensions: result.Dimensions,
		Values:     result.Values,
		CreatedAt:  time.Now().UTC(),
	})
}

func (s *Service) ProcessContextSuggestion(ctx context.Context, channelID, userID, messageID string) (*messages.AISuggestion, error) {
	trigger, err := s.messages.FindByID(ctx, messageID)
	if err != nil {
		return nil, err
	}
	if trigger.ChannelID != channelID || !looksContextSensitive(trigger.Body) {
		return nil, nil
	}
	if s.client == nil {
		return s.createUnavailableSuggestion(ctx, channelID, messageID, "Gemini is not configured. Set GEMINI_API_KEY in backend/.env and restart the backend.")
	}

	semantic, err := s.semanticCandidates(ctx, userID, trigger, 30)
	if err != nil {
		log.Printf("AI context retrieval failed for message_id=%s: %v", messageID, err)
		return s.createUnavailableSuggestion(ctx, channelID, messageID, "Gemini embedding or vector retrieval failed. Check the backend logs for the exact safe error, then verify API key, quota, network access, and pgvector.")
	}
	recent, err := s.messages.ListRetrievalCandidates(ctx, userID, messageID, 120)
	if err != nil {
		return nil, err
	}

	candidates := buildCandidateSet(trigger, semantic, recent, 20)
	if len(candidates) == 0 {
		return nil, nil
	}

	decision, err := s.client.Suggest(ctx, trigger, candidates)
	if err != nil {
		log.Printf("AI context generation failed for message_id=%s: %v", messageID, err)
		return s.createUnavailableSuggestion(ctx, channelID, messageID, "Gemini generation failed. Check the backend logs for the exact safe error, then verify API key, quota, network access, and model access.")
	}

	if !decision.ShouldSuggest || strings.TrimSpace(decision.Body) == "" {
		return nil, nil
	}

	suggestionID, err := id.New()
	if err != nil {
		return nil, err
	}

	sourceMessageID := firstNonEmpty(decision.SourceMessageID, candidates[0].ID)
	sourceChannelID := ""
	for _, candidate := range candidates {
		if candidate.ID == sourceMessageID {
			sourceChannelID = candidate.ChannelID
			break
		}
	}

	suggestion := messages.AISuggestion{
		ID:               suggestionID,
		ChannelID:        channelID,
		TriggerMessageID: messageID,
		SourceMessageID:  &sourceMessageID,
		Body:             strings.TrimSpace(decision.Body),
		Confidence:       clampConfidence(decision.Confidence),
		CreatedAt:        time.Now().UTC(),
	}
	if sourceChannelID != "" {
		suggestion.SourceChannelID = &sourceChannelID
	}
	created, err := s.messages.CreateSuggestion(ctx, suggestion)
	if err != nil {
		return nil, err
	}
	if !created {
		return nil, nil
	}
	return &suggestion, nil
}

func (s *Service) createUnavailableSuggestion(ctx context.Context, channelID, messageID, reason string) (*messages.AISuggestion, error) {
	suggestionID, err := id.New()
	if err != nil {
		return nil, err
	}
	body := aiContextUnavailablePrefix + strings.TrimSpace(reason)
	suggestion := messages.AISuggestion{
		ID:               suggestionID,
		ChannelID:        channelID,
		TriggerMessageID: messageID,
		Body:             body,
		Confidence:       0,
		CreatedAt:        time.Now().UTC(),
	}
	created, err := s.messages.CreateSuggestion(ctx, suggestion)
	if err != nil {
		return nil, err
	}
	if !created {
		return nil, nil
	}
	return &suggestion, nil
}

func (s *Service) semanticCandidates(ctx context.Context, userID string, trigger messages.Message, limit int) ([]messages.Message, error) {
	if s.client == nil {
		return nil, nil
	}

	queryEmbedding, err := s.client.EmbedQuery(ctx, trigger)
	if err != nil {
		return nil, err
	}

	matches, err := s.messages.ListSimilarMessages(ctx, userID, trigger.ID, queryEmbedding.Model, queryEmbedding.Values, limit)
	if err != nil {
		return nil, err
	}

	result := make([]messages.Message, 0, len(matches))
	for _, match := range matches {
		if match.Similarity <= 0 {
			continue
		}
		result = append(result, match.Message)
	}
	return result, nil
}

func (s *Service) ProcessUnreadSummary(ctx context.Context, channelID, userID string) (*messages.ChannelSummary, error) {
	unread, err := s.messages.ListUnreadMessages(ctx, channelID, userID, 80)
	if err != nil {
		return nil, err
	}
	summaryMessages := unread
	if len(summaryMessages) == 0 {
		summaryMessages, err = s.messages.ListRecentChannelMessages(ctx, channelID, 80)
		if err != nil {
			return nil, err
		}
	}
	if len(summaryMessages) == 0 {
		return nil, nil
	}

	if s.client == nil {
		return s.createSummary(ctx, channelID, userID, summaryMessages, aiSummaryUnavailablePrefix+"Gemini is not configured. Set GEMINI_API_KEY in backend/.env and restart the backend.")
	}

	decision, err := s.client.Summarize(ctx, summaryMessages)
	if err != nil || strings.TrimSpace(decision.Body) == "" {
		if err != nil {
			log.Printf("AI summary generation failed for channel_id=%s user_id=%s: %v", channelID, userID, err)
		}
		return s.createSummary(ctx, channelID, userID, summaryMessages, aiSummaryUnavailablePrefix+"Gemini generation failed. Check the backend logs for the exact safe error, then verify API key, quota, network access, and model access.")
	}

	return s.createSummary(ctx, channelID, userID, summaryMessages, decision.Body)
}

func (s *Service) createSummary(ctx context.Context, channelID, userID string, summaryMessages []messages.Message, body string) (*messages.ChannelSummary, error) {
	if len(summaryMessages) == 0 || strings.TrimSpace(body) == "" {
		return nil, nil
	}

	summaryID, err := id.New()
	if err != nil {
		return nil, err
	}
	fromMessageID := summaryMessages[0].ID
	toMessageID := summaryMessages[len(summaryMessages)-1].ID
	summary := messages.ChannelSummary{
		ID:            summaryID,
		ChannelID:     channelID,
		UserID:        userID,
		Body:          strings.TrimSpace(body),
		FromMessageID: &fromMessageID,
		ToMessageID:   &toMessageID,
		CreatedAt:     time.Now().UTC(),
	}
	if err := s.messages.CreateSummary(ctx, summary); err != nil {
		return nil, err
	}
	return &summary, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func clampConfidence(value float64) float64 {
	if value <= 0 {
		return 0.65
	}
	if value > 1 {
		return 1
	}
	return value
}
