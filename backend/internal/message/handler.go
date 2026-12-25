package message

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"exemple.com/internal/domain"
	"exemple.com/internal/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type HistoryResponse struct {
	Messages   []domain.Message `json:"messages"`
	NextBefore *string          `json:"next_before"`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "id")

	limit := DefaultLimit
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > MaxLimit {
			httpx.WriteError(w, http.StatusBadRequest, "limit must be an integer between 1 and 100")
			return
		}
		limit = parsed
	}

	var before *time.Time
	if raw := r.URL.Query().Get("before"); raw != "" {
		parsed, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "before must be an RFC3339 timestamp")
			return
		}
		before = &parsed
	}

	messages, err := h.service.List(r.Context(), roomID, before, limit)
	if err != nil {
		httpx.WriteServiceError(w, err)
		return
	}

	var nextBefore *string
	if len(messages) == limit && len(messages) > 0 {
		cursor := messages[len(messages)-1].CreatedAt.UTC().Format(time.RFC3339Nano)
		nextBefore = &cursor
	}
	httpx.WriteJSON(w, http.StatusOK, HistoryResponse{
		Messages:   messages,
		NextBefore: nextBefore,
	})
}
