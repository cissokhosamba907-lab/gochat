package ws

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testEvent struct {
	Type     string         `json:"type"`
	RoomID   string         `json:"room_id"`
	UserID   string         `json:"user_id"`
	Username string         `json:"username"`
	Content  string         `json:"content"`
	Users    []PresenceUser `json:"users"`
}

func newMockClient(room *RoomHub, userID, username string) *Client {
	ctx, cancel := context.WithCancel(room.ctx)
	return &Client{
		send:     make(chan []byte, 32),
		roomID:   room.roomID,
		userID:   userID,
		username: username,
		room:     room,
		ctx:      ctx,
		cancel:   cancel,
	}
}

func readEvent(t *testing.T, ch <-chan []byte) testEvent {
	t.Helper()
	select {
	case data, ok := <-ch:
		require.True(t, ok, "client send channel closed unexpectedly")
		var event testEvent
		require.NoError(t, json.Unmarshal(data, &event))
		return event
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for websocket event")
		return testEvent{}
	}
}

func TestHubBroadcastPresenceAndUnregister(t *testing.T) {
	hub := NewHub()
	defer hub.Close()

	room, ok := hub.getOrCreateRoom("room-1")
	require.True(t, ok)

	alice := newMockClient(room, "user-1", "alice")
	room.register <- alice

	event := readEvent(t, alice.send)
	assert.Equal(t, "user_joined", event.Type)
	assert.Equal(t, "user-1", event.UserID)
	event = readEvent(t, alice.send)
	assert.Equal(t, "presence", event.Type)
	require.Len(t, event.Users, 1)
	assert.Equal(t, "alice", event.Users[0].Username)

	bob := newMockClient(room, "user-2", "bob")
	room.register <- bob
	for _, ch := range []chan []byte{alice.send, bob.send} {
		event = readEvent(t, ch)
		assert.Equal(t, "user_joined", event.Type)
		assert.Equal(t, "user-2", event.UserID)
		event = readEvent(t, ch)
		assert.Equal(t, "presence", event.Type)
		require.Len(t, event.Users, 2)
		assert.Equal(t, "alice", event.Users[0].Username)
		assert.Equal(t, "bob", event.Users[1].Username)
	}

	room.broadcast <- []byte(`{"type":"message","room_id":"room-1","content":"hello"}`)
	for _, ch := range []chan []byte{alice.send, bob.send} {
		event = readEvent(t, ch)
		assert.Equal(t, "message", event.Type)
		assert.Equal(t, "hello", event.Content)
	}

	room.unregister <- alice
	_, open := <-alice.send
	assert.False(t, open, "unregistered client's send channel must be closed")

	event = readEvent(t, bob.send)
	assert.Equal(t, "user_left", event.Type)
	assert.Equal(t, "user-1", event.UserID)
	event = readEvent(t, bob.send)
	assert.Equal(t, "presence", event.Type)
	require.Len(t, event.Users, 1)
	assert.Equal(t, "bob", event.Users[0].Username)
}

func TestHubPresenceDeduplicatesSameUser(t *testing.T) {
	hub := NewHub()
	defer hub.Close()

	room, ok := hub.getOrCreateRoom("room-1")
	require.True(t, ok)

	first := newMockClient(room, "user-1", "alice")
	room.register <- first
	readEvent(t, first.send)
	readEvent(t, first.send)

	second := newMockClient(room, "user-1", "alice")
	room.register <- second
	readEvent(t, first.send)
	event := readEvent(t, first.send)
	assert.Equal(t, "presence", event.Type)
	require.Len(t, event.Users, 1)

	readEvent(t, second.send)
	readEvent(t, second.send)
}

func TestHubCloseUnblocksWaitingClients(t *testing.T) {
	hub := NewHub()
	room, ok := hub.getOrCreateRoom("room-1")
	require.True(t, ok)

	alice := newMockClient(room, "user-1", "alice")
	room.register <- alice
	readEvent(t, alice.send)
	readEvent(t, alice.send)

	closed := make(chan struct{})
	go func() {
		hub.Close()
		close(closed)
	}()

	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("hub.Close did not return promptly")
	}

	_, open := <-alice.send
	assert.False(t, open)
}
