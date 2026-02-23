package middlewares

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"module_6/cmd/server/utils"
)

func TestAuthRequired_NoHeader(t *testing.T) {
	app := fiber.New()
	logger := zap.NewNop()

	app.Use(AuthRequired("secret", logger))
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestAuthRequired_InvalidFormat(t *testing.T) {
	app := fiber.New()
	logger := zap.NewNop()

	app.Use(AuthRequired("secret", logger))
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "InvalidFormat")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestAuthRequired_ValidToken(t *testing.T) {
	secret := "testsecret"
	app := fiber.New()
	logger := zap.NewNop()

	app.Use(AuthRequired(secret, logger))
	app.Get("/test", func(c *fiber.Ctx) error {
		username := c.Locals("username").(string)
		return c.SendString(username)
	})

	token, err := utils.GenerateToken("testuser", secret)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	body, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "testuser", string(body))
}

func TestAuthRequired_ExpiredOrBadToken(t *testing.T) {
	app := fiber.New()
	logger := zap.NewNop()

	app.Use(AuthRequired("secret", logger))
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer invalid.token.here")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}
