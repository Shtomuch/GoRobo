package services

import (
	"sync"

	"github.com/gofiber/contrib/websocket"
	"go.uber.org/zap"
)

type Hub struct {
	mu       sync.RWMutex
	rooms    map[string]map[*websocket.Conn]string
	logger   *zap.Logger
}

func NewHub(logger *zap.Logger) *Hub {
	return &Hub{
		rooms:  make(map[string]map[*websocket.Conn]string),
		logger: logger,
	}
}

func (h *Hub) Subscribe(channel string, conn *websocket.Conn, username string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.rooms[channel] == nil {
		h.rooms[channel] = make(map[*websocket.Conn]string)
	}
	h.rooms[channel][conn] = username
	h.logger.Info("ws subscribe", zap.String("channel", channel), zap.String("user", username))
}

func (h *Hub) Unsubscribe(channel string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if room, ok := h.rooms[channel]; ok {
		username := room[conn]
		delete(room, conn)
		h.logger.Info("ws unsubscribe", zap.String("channel", channel), zap.String("user", username))
		if len(room) == 0 {
			delete(h.rooms, channel)
		}
	}
}

func (h *Hub) Broadcast(channel string, msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	room, ok := h.rooms[channel]
	if !ok {
		return
	}

	for conn := range room {
		if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			h.logger.Error("ws write error", zap.Error(err))
		}
	}
}
