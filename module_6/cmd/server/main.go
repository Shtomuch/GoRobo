package main

import (
	"log"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/swagger"
	"go.uber.org/zap"

	_ "module_6/docs"

	"module_6/cmd/server/handlers"
	"module_6/cmd/server/middlewares"
	"module_6/cmd/server/utils"
	"module_6/internal/clients"
	"module_6/internal/config"
	"module_6/internal/services"
)

// @title Chat API
// @version 1.0
// @description Chat application with channels and WebSocket support
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatal(err)
	}
	defer logger.Sync()

	cfg := config.Load()

	db, cleanup, err := clients.NewMongoDB(cfg.MongoURI, cfg.DBName, logger)
	if err != nil {
		logger.Fatal("failed to connect to mongodb", zap.Error(err))
	}
	defer cleanup()

	authService := services.NewAuthService(db, logger)
	channelService := services.NewChannelService(db, logger)
	hub := services.NewHub(logger)

	authHandler := handlers.NewAuthHandler(authService, cfg.JWTSecret, logger)
	channelHandler := handlers.NewChannelHandler(channelService, hub, logger)

	app := fiber.New()
	app.Use(cors.New())
	app.Use(middlewares.RequestLogger(logger))

	app.Get("/swagger/*", swagger.HandlerDefault)

	auth := app.Group("/auth")
	auth.Post("/sign-up", authHandler.SignUp)
	auth.Post("/sign-in", authHandler.SignIn)

	channel := app.Group("/channel", middlewares.AuthRequired(cfg.JWTSecret, logger))
	channel.Post("/create", channelHandler.CreateChannel)
	channel.Get("/list", channelHandler.ListChannels)
	channel.Post("/send", channelHandler.SendMessage)
	channel.Get("/history", channelHandler.GetHistory)

	app.Use("/channel/listen", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			token := c.Query("token")
			if token == "" {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "token required"})
			}
			claims, err := utils.ParseToken(token, cfg.JWTSecret)
			if err != nil {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token"})
			}
			c.Locals("username", claims.Username)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	app.Get("/channel/listen", channelHandler.Listen())

	logger.Info("server starting", zap.String("port", cfg.Port))
	if err := app.Listen(":" + cfg.Port); err != nil {
		logger.Fatal("server failed", zap.Error(err))
	}
}
