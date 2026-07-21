package channels

import (
	"context"
	"errors"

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

func (r *Repository) CreateWithCreator(ctx context.Context, channel Channel, creatorID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return apperrors.Internal("failed to start channel transaction", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO channels (id, name, description, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, channel.ID, channel.Name, channel.Description, channel.CreatedBy, channel.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return apperrors.Conflict("a channel with this name already exists")
		}
		return apperrors.Internal("failed to create channel", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO channel_members (channel_id, user_id, joined_at)
		VALUES ($1, $2, now())
		ON CONFLICT (channel_id, user_id) DO NOTHING
	`, channel.ID, creatorID)
	if err != nil {
		return apperrors.Internal("failed to join creator to channel", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return apperrors.Internal("failed to commit channel transaction", err)
	}
	return nil
}

func (r *Repository) ListPublic(ctx context.Context, viewerID string) ([]Channel, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			c.id,
			c.name,
			c.description,
			c.created_by,
			c.created_at,
			EXISTS (
				SELECT 1 FROM channel_members cm
				WHERE cm.channel_id = c.id AND cm.user_id = $1
			) AS joined,
			COUNT(cm_all.user_id)::int AS member_count
		FROM channels c
		LEFT JOIN channel_members cm_all ON cm_all.channel_id = c.id
		GROUP BY c.id
		ORDER BY c.created_at ASC
	`, viewerID)
	if err != nil {
		return nil, apperrors.Internal("failed to list channels", err)
	}
	defer rows.Close()

	result := []Channel{}
	for rows.Next() {
		var channel Channel
		if err := rows.Scan(
			&channel.ID,
			&channel.Name,
			&channel.Description,
			&channel.CreatedBy,
			&channel.CreatedAt,
			&channel.Joined,
			&channel.MemberCount,
		); err != nil {
			return nil, apperrors.Internal("failed to read channel", err)
		}
		result = append(result, channel)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed to iterate channels", err)
	}
	return result, nil
}

func (r *Repository) FindByID(ctx context.Context, channelID string, viewerID string) (Channel, error) {
	var channel Channel
	err := r.pool.QueryRow(ctx, `
		SELECT
			c.id,
			c.name,
			c.description,
			c.created_by,
			c.created_at,
			EXISTS (
				SELECT 1 FROM channel_members cm
				WHERE cm.channel_id = c.id AND cm.user_id = $2
			) AS joined,
			COUNT(cm_all.user_id)::int AS member_count
		FROM channels c
		LEFT JOIN channel_members cm_all ON cm_all.channel_id = c.id
		WHERE c.id = $1
		GROUP BY c.id
	`, channelID, viewerID).Scan(
		&channel.ID,
		&channel.Name,
		&channel.Description,
		&channel.CreatedBy,
		&channel.CreatedAt,
		&channel.Joined,
		&channel.MemberCount,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Channel{}, apperrors.NotFound("channel not found")
		}
		return Channel{}, apperrors.Internal("failed to fetch channel", err)
	}
	return channel, nil
}

func (r *Repository) Join(ctx context.Context, channelID, userID string) error {
	tag, err := r.pool.Exec(ctx, `
		INSERT INTO channel_members (channel_id, user_id, joined_at)
		SELECT id, $2, now()
		FROM channels
		WHERE id = $1
		ON CONFLICT (channel_id, user_id) DO NOTHING
	`, channelID, userID)
	if err != nil {
		return apperrors.Internal("failed to join channel", err)
	}
	if tag.RowsAffected() == 0 {
		exists, err := r.Exists(ctx, channelID)
		if err != nil {
			return err
		}
		if !exists {
			return apperrors.NotFound("channel not found")
		}
	}
	return nil
}

func (r *Repository) IsMember(ctx context.Context, channelID, userID string) (bool, error) {
	var isMember bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM channel_members
			WHERE channel_id = $1 AND user_id = $2
		)
	`, channelID, userID).Scan(&isMember)
	if err != nil {
		return false, apperrors.Internal("failed to check channel membership", err)
	}
	return isMember, nil
}

func (r *Repository) Exists(ctx context.Context, channelID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM channels WHERE id = $1)`, channelID).Scan(&exists)
	if err != nil {
		return false, apperrors.Internal("failed to check channel existence", err)
	}
	return exists, nil
}

func (r *Repository) UpdateLastRead(ctx context.Context, channelID, userID, messageID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE channel_members
		SET last_read_message_id = $3, last_read_at = now()
		WHERE channel_id = $1 AND user_id = $2
	`, channelID, userID, messageID)
	if err != nil {
		return apperrors.Internal("failed to update channel read position", err)
	}
	return nil
}
