package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	
	"github.com/zakirkun/sage-wa-gateway/internal/config"
	"github.com/zakirkun/sage-wa-gateway/internal/database"
	"github.com/zakirkun/sage-wa-gateway/internal/handlers"
	customMiddleware "github.com/zakirkun/sage-wa-gateway/internal/middleware"
	"github.com/zakirkun/sage-wa-gateway/internal/whatsapp"
)

func main() {
	// Load .env file if exists
	_ = godotenv.Load()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize database
	db, err := database.Connect(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("✓ Connected to database")

	// Run migrations
	if err := db.RunMigrations("./migrations"); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	log.Println("✓ Database migrations completed")

	// Initialize WhatsApp client manager
	clientManager, err := whatsapp.NewClientManager(db, "whatsapp_sessions/store.db")
	if err != nil {
		log.Fatalf("Failed to create WhatsApp client manager: %v", err)
	}
	defer clientManager.Shutdown()

	log.Println("✓ WhatsApp client manager initialized")

	// Restore existing device sessions
	go restoreDeviceSessions(db, clientManager)

	// Initialize Echo
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	e.Use(middleware.RequestID())

	// Health check endpoint
	e.GET("/health", func(c echo.Context) error {
		ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
		defer cancel()

		if err := db.HealthCheck(ctx); err != nil {
			return c.JSON(500, map[string]string{
				"status": "unhealthy",
				"error":  err.Error(),
			})
		}

		return c.JSON(200, map[string]string{
			"status":  "healthy",
			"version": "1.0.0",
		})
	})

	// API routes
	api := e.Group("/api/v1")

	// Device management endpoints (no auth required for registration)
	deviceHandler := handlers.NewDeviceHandler(db, clientManager)
	api.POST("/devices", deviceHandler.RegisterDevice)
	api.GET("/devices", deviceHandler.ListDevices)
	api.GET("/devices/:phone", deviceHandler.GetDevice)
	api.DELETE("/devices/:phone", deviceHandler.DeleteDevice)
	api.GET("/devices/:phone/qr", deviceHandler.GetQRCode)

	// Message endpoints (requires authentication and rate limiting)
	messageHandler := handlers.NewMessageHandler(db, clientManager)
	messageGroup := api.Group("/messages")
	messageGroup.Use(customMiddleware.APIKeyAuth(db))
	messageGroup.Use(customMiddleware.RateLimiter(db, &cfg.RateLimit))
	messageGroup.POST("/send", messageHandler.SendMessage)
	messageGroup.GET("/history", messageHandler.GetMessageHistory)

	// Webhook endpoints (requires authentication)
	webhookHandler := handlers.NewWebhookHandler(db)
	webhookGroup := api.Group("/webhook")
	webhookGroup.Use(customMiddleware.APIKeyAuth(db))
	webhookGroup.POST("", webhookHandler.ConfigureWebhook)
	webhookGroup.GET("", webhookHandler.GetWebhook)
	webhookGroup.PUT("", webhookHandler.UpdateWebhook)
	webhookGroup.DELETE("", webhookHandler.DeleteWebhook)

	// Start server in a goroutine
	go func() {
		addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
		log.Printf("✓ Server starting on %s", addr)
		if err := e.Start(addr); err != nil {
			log.Printf("Server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited gracefully")
}

// restoreDeviceSessions restores existing device sessions on startup
func restoreDeviceSessions(db *database.DB, clientManager *whatsapp.ClientManager) {
	ctx := context.Background()

	devices, err := db.GetAllDevices(ctx)
	if err != nil {
		log.Printf("Failed to get devices for restoration: %v", err)
		return
	}

	for _, device := range devices {
		if device.Status == "connected" {
			log.Printf("Restoring session for device: %s", device.PhoneNumber)
			_, _, err := clientManager.CreateClient(ctx, device)
			if err != nil {
				log.Printf("Failed to restore session for %s: %v", device.PhoneNumber, err)
			}
		}
	}

	log.Printf("✓ Restored %d device sessions", len(devices))
}
