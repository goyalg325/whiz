package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"whiz/backend/internal/apperrors"
	"whiz/backend/internal/id"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Enqueue(ctx context.Context, jobType, channelID, userID, messageID string, payload map[string]any) error {
	if payload == nil {
		payload = map[string]any{}
	}
	jobID, err := id.New()
	if err != nil {
		return apperrors.Internal("failed to generate job id", err)
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return apperrors.BadRequest("job payload must be JSON serializable")
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO ai_jobs (
			id, type, status, channel_id, user_id, message_id,
			payload, attempts, available_at, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, 0, now(), now(), now())
	`, jobID, jobType, StatusQueued, channelID, userID, messageID, payloadJSON)
	if err != nil {
		return apperrors.Internal("failed to enqueue AI job", err)
	}
	return nil
}

func (r *Repository) ReserveNext(ctx context.Context) (Job, error) {
	if _, err := r.pool.Exec(ctx, `
		UPDATE ai_jobs
		SET status = $1,
			locked_at = NULL,
			available_at = now(),
			updated_at = now()
		WHERE status = $2
		  AND locked_at < now() - interval '2 minutes'
	`, StatusQueued, StatusProcessing); err != nil {
		return Job{}, apperrors.Internal("failed to release stale AI jobs", err)
	}

	var job Job
	var payloadBytes []byte
	err := r.pool.QueryRow(ctx, `
		WITH next_job AS (
			SELECT id
			FROM ai_jobs
			WHERE status = $1 AND available_at <= now()
			ORDER BY created_at ASC
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		UPDATE ai_jobs j
		SET status = $2,
			locked_at = now(),
			attempts = attempts + 1,
			updated_at = now()
		FROM next_job
		WHERE j.id = next_job.id
		RETURNING j.id, j.type, j.status, j.channel_id, j.user_id,
		          COALESCE(j.message_id, ''), j.payload, j.attempts,
		          j.last_error, j.available_at, j.created_at, j.updated_at
	`, StatusQueued, StatusProcessing).Scan(
		&job.ID,
		&job.Type,
		&job.Status,
		&job.ChannelID,
		&job.UserID,
		&job.MessageID,
		&payloadBytes,
		&job.Attempts,
		&job.LastError,
		&job.AvailableAt,
		&job.CreatedAt,
		&job.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Job{}, pgx.ErrNoRows
		}
		return Job{}, apperrors.Internal("failed to reserve AI job", err)
	}
	if len(payloadBytes) > 0 {
		if err := json.Unmarshal(payloadBytes, &job.Payload); err != nil {
			return Job{}, apperrors.Internal("failed to decode job payload", err)
		}
	}
	return job, nil
}

func (r *Repository) Complete(ctx context.Context, jobID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE ai_jobs
		SET status = $2,
			locked_at = NULL,
			updated_at = now()
		WHERE id = $1
	`, jobID, StatusCompleted)
	if err != nil {
		return apperrors.Internal("failed to complete AI job", err)
	}
	return nil
}

func (r *Repository) Fail(ctx context.Context, job Job, cause error, maxAttempts int) error {
	status := StatusQueued
	availableAt := time.Now().UTC().Add(time.Duration(job.Attempts*job.Attempts) * time.Second)
	if job.Attempts >= maxAttempts {
		status = StatusFailed
		availableAt = time.Now().UTC()
	}

	message := "job failed"
	if cause != nil {
		message = cause.Error()
	}

	_, err := r.pool.Exec(ctx, `
		UPDATE ai_jobs
		SET status = $2,
			last_error = $3,
			available_at = $4,
			locked_at = NULL,
			updated_at = now()
		WHERE id = $1
	`, job.ID, status, message, availableAt)
	if err != nil {
		return apperrors.Internal("failed to mark AI job failed", err)
	}
	return nil
}
