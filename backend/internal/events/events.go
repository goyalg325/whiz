package events

import "time"

const (
	ChannelCreated      = "channel.created"
	MessageCreated      = "message.created"
	AISuggestionCreated = "ai.suggestion.created"
	SummaryReady        = "summary.ready"
	Error               = "error"
)

type Event struct {
	Type      string    `json:"type"`
	ChannelID string    `json:"channel_id,omitempty"`
	UserID    string    `json:"user_id,omitempty"`
	Payload   any       `json:"payload,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func New(eventType string, payload any) Event {
	return Event{
		Type:      eventType,
		Payload:   payload,
		CreatedAt: time.Now().UTC(),
	}
}
