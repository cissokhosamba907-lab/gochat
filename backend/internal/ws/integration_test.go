package ws_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"exemple.com/internal/app"
	"exemple.com/internal/auth"
	"exemple.com/internal/db"
)

type wsEvent struct {
	Type      string `json:"type"`
	RoomID    string `json:"room_id"`
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	Users     []struct {
		UserID   string `json:"user_id"`
		Username string `json:"username"`
	} `json:"users"`
}

func TestIntegrationWebSocketMessaging(t *testing.T) {
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("gochat"),
		postgres.WithUsername("gochat"),
		postgres.WithPassword("gochat"),
		postgres.BasicWaitStrategies(),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := testcontainers.TerminateContainer(pgContainer); err != nil {
			t.Logf("terminate postgres container: %v", err)
		}
	})

	databaseURL, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	require.NoError(t, db.Migrate(ctx, databaseURL, logger))

	pool, err := pgxpool.New(ctx, databaseURL)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	pingCtx, cancelPing := context.WithTimeout(ctx, 10*time.Second)
	require.NoError(t, pool.Ping(pingCtx))
	cancelPing()

	tokens, err := auth.NewTokenManager("integration-test-secret", time.Hour)
	require.NoError(t, err)

	application, err := app.New(pool, tokens, logger, "*")
	require.NoError(t, err)
	t.Cleanup(application.Hub.Close)

	server := httptest.NewServer(application.Router)
	t.Cleanup(server.Close)

	for _, path := range []string{"/", "/test"} {
		pageResponse, err := http.Get(server.URL + path)
		require.NoError(t, err)
		pageBody, readErr := io.ReadAll(pageResponse.Body)
		pageResponse.Body.Close()
		require.NoError(t, readErr)
		require.Equal(t, http.StatusOK, pageResponse.StatusCode)
		require.Contains(t, string(pageBody), "<title>GoChat API tester</title>")
	}

	for _, payload := range []map[string]string{
		{"username": "alice", "email": "alice@example.com", "password": "password123"},
		{"username": "bob", "email": "bob@example.com", "password": "password123"},
	} {
		status, body := postJSON(t, server.URL+"/api/v1/auth/register", payload, "")
		require.Equal(t, http.StatusCreated, status, string(body))
	}

	queries := db.New(pool)
	promoted, err := queries.SetUserAdminByLogin(ctx, db.SetUserAdminByLoginParams{
		Login:   "alice@example.com",
		IsAdmin: true,
	})
	require.NoError(t, err)
	require.Equal(t, "alice", promoted.Username)
	require.True(t, promoted.IsAdmin)

	aliceToken, aliceID, aliceIsAdmin := login(t, server.URL, "alice@example.com", "password123")
	bobToken, _, bobIsAdmin := login(t, server.URL, "bob@example.com", "password123")
	require.True(t, aliceIsAdmin)
	require.False(t, bobIsAdmin)

	revoked, err := queries.SetUserAdminByLogin(ctx, db.SetUserAdminByLoginParams{
		Login:   "alice",
		IsAdmin: false,
	})
	require.NoError(t, err)
	require.False(t, revoked.IsAdmin)

	status, body := postJSON(t, server.URL+"/api/v1/rooms", map[string]string{"name": "general"}, aliceToken)
	require.Equal(t, http.StatusCreated, status, string(body))
	var createdRoom struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(body, &createdRoom))
	require.NotEmpty(t, createdRoom.ID)

	readCtx, cancelRead := context.WithTimeout(ctx, 10*time.Second)
	defer cancelRead()

	aliceConn := dialWS(t, readCtx, server.URL, createdRoom.ID, aliceToken)
	t.Cleanup(func() { _ = aliceConn.CloseNow() })
	bobConn := dialWS(t, readCtx, server.URL, createdRoom.ID, bobToken)
	t.Cleanup(func() { _ = bobConn.CloseNow() })

	waitForPresence(t, readCtx, aliceConn, 2)
	waitForPresence(t, readCtx, bobConn, 2)

	writeCtx, cancelWrite := context.WithTimeout(ctx, 5*time.Second)
	err = aliceConn.Write(writeCtx, websocket.MessageText, []byte(`{"content":"hello realtime"}`))
	cancelWrite()
	require.NoError(t, err)

	aliceMessage := readUntil(t, readCtx, aliceConn, func(event wsEvent) bool {
		return event.Type == "message"
	})
	assert.Equal(t, "hello realtime", aliceMessage.Content)
	assert.Equal(t, "alice", aliceMessage.Username)
	assert.Equal(t, aliceID, aliceMessage.UserID)
	assert.Equal(t, createdRoom.ID, aliceMessage.RoomID)
	assert.NotEmpty(t, aliceMessage.CreatedAt)

	bobMessage := readUntil(t, readCtx, bobConn, func(event wsEvent) bool {
		return event.Type == "message"
	})
	assert.Equal(t, aliceMessage, bobMessage)

	historyReq, err := http.NewRequest(http.MethodGet, server.URL+"/api/v1/rooms/"+createdRoom.ID+"/messages?limit=10", nil)
	require.NoError(t, err)
	historyReq.Header.Set("Authorization", "Bearer "+bobToken)
	historyResp, err := http.DefaultClient.Do(historyReq)
	require.NoError(t, err)
	defer historyResp.Body.Close()
	require.Equal(t, http.StatusOK, historyResp.StatusCode)

	var history struct {
		Messages []struct {
			RoomID    string `json:"room_id"`
			UserID    string `json:"user_id"`
			Username  string `json:"username"`
			Content   string `json:"content"`
			CreatedAt string `json:"created_at"`
		} `json:"messages"`
		NextBefore *string `json:"next_before"`
	}
	require.NoError(t, json.NewDecoder(historyResp.Body).Decode(&history))
	require.Len(t, history.Messages, 1)
	assert.Equal(t, "hello realtime", history.Messages[0].Content)
	assert.Equal(t, "alice", history.Messages[0].Username)
	assert.Equal(t, aliceID, history.Messages[0].UserID)
	assert.Equal(t, createdRoom.ID, history.Messages[0].RoomID)
}

func postJSON(t *testing.T, url string, payload any, token string) (int, []byte) {
	t.Helper()
	body, err := json.Marshal(payload)
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, responseBody
}

func login(t *testing.T, baseURL, email, password string) (string, string, bool) {
	t.Helper()
	status, body := postJSON(t, baseURL+"/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": password,
	}, "")
	require.Equal(t, http.StatusOK, status, string(body))
	var result struct {
		Token string `json:"token"`
		User  struct {
			ID      string `json:"id"`
			IsAdmin bool   `json:"is_admin"`
		} `json:"user"`
	}
	require.NoError(t, json.Unmarshal(body, &result))
	require.NotEmpty(t, result.Token)
	require.NotEmpty(t, result.User.ID)
	return result.Token, result.User.ID, result.User.IsAdmin
}

func dialWS(t *testing.T, ctx context.Context, serverURL, roomID, token string) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(serverURL, "http") + "/ws?room_id=" + roomID + "&token=" + token
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	require.NoError(t, err)
	return conn
}

func readUntil(t *testing.T, ctx context.Context, conn *websocket.Conn, match func(wsEvent) bool) wsEvent {
	t.Helper()
	for {
		_, data, err := conn.Read(ctx)
		require.NoError(t, err)
		var event wsEvent
		require.NoError(t, json.Unmarshal(data, &event))
		if match(event) {
			return event
		}
	}
}

func waitForPresence(t *testing.T, ctx context.Context, conn *websocket.Conn, wantUsers int) wsEvent {
	t.Helper()
	return readUntil(t, ctx, conn, func(event wsEvent) bool {
		return event.Type == "presence" && len(event.Users) == wantUsers
	})
}
