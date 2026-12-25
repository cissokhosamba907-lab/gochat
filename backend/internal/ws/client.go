package ws

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"exemple.com/internal/domain"
)

const (
	writeWait      = 10 * time.Second
	pingInterval   = 30 * time.Second
	maxMessageSize = 16 * 1024
	sendBufferSize = 64
)

type MessageService interface {
	Create(ctx context.Context, roomID, userID, content string) (domain.Message, error)
}

type Client struct {
	conn     *websocket.Conn
	send     chan []byte
	roomID   string
	userID   string
	username string
	room     *RoomHub
	ctx      context.Context
	cancel   context.CancelFunc
	messages MessageService
	logger   *slog.Logger

	closeOnce sync.Once
	wg        sync.WaitGroup
}

func newClient(parent context.Context, room *RoomHub, conn *websocket.Conn, userID, username string, messages MessageService, logger *slog.Logger) *Client {
	ctx, cancel := context.WithCancel(parent)
	if logger == nil {
		logger = slog.Default()
	}
	return &Client{
		conn:     conn,
		send:     make(chan []byte, sendBufferSize),
		roomID:   room.roomID,
		userID:   userID,
		username: username,
		room:     room,
		ctx:      ctx,
		cancel:   cancel,
		messages: messages,
		logger:   logger,
	}
}

func (c *Client) Start() {
	c.wg.Add(2)
	go c.readPump()
	go c.writePump()
}

func (c *Client) Wait() {
	c.wg.Wait()
}

// close is idempotent: both pumps can fail and call it, but only one
// unregister message may be sent to the room goroutine.
func (c *Client) close() {
	c.closeOnce.Do(func() {
		c.cancel()
		select {
		case c.room.unregister <- c:
		case <-c.room.ctx.Done():
		}
	})
}

func (c *Client) readPump() {
	defer c.wg.Done()
	defer c.close()

	c.conn.SetReadLimit(maxMessageSize)
	for {
		messageType, data, err := c.conn.Read(c.ctx)
		if err != nil {
			c.logger.Debug("websocket read ended", "room_id", c.roomID, "user_id", c.userID, "error", err)
			return
		}
		if messageType != websocket.MessageText {
			c.sendError("only text messages are supported")
			continue
		}
		content, err := parseContent(data)
		if err != nil {
			c.sendError(err.Error())
			continue
		}
		message, err := c.messages.Create(c.ctx, c.roomID, c.userID, content)
		if err != nil {
			c.logger.Error("persist websocket message", "room_id", c.roomID, "user_id", c.userID, "error", err)
			if errors.Is(err, domain.ErrInvalidInput) {
				c.sendError(err.Error())
			} else {
				c.sendError("failed to save message")
			}
			continue
		}
		payload := messageEvent(message)
		if payload == nil {
			continue
		}
		// Backpressure: readPump waits for the room goroutine's buffer rather
		// than writing directly to clients, preserving per-room ordering.
		select {
		case c.room.broadcast <- payload:
		case <-c.ctx.Done():
			return
		}
	}
}

func (c *Client) writePump() {
	defer c.wg.Done()
	defer c.close()

	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()

	for {
		select {
		case payload, ok := <-c.send:
			if !ok {
				_ = c.conn.CloseNow()
				return
			}
			writeCtx, cancel := context.WithTimeout(c.ctx, writeWait)
			err := c.conn.Write(writeCtx, websocket.MessageText, payload)
			cancel()
			if err != nil {
				c.logger.Debug("websocket write ended", "room_id", c.roomID, "user_id", c.userID, "error", err)
				return
			}
		case <-ticker.C:
			// coder/websocket requires a concurrent reader for Ping to receive
			// the pong; readPump is that reader.
			pingCtx, cancel := context.WithTimeout(c.ctx, writeWait)
			err := c.conn.Ping(pingCtx)
			cancel()
			if err != nil {
				c.logger.Debug("websocket ping ended", "room_id", c.roomID, "user_id", c.userID, "error", err)
				return
			}
		case <-c.ctx.Done():
			_ = c.conn.CloseNow()
			return
		}
	}
}

func (c *Client) sendError(message string) {
	payload := marshalJSON(ErrorEvent{Type: "error", Message: message})
	if payload == nil {
		return
	}
	select {
	case c.room.unicast <- outbound{client: c, data: payload}:
	case <-c.ctx.Done():
	}
}

func parseContent(data []byte) (string, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return "", domain.InvalidInput("message content must not be empty")
	}
	if trimmed[0] == '{' {
		var payload struct {
			Content string `json:"content"`
		}
		if err := json.Unmarshal(trimmed, &payload); err == nil {
			if strings.TrimSpace(payload.Content) == "" {
				return "", domain.InvalidInput("message content must not be empty")
			}
			return payload.Content, nil
		}
	}
	return string(trimmed), nil
}
