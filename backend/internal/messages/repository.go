package messages

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"whiz/backend/internal/apperrors"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, msg Message) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO messages (id, channel_id, user_id, parent_message_id, body, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, msg.ID, msg.ChannelID, msg.UserID, msg.ParentMessageID, msg.Body, msg.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return apperrors.BadRequest("invalid channel, user, or parent message")
		}
		return apperrors.Internal("failed to create message", err)
	}
	return nil
}

func (r *Repository) ListByChannel(ctx context.Context, channelID string, limit int, before *time.Time) ([]Message, error) {
	args := []any{channelID, limit}
	beforeClause := ""
	if before != nil {
		beforeClause = "AND m.created_at < $3"
		args = append(args, *before)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT
			m.id,
			m.channel_id,
			m.user_id,
			u.name,
			m.body,
			m.parent_message_id,
			m.created_at,
			COUNT(replies.id)::int AS reply_count
		FROM messages m
		JOIN users u ON u.id = m.user_id
		LEFT JOIN messages replies ON replies.parent_message_id = m.id
		WHERE m.channel_id = $1
		  AND m.parent_message_id IS NULL
		  `+beforeClause+`
		GROUP BY m.id, u.name
		ORDER BY m.created_at DESC
		LIMIT $2
	`, args...)
	if err != nil {
		return nil, apperrors.Internal("failed to list messages", err)
	}
	defer rows.Close()

	messages, err := scanMessages(rows)
	if err != nil {
		return nil, err
	}
	reverse(messages)
	return messages, nil
}

func (r *Repository) ListThreadReplies(ctx context.Context, channelID, parentMessageID string, limit int) ([]Message, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			m.id,
			m.channel_id,
			m.user_id,
			u.name,
			m.body,
			m.parent_message_id,
			m.created_at,
			0 AS reply_count
		FROM messages m
		JOIN users u ON u.id = m.user_id
		WHERE m.channel_id = $1
		  AND m.parent_message_id = $2
		ORDER BY m.created_at ASC
		LIMIT $3
	`, channelID, parentMessageID, limit)
	if err != nil {
		return nil, apperrors.Internal("failed to list thread replies", err)
	}
	defer rows.Close()
	return scanMessages(rows)
}

func (r *Repository) FindByID(ctx context.Context, messageID string) (Message, error) {
	var msg Message
	err := r.pool.QueryRow(ctx, `
		SELECT
			m.id,
			m.channel_id,
			m.user_id,
			u.name,
			m.body,
			m.parent_message_id,
			m.created_at,
			COUNT(replies.id)::int AS reply_count
		FROM messages m
		JOIN users u ON u.id = m.user_id
		LEFT JOIN messages replies ON replies.parent_message_id = m.id
		WHERE m.id = $1
		GROUP BY m.id, u.name
	`, messageID).Scan(
		&msg.ID,
		&msg.ChannelID,
		&msg.UserID,
		&msg.UserName,
		&msg.Body,
		&msg.ParentMessageID,
		&msg.CreatedAt,
		&msg.ReplyCount,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Message{}, apperrors.NotFound("message not found")
		}
		return Message{}, apperrors.Internal("failed to fetch message", err)
	}
	return msg, nil
}

func (r *Repository) ListRetrievalCandidates(ctx context.Context, userID, triggerMessageID string, limit int) ([]Message, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			m.id,
			m.channel_id,
			m.user_id,
			u.name,
			m.body,
			m.parent_message_id,
			m.created_at,
			0 AS reply_count
		FROM messages m
		JOIN users u ON u.id = m.user_id
		JOIN channel_members cm ON cm.channel_id = m.channel_id AND cm.user_id = $1
		WHERE m.id <> $2
		ORDER BY m.created_at DESC
		LIMIT $3
	`, userID, triggerMessageID, limit)
	if err != nil {
		return nil, apperrors.Internal("failed to list retrieval candidates", err)
	}
	defer rows.Close()
	return scanMessages(rows)
}

func (r *Repository) ListUnreadMessages(ctx context.Context, channelID, userID string, limit int) ([]Message, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			m.id,
			m.channel_id,
			m.user_id,
			u.name,
			m.body,
			m.parent_message_id,
			m.created_at,
			0 AS reply_count
		FROM messages m
		JOIN users u ON u.id = m.user_id
		JOIN channel_members cm ON cm.channel_id = m.channel_id AND cm.user_id = $2
		WHERE m.channel_id = $1
		  AND (
			cm.last_read_at IS NULL
			OR m.created_at > cm.last_read_at
		  )
		ORDER BY m.created_at ASC
		LIMIT $3
	`, channelID, userID, limit)
	if err != nil {
		return nil, apperrors.Internal("failed to list unread messages", err)
	}
	defer rows.Close()
	return scanMessages(rows)
}

func (r *Repository) ListRecentChannelMessages(ctx context.Context, channelID string, limit int) ([]Message, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, `
		SELECT
			m.id,
			m.channel_id,
			m.user_id,
			u.name,
			m.body,
			m.parent_message_id,
			m.created_at,
			0 AS reply_count
		FROM messages m
		JOIN users u ON u.id = m.user_id
		WHERE m.channel_id = $1
		ORDER BY m.created_at DESC
		LIMIT $2
	`, channelID, limit)
	if err != nil {
		return nil, apperrors.Internal("failed to list recent messages for summary", err)
	}
	defer rows.Close()

	messages, err := scanMessages(rows)
	if err != nil {
		return nil, err
	}
	reverse(messages)
	return messages, nil
}

func (r *Repository) CreateSuggestion(ctx context.Context, suggestion AISuggestion) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM ai_suggestions
			WHERE trigger_message_id = $1
			  AND COALESCE(source_message_id, '') = COALESCE($2::text, '')
		)
	`, suggestion.TriggerMessageID, suggestion.SourceMessageID).Scan(&exists)
	if err != nil {
		return false, apperrors.Internal("failed to check existing AI suggestion", err)
	}
	if exists {
		return false, nil
	}

	tag, err := r.pool.Exec(ctx, `
		INSERT INTO ai_suggestions (
			id, channel_id, trigger_message_id, source_message_id,
			source_channel_id, body, confidence, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT DO NOTHING
	`, suggestion.ID, suggestion.ChannelID, suggestion.TriggerMessageID, suggestion.SourceMessageID,
		suggestion.SourceChannelID, suggestion.Body, suggestion.Confidence, suggestion.CreatedAt)
	if err != nil {
		return false, apperrors.Internal("failed to create AI suggestion", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repository) ListSuggestions(ctx context.Context, triggerMessageID string) ([]AISuggestion, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, channel_id, trigger_message_id, source_message_id,
		       source_channel_id, body, confidence, created_at
		FROM ai_suggestions
		WHERE trigger_message_id = $1
		ORDER BY created_at DESC
	`, triggerMessageID)
	if err != nil {
		return nil, apperrors.Internal("failed to list AI suggestions", err)
	}
	defer rows.Close()

	result := []AISuggestion{}
	for rows.Next() {
		var suggestion AISuggestion
		if err := rows.Scan(
			&suggestion.ID,
			&suggestion.ChannelID,
			&suggestion.TriggerMessageID,
			&suggestion.SourceMessageID,
			&suggestion.SourceChannelID,
			&suggestion.Body,
			&suggestion.Confidence,
			&suggestion.CreatedAt,
		); err != nil {
			return nil, apperrors.Internal("failed to read AI suggestion", err)
		}
		result = append(result, suggestion)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed to iterate AI suggestions", err)
	}
	return result, nil
}

func (r *Repository) CreateSummary(ctx context.Context, summary ChannelSummary) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO channel_summaries (
			id, channel_id, user_id, body, from_message_id, to_message_id, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, summary.ID, summary.ChannelID, summary.UserID, summary.Body,
		summary.FromMessageID, summary.ToMessageID, summary.CreatedAt)
	if err != nil {
		return apperrors.Internal("failed to create channel summary", err)
	}
	return nil
}

func (r *Repository) LatestSummary(ctx context.Context, channelID, userID string) (ChannelSummary, error) {
	var summary ChannelSummary
	err := r.pool.QueryRow(ctx, `
		SELECT id, channel_id, user_id, body, from_message_id, to_message_id, created_at
		FROM channel_summaries
		WHERE channel_id = $1 AND user_id = $2
		ORDER BY created_at DESC
		LIMIT 1
	`, channelID, userID).Scan(
		&summary.ID,
		&summary.ChannelID,
		&summary.UserID,
		&summary.Body,
		&summary.FromMessageID,
		&summary.ToMessageID,
		&summary.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ChannelSummary{}, apperrors.NotFound("summary not found")
		}
		return ChannelSummary{}, apperrors.Internal("failed to fetch channel summary", err)
	}
	return summary, nil
}

func scanMessages(rows pgx.Rows) ([]Message, error) {
	result := []Message{}
	for rows.Next() {
		var msg Message
		if err := rows.Scan(
			&msg.ID,
			&msg.ChannelID,
			&msg.UserID,
			&msg.UserName,
			&msg.Body,
			&msg.ParentMessageID,
			&msg.CreatedAt,
			&msg.ReplyCount,
		); err != nil {
			return nil, apperrors.Internal("failed to read message", err)
		}
		result = append(result, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed to iterate messages", err)
	}
	return result, nil
}

func reverse(messages []Message) {
	for left, right := 0, len(messages)-1; left < right; left, right = left+1, right-1 {
		messages[left], messages[right] = messages[right], messages[left]
	}
}
