package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokenManagerGenerateAndParse(t *testing.T) {
	manager, err := NewTokenManager("test-secret-that-is-long-enough", time.Hour)
	require.NoError(t, err)

	token, err := manager.Generate("user-123", "alice")
	require.NoError(t, err)
	require.NotEmpty(t, token)

	claims, err := manager.Parse(token)
	require.NoError(t, err)
	assert.Equal(t, "user-123", claims.Subject)
	assert.Equal(t, "alice", claims.Username)
	assert.Equal(t, Issuer, claims.Issuer)
	require.NotNil(t, claims.ExpiresAt)
	assert.WithinDuration(t, time.Now().Add(time.Hour), claims.ExpiresAt.Time, 5*time.Second)
}

func TestTokenManagerParseRejectsInvalidTokens(t *testing.T) {
	manager, err := NewTokenManager("test-secret-that-is-long-enough", time.Hour)
	require.NoError(t, err)

	otherManager, err := NewTokenManager("another-secret-that-is-long-enough", time.Hour)
	require.NoError(t, err)
	foreignToken, err := otherManager.Generate("user-123", "alice")
	require.NoError(t, err)

	expiredToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		Username: "alice",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-123",
			Issuer:    Issuer,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	}).SignedString([]byte("test-secret-that-is-long-enough"))
	require.NoError(t, err)

	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, Claims{
		Username: "alice",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-123",
			Issuer:    Issuer,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	for name, token := range map[string]string{
		"empty":         "",
		"malformed":     "not-a-jwt",
		"wrong secret":  foreignToken,
		"expired":       expiredToken,
		"unsigned none": unsigned,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := manager.Parse(token)
			require.Error(t, err)
		})
	}
}

func TestPasswordHashing(t *testing.T) {
	hash, err := HashPassword("correct-horse-battery")
	require.NoError(t, err)
	assert.NotEqual(t, "correct-horse-battery", hash)
	require.NoError(t, ComparePassword(hash, "correct-horse-battery"))
	require.Error(t, ComparePassword(hash, "wrong-password"))
}

func TestPasswordTooLong(t *testing.T) {
	_, err := HashPassword(string(make([]byte, MaxPasswordLength+1)))
	require.Error(t, err)
}

func TestUserIDContext(t *testing.T) {
	ctx := WithUserID(t.Context(), "user-123")
	userID, ok := UserIDFromContext(ctx)
	require.True(t, ok)
	assert.Equal(t, "user-123", userID)

	_, ok = UserIDFromContext(t.Context())
	assert.False(t, ok)
}
