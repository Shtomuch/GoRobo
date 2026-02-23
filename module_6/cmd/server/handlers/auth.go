package handlers

import (
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
	"module_6/cmd/server/utils"
	"module_6/internal/services"
)

type AuthHandler struct {
	auth   *services.AuthService
	secret string
	logger *zap.Logger
}

func NewAuthHandler(auth *services.AuthService, secret string, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{auth: auth, secret: secret, logger: logger}
}

type AuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// SignUp godoc
// @Summary Register a new user
// @Tags auth
// @Accept json
// @Produce json
// @Param body body AuthRequest true "credentials"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /auth/sign-up [post]
func (h *AuthHandler) SignUp(c *fiber.Ctx) error {
	var req AuthRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}

	if req.Username == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "username and password required"})
	}

	user, err := h.auth.Register(c.Context(), req.Username, req.Password)
	if err != nil {
		if err == services.ErrUserExists {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "user already exists"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
	}

	token, err := utils.GenerateToken(user.Username, h.secret)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"token":    token,
		"username": user.Username,
	})
}

// SignIn godoc
// @Summary Login
// @Tags auth
// @Accept json
// @Produce json
// @Param body body AuthRequest true "credentials"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /auth/sign-in [post]
func (h *AuthHandler) SignIn(c *fiber.Ctx) error {
	var req AuthRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}

	if req.Username == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "username and password required"})
	}

	user, err := h.auth.Login(c.Context(), req.Username, req.Password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid credentials"})
	}

	token, err := utils.GenerateToken(user.Username, h.secret)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
	}

	return c.JSON(fiber.Map{
		"token":    token,
		"username": user.Username,
	})
}
