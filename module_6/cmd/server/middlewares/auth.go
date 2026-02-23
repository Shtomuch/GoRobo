package middlewares

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
	"module_6/cmd/server/utils"
)

func AuthRequired(secret string, logger *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		auth := c.Get("Authorization")
		if auth == "" {
			logger.Warn("missing authorization header", zap.String("path", c.Path()))
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "missing token"})
		}

		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token format"})
		}

		claims, err := utils.ParseToken(parts[1], secret)
		if err != nil {
			logger.Warn("invalid token", zap.Error(err))
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token"})
		}

		c.Locals("username", claims.Username)
		return c.Next()
	}
}
