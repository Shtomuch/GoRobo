package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAndParseToken(t *testing.T) {
	secret := "testsecret"
	username := "testuser"

	token, err := GenerateToken(username, secret)
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	claims, err := ParseToken(token, secret)
	require.NoError(t, err)
	assert.Equal(t, username, claims.Username)
}

func TestParseTokenInvalidSecret(t *testing.T) {
	token, err := GenerateToken("user", "secret1")
	require.NoError(t, err)

	_, err = ParseToken(token, "secret2")
	assert.Error(t, err)
}

func TestParseTokenInvalidFormat(t *testing.T) {
	_, err := ParseToken("not.a.token", "secret")
	assert.Error(t, err)
}
