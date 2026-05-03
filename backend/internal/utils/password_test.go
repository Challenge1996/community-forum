package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHashPassword(t *testing.T) {
	password := "testpassword123"
	
	hash, err := HashPassword(password)
	assert.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, password, hash)
}

func TestCheckPassword(t *testing.T) {
	password := "testpassword123"
	
	hash, err := HashPassword(password)
	assert.NoError(t, err)
	
	assert.True(t, CheckPassword(password, hash))
	assert.False(t, CheckPassword("wrongpassword", hash))
}

func TestHashPasswordConsistency(t *testing.T) {
	password := "consistentpassword"
	
	hash1, err1 := HashPassword(password)
	hash2, err2 := HashPassword(password)
	
	assert.NoError(t, err1)
	assert.NoError(t, err2)
	assert.NotEqual(t, hash1, hash2)
	
	assert.True(t, CheckPassword(password, hash1))
	assert.True(t, CheckPassword(password, hash2))
}

func TestPasswordComplexity(t *testing.T) {
	testPasswords := []string{
		"short",
		"longerpasswordwithmorecharacters",
		"!@#$%^&*()",
		"1234567890",
		"混合中文Test123!",
	}
	
	for _, pwd := range testPasswords {
		hash, err := HashPassword(pwd)
		assert.NoError(t, err)
		assert.True(t, CheckPassword(pwd, hash))
	}
}
