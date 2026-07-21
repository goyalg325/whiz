package messages

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"whiz/backend/internal/apperrors"
)

func (r *Repository) UpsertMessageEmbedding(ctx context.Context, embedding MessageEmbedding) error {
	if strings.TrimSpace(embedding.MessageID) == "" || strings.TrimSpace(embedding.Model) == "" || len(embedding.Values) == 0 {
		return apperrors.BadRequest("message embedding is incomplete")
	}
	if embedding.Dimensions <= 0 {
		embedding.Dimensions = len(embedding.Values)
	}
	if embedding.CreatedAt.IsZero() {
		embedding.CreatedAt = time.Now().UTC()
	}

	valuesJSON, err := json.Marshal(embedding.Values)
	if err != nil {
		return apperrors.Internal("failed to encode message embedding", err)
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO message_embeddings (message_id, model, dimensions, embedding, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (message_id) DO UPDATE
		SET model = EXCLUDED.model,
			dimensions = EXCLUDED.dimensions,
			embedding = EXCLUDED.embedding,
			created_at = EXCLUDED.created_at
	`, embedding.MessageID, embedding.Model, embedding.Dimensions, valuesJSON, embedding.CreatedAt)
	if err != nil {
		return apperrors.Internal("failed to store message embedding", err)
	}

	vector, err := vectorLiteral(embedding.Values)
	if err != nil {
		return apperrors.Internal("failed to encode vector embedding", err)
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO message_embedding_vectors (message_id, model, dimensions, embedding, created_at)
		VALUES ($1, $2, $3, $4::vector, $5)
		ON CONFLICT (message_id) DO UPDATE
		SET model = EXCLUDED.model,
			dimensions = EXCLUDED.dimensions,
			embedding = EXCLUDED.embedding,
			created_at = EXCLUDED.created_at
	`, embedding.MessageID, embedding.Model, embedding.Dimensions, vector, embedding.CreatedAt)
	if err != nil && !isOptionalVectorError(err) {
		return apperrors.Internal("failed to store pgvector message embedding", err)
	}

	return nil
}

func (r *Repository) ListSimilarMessages(ctx context.Context, userID, triggerMessageID, model string, queryEmbedding []float64, limit int) ([]ScoredMessage, error) {
	if limit <= 0 {
		limit = 8
	}
	if limit > 50 {
		limit = 50
	}
	if len(queryEmbedding) == 0 {
		return nil, nil
	}

	vectorMatches, usedVector, err := r.listSimilarMessagesWithVector(ctx, userID, triggerMessageID, model, queryEmbedding, limit)
	if err != nil {
		return nil, err
	}
	if usedVector && len(vectorMatches) > 0 {
		return vectorMatches, nil
	}

	return r.listSimilarMessagesWithJSON(ctx, userID, triggerMessageID, model, queryEmbedding, limit)
}

func (r *Repository) listSimilarMessagesWithVector(ctx context.Context, userID, triggerMessageID, model string, queryEmbedding []float64, limit int) ([]ScoredMessage, bool, error) {
	vector, err := vectorLiteral(queryEmbedding)
	if err != nil {
		return nil, false, apperrors.Internal("failed to encode query embedding", err)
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
			0 AS reply_count,
			1 - (mev.embedding <=> $3::vector) AS similarity
		FROM message_embedding_vectors mev
		JOIN messages m ON m.id = mev.message_id
		JOIN users u ON u.id = m.user_id
		JOIN channel_members cm ON cm.channel_id = m.channel_id AND cm.user_id = $1
		WHERE m.id <> $2
		  AND mev.model = $4
		  AND mev.dimensions = $5
		ORDER BY mev.embedding <=> $3::vector
		LIMIT $6
	`, userID, triggerMessageID, vector, model, len(queryEmbedding), limit)
	if err != nil {
		if isOptionalVectorError(err) {
			return nil, false, nil
		}
		return nil, true, apperrors.Internal("failed to search pgvector message embeddings", err)
	}
	defer rows.Close()

	matches, err := scanScoredMessages(rows)
	if err != nil {
		return nil, true, err
	}
	return matches, true, nil
}

func (r *Repository) listSimilarMessagesWithJSON(ctx context.Context, userID, triggerMessageID, model string, queryEmbedding []float64, limit int) ([]ScoredMessage, error) {
	scanLimit := limit * 80
	if scanLimit < 120 {
		scanLimit = 120
	}
	if scanLimit > 500 {
		scanLimit = 500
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
			0 AS reply_count,
			me.embedding
		FROM message_embeddings me
		JOIN messages m ON m.id = me.message_id
		JOIN users u ON u.id = m.user_id
		JOIN channel_members cm ON cm.channel_id = m.channel_id AND cm.user_id = $1
		WHERE m.id <> $2
		  AND me.model = $3
		  AND me.dimensions = $4
		ORDER BY m.created_at DESC
		LIMIT $5
	`, userID, triggerMessageID, model, len(queryEmbedding), scanLimit)
	if err != nil {
		return nil, apperrors.Internal("failed to search message embeddings", err)
	}
	defer rows.Close()

	matches := []ScoredMessage{}
	for rows.Next() {
		var match ScoredMessage
		var embeddingJSON []byte
		if err := rows.Scan(
			&match.ID,
			&match.ChannelID,
			&match.UserID,
			&match.UserName,
			&match.Body,
			&match.ParentMessageID,
			&match.CreatedAt,
			&match.ReplyCount,
			&embeddingJSON,
		); err != nil {
			return nil, apperrors.Internal("failed to read message embedding", err)
		}

		var stored []float64
		if err := json.Unmarshal(embeddingJSON, &stored); err != nil {
			return nil, apperrors.Internal("failed to decode message embedding", err)
		}
		match.Similarity = cosineSimilarity(queryEmbedding, stored)
		matches = append(matches, match)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed to iterate message embeddings", err)
	}

	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].Similarity == matches[j].Similarity {
			return matches[i].CreatedAt.After(matches[j].CreatedAt)
		}
		return matches[i].Similarity > matches[j].Similarity
	})
	if len(matches) > limit {
		matches = matches[:limit]
	}
	return matches, nil
}

func scanScoredMessages(rows pgx.Rows) ([]ScoredMessage, error) {
	result := []ScoredMessage{}
	for rows.Next() {
		var match ScoredMessage
		if err := rows.Scan(
			&match.ID,
			&match.ChannelID,
			&match.UserID,
			&match.UserName,
			&match.Body,
			&match.ParentMessageID,
			&match.CreatedAt,
			&match.ReplyCount,
			&match.Similarity,
		); err != nil {
			return nil, apperrors.Internal("failed to read scored message", err)
		}
		result = append(result, match)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed to iterate scored messages", err)
	}
	return result, nil
}

func vectorLiteral(values []float64) (string, error) {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return "", errors.New("vector contains non-finite value")
		}
		parts = append(parts, strconv.FormatFloat(value, 'g', -1, 64))
	}
	return "[" + strings.Join(parts, ",") + "]", nil
}

func cosineSimilarity(left, right []float64) float64 {
	if len(left) == 0 || len(left) != len(right) {
		return 0
	}

	dot := 0.0
	leftMagnitude := 0.0
	rightMagnitude := 0.0
	for i := range left {
		dot += left[i] * right[i]
		leftMagnitude += left[i] * left[i]
		rightMagnitude += right[i] * right[i]
	}
	if leftMagnitude == 0 || rightMagnitude == 0 {
		return 0
	}
	return dot / (math.Sqrt(leftMagnitude) * math.Sqrt(rightMagnitude))
}

func isOptionalVectorError(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	return pgErr.Code == "42P01" ||
		pgErr.Code == "42704" ||
		pgErr.Code == "42883" ||
		pgErr.Code == "22000" ||
		pgErr.Code == "22023"
}
