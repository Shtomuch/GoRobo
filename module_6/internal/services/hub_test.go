package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestNewHub(t *testing.T) {
	logger := zap.NewNop()
	hub := NewHub(logger)
	assert.NotNil(t, hub)
	assert.NotNil(t, hub.rooms)
}

func TestHub_BroadcastNoRoom(t *testing.T) {
	logger := zap.NewNop()
	hub := NewHub(logger)
	hub.Broadcast("nonexistent", []byte("hello"))
}

func TestHub_UnsubscribeNonexistentRoom(t *testing.T) {
	logger := zap.NewNop()
	hub := NewHub(logger)
	hub.Unsubscribe("nonexistent", nil)
}
