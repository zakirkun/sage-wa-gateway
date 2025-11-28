package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/zakirkun/sage-wa-gateway/internal/database"
	"github.com/zakirkun/sage-wa-gateway/internal/models"
)

type WebhookHandler struct {
	db *database.DB
}

func NewWebhookHandler(db *database.DB) *WebhookHandler {
	return &WebhookHandler{
		db: db,
	}
}

// ConfigureWebhook creates or updates webhook configuration
// POST /api/v1/webhook
func (h *WebhookHandler) ConfigureWebhook(c echo.Context) error {
	// Get device from context
	deviceInterface := c.Get("device")
	if deviceInterface == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
	}

	device, ok := deviceInterface.(*models.Device)
	if !ok {
		return echo.NewHTTPError(http.StatusInternalServerError, "Invalid device context")
	}

	var req models.WebhookRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body")
	}

	// Validate request
	if req.URL == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "url is required")
	}

	if req.Secret == "" {
		// Generate secret if not provided
		secret, err := generateSecret()
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "Failed to generate secret")
		}
		req.Secret = secret
	}

	if len(req.Events) == 0 {
		// Default events
		req.Events = []string{"message.received", "message.sent", "message.status"}
	}

	// Create or update webhook
	webhook, err := h.db.CreateWebhook(c.Request().Context(), device.ID, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to configure webhook")
	}

	return c.JSON(http.StatusOK, webhook)
}

// GetWebhook retrieves webhook configuration
// GET /api/v1/webhook
func (h *WebhookHandler) GetWebhook(c echo.Context) error {
	// Get device from context
	deviceInterface := c.Get("device")
	if deviceInterface == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
	}

	device, ok := deviceInterface.(*models.Device)
	if !ok {
		return echo.NewHTTPError(http.StatusInternalServerError, "Invalid device context")
	}

	webhook, err := h.db.GetWebhookByDeviceID(c.Request().Context(), device.ID)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Webhook not configured")
	}

	return c.JSON(http.StatusOK, webhook)
}

// UpdateWebhook updates webhook configuration
// PUT /api/v1/webhook
func (h *WebhookHandler) UpdateWebhook(c echo.Context) error {
	// Same as ConfigureWebhook (upsert)
	return h.ConfigureWebhook(c)
}

// DeleteWebhook removes webhook configuration
// DELETE /api/v1/webhook
func (h *WebhookHandler) DeleteWebhook(c echo.Context) error {
	// Get device from context
	deviceInterface := c.Get("device")
	if deviceInterface == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
	}

	device, ok := deviceInterface.(*models.Device)
	if !ok {
		return echo.NewHTTPError(http.StatusInternalServerError, "Invalid device context")
	}

	if err := h.db.DeleteWebhook(c.Request().Context(), device.ID); err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Webhook not found")
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Webhook deleted successfully",
	})
}

// generateSecret generates a random webhook secret
func generateSecret() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
