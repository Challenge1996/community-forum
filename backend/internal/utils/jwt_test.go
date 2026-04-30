package utils

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGenerateToken(t *testing.T) {
	secret := "test-secret-key"
	expire := int64(3600)
	
	token, err := GenerateToken(1, "testuser", "user", secret, expire)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestParseToken(t *testing.T) {
	secret := "test-secret-key"
	expire := int64(3600)
	userID := int64(1)
	username := "testuser"
	role := "user"
	
	token, err := GenerateToken(userID, username, role, secret, expire)
	assert.NoError(t, err)
	
	claims, err := ParseToken(token, secret)
	assert.NoError(t, err)
	assert.NotNil(t, claims)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, username, claims.Username)
	assert.Equal(t, role, claims.Role)
}

func TestParseTokenWithWrongSecret(t *testing.T) {
	secret := "test-secret-key"
	wrongSecret := "wrong-secret-key"
	expire := int64(3600)
	
	token, err := GenerateToken(1, "testuser", "user", secret, expire)
	assert.NoError(t, err)
	
	claims, err := ParseToken(token, wrongSecret)
	assert.Error(t, err)
	assert.Nil(t, claims)
}

func TestParseTokenExpired(t *testing.T) {
	secret := "test-secret-key"
	expire := int64(-100)
	
	token, err := GenerateToken(1, "testuser", "user", secret, expire)
	assert.NoError(t, err)
	
	claims, err := ParseToken(token, secret)
	assert.Error(t, err)
	assert.Nil(t, claims)
}

func TestTokenExpiration(t *testing.T) {
	secret := "test-secret-key"
	expire := int64(3600)
	
	token, err := GenerateToken(1, "testuser", "user", secret, expire)
	assert.NoError(t, err)
	
	claims, err := ParseToken(token, secret)
	assert.NoError(t, err)
	
	now := time.Now().Unix()
	assert.True(t, claims.ExpiresAt.Unix() > now)
	assert.True(t, claims.ExpiresAt.Unix() <= now+3600+10)
}

func TestInvalidToken(t *testing.T) {
	secret := "test-secret-key"
	
	claims, err := ParseToken("invalid-token-string", secret)
	assert.Error(t, err)
	assert.Nil(t, claims)
}
