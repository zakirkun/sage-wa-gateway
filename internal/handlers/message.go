package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/zakirkun/sage-wa-gateway/internal/database"
	"github.com/zakirkun/sage-wa-gateway/internal/models"
	"github.com/zakirkun/sage-wa-gateway/internal/whatsapp"
)

type MessageHandler struct {
	db            *database.DB
	clientManager *whatsapp.ClientManager
}

func NewMessageHandler(db *database.DB, clientManager *whatsapp.ClientManager) *MessageHandler {
	return &MessageHandler{
		db:            db,
		clientManager: clientManager,
	}
}

// SendMessage sends a WhatsApp message
// POST /api/v1/messages/send
func (h *MessageHandler) SendMessage(c echo.Context) error {
	// Get device from context (set by auth middleware)
	deviceInterface := c.Get("device")
	if deviceInterface == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
	}

	device, ok := deviceInterface.(*models.Device)
	if !ok {
		return echo.NewHTTPError(http.StatusInternalServerError, "Invalid device context")
	}

	var req models.SendMessageRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body")
	}

	// Validate request
	if req.ToNumber == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "to_number is required")
	}

	if req.MessageType == "" {
		req.MessageType = "text"
	}

	if req.MessageType == "text" && req.Content == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "content is required for text messages")
	}

	// Currently only support text messages in this simplified version
	if req.MessageType != "text" {
		return echo.NewHTTPError(http.StatusNotImplemented, "Only text messages are currently supported")
	}

	// Normalize phone number (add country code if needed)
	toNumber := normalizePhoneNumber(req.ToNumber)

	// Send message via WhatsApp
	messageID, err := h.clientManager.SendTextMessage(
		c.Request().Context(),
		device.ID,
		toNumber,
		req.Content,
	)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to send message: "+err.Error())
	}

	// Save message to database
	msg := &models.Message{
		DeviceID:    device.ID,
		MessageID:   messageID,
		FromNumber:  device.PhoneNumber,
		ToNumber:    req.ToNumber,
		MessageType: req.MessageType,
		Content:     req.Content,
		MediaURL:    req.MediaURL,
		Status:      "sent",
		Direction:   "outbound",
	}

	if err := h.db.CreateMessage(c.Request().Context(), msg); err != nil {
		// Log error but don't fail the request
		// Message was sent successfully
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message_id": messageID,
		"status":     "sent",
		"to_number":  req.ToNumber,
	})
}

// GetMessageHistory retrieves message history
// GET /api/v1/messages/history
func (h *MessageHandler) GetMessageHistory(c echo.Context) error {
	// Get device from context
	deviceInterface := c.Get("device")
	if deviceInterface == nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
	}

	device, ok := deviceInterface.(*models.Device)
	if !ok {
		return echo.NewHTTPError(http.StatusInternalServerError, "Invalid device context")
	}

	// Parse query parameters
	var query models.MessageHistoryQuery
	if err := c.Bind(&query); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid query parameters")
	}

	// Set defaults
	if query.Limit <= 0 {
		query.Limit = 50
	}
	if query.Limit > 100 {
		query.Limit = 100
	}

	// Get message history
	messages, err := h.db.GetMessageHistory(c.Request().Context(), device.ID, &query)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to retrieve messages")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"messages": messages,
		"count":    len(messages),
		"limit":    query.Limit,
		"offset":   query.Offset,
	})
}

// normalizePhoneNumber adds @s.whatsapp.net suffix if not present
func normalizePhoneNumber(number string) string {
	// Remove any whitespace
	number = removeWhitespace(number)

	// Remove '+' if present
	if len(number) > 0 && number[0] == '+' {
		number = number[1:]
	}

	// Add WhatsApp suffix if not present
	if len(number) > 0 && !contains(number, "@") {
		number = number + "@s.whatsapp.net"
	}

	return number
}

func removeWhitespace(s string) string {
	result := ""
	for _, char := range s {
		if char != ' ' && char != '\t' && char != '\n' {
			result += string(char)
		}
	}
	return result
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
