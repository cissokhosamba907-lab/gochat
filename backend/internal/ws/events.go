package ws

import (
	"encoding/json"
	"time"

	"exemple.com/internal/domain"
)

type MessageEvent struct {
	Type      string `json:"type"`
	RoomID    string `json:"room_id"`
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

type SystemEvent struct {
	Type      string `json:"type"`
	RoomID    string `json:"room_id"`
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	CreatedAt string `json:"created_at"`
}

type PresenceUser struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
}

type PresenceEvent struct {
	Type   string         `json:"type"`
	RoomID string         `json:"room_id"`
	Users  []PresenceUser `json:"users"`
}

type ErrorEvent struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func marshalJSON(value any) []byte {
	data, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	return data
}

func messageEvent(message domain.Message) []byte {
	return marshalJSON(MessageEvent{
		Type:      "message",
		RoomID:    message.RoomID,
		UserID:    message.UserID,
		Username:  message.Username,
		Content:   message.Content,
		CreatedAt: message.CreatedAt.UTC().Format(time.RFC3339Nano),
	})
}
