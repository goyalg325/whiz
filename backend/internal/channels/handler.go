package channels

import (
	"net/http"

	"whiz/backend/internal/apperrors"
	"whiz/backend/internal/auth"
	"whiz/backend/internal/httpx"
)

type Handler struct {
	service *Service
}

type createChannelRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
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

	channels, err := h.service.ListPublic(r.Context(), claims.Subject)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"channels": channels})
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, apperrors.Unauthorized("missing authenticated user"))
		return
	}

	var req createChannelRequest
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}

	channel, err := h.service.Create(r.Context(), CreateInput{
		Name:        req.Name,
		Description: req.Description,
		CreatedBy:   claims.Subject,
	})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, channel)
}

func (h *Handler) Join(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, apperrors.Unauthorized("missing authenticated user"))
		return
	}

	channel, err := h.service.Join(r.Context(), r.PathValue("channelID"), claims.Subject)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, channel)
}
