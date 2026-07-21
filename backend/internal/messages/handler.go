package messages

import (
	"net/http"
	"strconv"
	"time"

	"whiz/backend/internal/apperrors"
	"whiz/backend/internal/auth"
	"whiz/backend/internal/httpx"
)

type Handler struct {
	service *Service
}

type sendMessageRequest struct {
	Body            string  `json:"body"`
	ParentMessageID *string `json:"parent_message_id"`
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, apperrors.Unauthorized("missing authenticated user"))
		return
	}

	limit := parseLimit(r, 50)
	var before *time.Time
	if raw := r.URL.Query().Get("before"); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			httpx.WriteError(w, apperrors.BadRequest("before must be an RFC3339 timestamp"))
			return
		}
		before = &parsed
	}

	messages, err := h.service.ListChannelMessages(r.Context(), r.PathValue("channelID"), claims.Subject, limit, before)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"messages": messages})
}

func (h *Handler) Send(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, apperrors.Unauthorized("missing authenticated user"))
		return
	}

	var req sendMessageRequest
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}

	message, err := h.service.Send(r.Context(), SendInput{
		ChannelID:       r.PathValue("channelID"),
		UserID:          claims.Subject,
		UserName:        claims.Name,
		Body:            req.Body,
		ParentMessageID: req.ParentMessageID,
	})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, message)
}

func (h *Handler) ListReplies(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, apperrors.Unauthorized("missing authenticated user"))
		return
	}

	replies, err := h.service.ListThreadReplies(
		r.Context(),
		r.PathValue("channelID"),
		claims.Subject,
		r.PathValue("messageID"),
		parseLimit(r, 50),
	)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"messages": replies})
}

func (h *Handler) ListSuggestions(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, apperrors.Unauthorized("missing authenticated user"))
		return
	}

	suggestions, err := h.service.ListSuggestions(
		r.Context(),
		r.PathValue("channelID"),
		claims.Subject,
		r.PathValue("messageID"),
	)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"suggestions": suggestions})
}

func (h *Handler) RequestSuggestion(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, apperrors.Unauthorized("missing authenticated user"))
		return
	}

	err := h.service.RequestSuggestion(
		r.Context(),
		r.PathValue("channelID"),
		claims.Subject,
		r.PathValue("messageID"),
	)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusAccepted, map[string]string{"status": "queued"})
}

func (h *Handler) RequestSummary(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, apperrors.Unauthorized("missing authenticated user"))
		return
	}

	if err := h.service.RequestSummary(r.Context(), r.PathValue("channelID"), claims.Subject); err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusAccepted, map[string]string{"status": "queued"})
}

func (h *Handler) LatestSummary(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, apperrors.Unauthorized("missing authenticated user"))
		return
	}

	summary, err := h.service.LatestSummary(r.Context(), r.PathValue("channelID"), claims.Subject)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, summary)
}

func parseLimit(r *http.Request, fallback int) int {
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit <= 0 {
		return fallback
	}
	if limit > 100 {
		return 100
	}
	return limit
}
