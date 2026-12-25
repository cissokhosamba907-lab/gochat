package domain

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestErrorHelpersPreserveCategory(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		target error
		msg    string
	}{
		{"not found", NotFound("room not found"), ErrNotFound, "room not found"},
		{"conflict", Conflict("name already exists"), ErrConflict, "name already exists"},
		{"invalid input", InvalidInput("bad name"), ErrInvalidInput, "bad name"},
		{"unauthorized", Unauthorized("invalid credentials"), ErrUnauthorized, "invalid credentials"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.err, tc.target)
			assert.Equal(t, tc.msg, tc.err.Error())
			assert.False(t, errors.Is(tc.err, errors.New("unrelated")))
		})
	}
}

func TestUserJSONOmitsPasswordHash(t *testing.T) {
	user := User{
		ID:           "user-1",
		Username:     "alice",
		Email:        "alice@example.com",
		PasswordHash: "super-secret-hash",
		IsAdmin:      true,
		CreatedAt:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}

	data, err := json.Marshal(user)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"username":"alice"`)
	assert.Contains(t, string(data), `"is_admin":true`)
	assert.NotContains(t, string(data), "super-secret-hash")
	assert.NotContains(t, string(data), "password")
}

func TestMessageJSONShape(t *testing.T) {
	message := Message{
		ID:        "msg-1",
		RoomID:    "room-1",
		UserID:    "user-1",
		Username:  "alice",
		Content:   "hello",
		CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}

	data, err := json.Marshal(message)
	require.NoError(t, err)
	var payload map[string]any
	require.NoError(t, json.Unmarshal(data, &payload))
	assert.Equal(t, "hello", payload["content"])
	assert.Equal(t, "room-1", payload["room_id"])
	assert.Equal(t, "user-1", payload["user_id"])
	assert.Equal(t, "alice", payload["username"])
	assert.NotEmpty(t, payload["created_at"])
}
