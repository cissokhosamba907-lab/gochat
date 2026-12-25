package ws

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/coder/websocket"

	"exemple.com/internal/auth"
	"exemple.com/internal/domain"
	"exemple.com/internal/httpx"
)

type RoomGetter interface {
	GetByID(ctx context.Context, id string) (domain.Room, error)
}

type Handler struct {
	hub      *Hub
	tokens   *auth.TokenManager
	rooms    RoomGetter
	messages MessageService
	logger   *slog.Logger
}

func NewHandler(hub *Hub, tokens *auth.TokenManager, rooms RoomGetter, messages MessageService, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{
		hub:      hub,
		tokens:   tokens,
		rooms:    rooms,
		messages: messages,
		logger:   logger,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !h.hub.TrackConnection() {
		httpx.WriteError(w, http.StatusServiceUnavailable, "server is shutting down")
		return
	}
	defer h.hub.UntrackConnection()

	token := auth.BearerToken(r.Header.Get("Authorization"))
	if token == "" {
		token = strings.TrimSpace(r.URL.Query().Get("token"))
	}
	if token == "" {
		httpx.WriteError(w, http.StatusUnauthorized, "missing token")
		return
	}
	claims, err := h.tokens.Parse(token)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "invalid or expired token")
		return
	}

	roomID := strings.TrimSpace(r.URL.Query().Get("room_id"))
	if roomID == "" {
		httpx.WriteError(w, http.StatusBadRequest, "room_id query parameter is required")
		return
	}
	if _, err := h.rooms.GetByID(r.Context(), roomID); err != nil {
		httpx.WriteServiceError(w, err)
		return
	}

	// Auth uses an explicit token (query string or Bearer header), not
	// cookies, so cross-origin browser clients are allowed for the demo.
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		h.logger.Error("websocket accept", "error", err)
		return
	}
	conn.SetReadLimit(maxMessageSize)

	roomHub, ok := h.hub.getOrCreateRoom(roomID)
	if !ok {
		_ = conn.CloseNow()
		return
	}
	client := newClient(roomHub.ctx, roomHub, conn, claims.Subject, claims.Username, h.messages, h.logger)
	select {
	case roomHub.register <- client:
	case <-roomHub.ctx.Done():
		client.cancel()
		_ = conn.CloseNow()
		return
	}
	client.Start()
	client.Wait()
}
