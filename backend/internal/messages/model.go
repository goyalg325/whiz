package messages

import "time"

type Message struct {
	ID              string    `json:"id"`
	ChannelID       string    `json:"channel_id"`
	UserID          string    `json:"user_id"`
	UserName        string    `json:"user_name"`
	Body            string    `json:"body"`
	ParentMessageID *string   `json:"parent_message_id,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	ReplyCount      int       `json:"reply_count"`
}

type SendInput struct {
	ChannelID       string
	UserID          string
	UserName        string
	Body            string
	ParentMessageID *string
}

type AISuggestion struct {
	ID               string    `json:"id"`
	ChannelID        string    `json:"channel_id"`
	TriggerMessageID string    `json:"trigger_message_id"`
	SourceMessageID  *string   `json:"source_message_id,omitempty"`
	SourceChannelID  *string   `json:"source_channel_id,omitempty"`
	Body             string    `json:"body"`
	Confidence       float64   `json:"confidence"`
	CreatedAt        time.Time `json:"created_at"`
}

type ChannelSummary struct {
	ID            string    `json:"id"`
	ChannelID     string    `json:"channel_id"`
	UserID        string    `json:"user_id"`
	Body          string    `json:"body"`
	FromMessageID *string   `json:"from_message_id,omitempty"`
	ToMessageID   *string   `json:"to_message_id,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type MessageEmbedding struct {
	MessageID  string
	Model      string
	Dimensions int
	Values     []float64
	CreatedAt  time.Time
}

type ScoredMessage struct {
	Message
	Similarity float64
}
