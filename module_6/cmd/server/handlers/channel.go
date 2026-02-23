package handlers

import (
	"encoding/json"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
	"module_6/internal/services"
)

type ChannelHandler struct {
	channels *services.ChannelService
	hub      *services.Hub
	logger   *zap.Logger
}

func NewChannelHandler(channels *services.ChannelService, hub *services.Hub, logger *zap.Logger) *ChannelHandler {
	return &ChannelHandler{channels: channels, hub: hub, logger: logger}
}

// CreateChannel godoc
// @Summary Create a channel
// @Tags channels
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body object{name=string} true "channel name"
// @Success 201 {object} services.Channel
// @Failure 400 {object} map[string]string
// @Router /channel/create [post]
func (h *ChannelHandler) CreateChannel(c *fiber.Ctx) error {
	var req struct {
		Name string `json:"name"`
	}
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "name required"})
	}

	username := c.Locals("username").(string)
	ch, err := h.channels.CreateChannel(c.Context(), req.Name, username)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
	}

	return c.Status(fiber.StatusCreated).JSON(ch)
}

// ListChannels godoc
// @Summary List all channels
// @Tags channels
// @Produce json
// @Security BearerAuth
// @Success 200 {array} services.Channel
// @Router /channel/list [get]
func (h *ChannelHandler) ListChannels(c *fiber.Ctx) error {
	channels, err := h.channels.ListChannels(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
	}
	if channels == nil {
		channels = []services.Channel{}
	}
	return c.JSON(channels)
}

type SendMessageRequest struct {
	Channel string `json:"channel"`
	Text    string `json:"text"`
}

// SendMessage godoc
// @Summary Send a message to channel
// @Tags channels
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body SendMessageRequest true "message"
// @Success 201 {object} services.Message
// @Failure 400 {object} map[string]string
// @Router /channel/send [post]
func (h *ChannelHandler) SendMessage(c *fiber.Ctx) error {
	var req SendMessageRequest
	if err := c.BodyParser(&req); err != nil || req.Channel == "" || req.Text == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "channel and text required"})
	}

	username := c.Locals("username").(string)
	msg, err := h.channels.SendMessage(c.Context(), req.Channel, username, req.Text)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
	}

	payload, _ := json.Marshal(msg)
	h.hub.Broadcast(req.Channel, payload)

	return c.Status(fiber.StatusCreated).JSON(msg)
}

// GetHistory godoc
// @Summary Get channel message history
// @Tags channels
// @Produce json
// @Security BearerAuth
// @Param channel query string true "channel name"
// @Param limit query int false "limit" default(50)
// @Success 200 {array} services.Message
// @Failure 400 {object} map[string]string
// @Router /channel/history [get]
func (h *ChannelHandler) GetHistory(c *fiber.Ctx) error {
	channel := c.Query("channel")
	if channel == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "channel required"})
	}

	limit := c.QueryInt("limit", 50)
	messages, err := h.channels.GetHistory(c.Context(), channel, int64(limit))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
	}
	if messages == nil {
		messages = []services.Message{}
	}
	return c.JSON(messages)
}

// Listen godoc
// @Summary WebSocket: listen to channel messages
// @Tags channels
// @Param channel query string true "channel name"
// @Param token query string true "JWT token"
// @Router /channel/listen [get]
func (h *ChannelHandler) Listen() fiber.Handler {
	return websocket.New(func(c *websocket.Conn) {
		channel := c.Query("channel")
		username := c.Locals("username").(string)

		h.hub.Subscribe(channel, c, username)
		defer h.hub.Unsubscribe(channel, c)

		for {
			_, _, err := c.ReadMessage()
			if err != nil {
				break
			}
		}
	})
}
