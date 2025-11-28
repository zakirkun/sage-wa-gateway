package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/zakirkun/sage-wa-gateway/internal/database"
	"github.com/zakirkun/sage-wa-gateway/internal/models"
	"github.com/zakirkun/sage-wa-gateway/internal/whatsapp"
)

type DeviceHandler struct {
	db            *database.DB
	clientManager *whatsapp.ClientManager
}

func NewDeviceHandler(db *database.DB, clientManager *whatsapp.ClientManager) *DeviceHandler {
	return &DeviceHandler{
		db:            db,
		clientManager: clientManager,
	}
}

// RegisterDevice creates a new device
// POST /api/v1/devices
func (h *DeviceHandler) RegisterDevice(c echo.Context) error {
	var req models.CreateDeviceRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body")
	}

	if req.PhoneNumber == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Phone number is required")
	}

	// Check if device already exists
	existing, _ := h.db.GetDeviceByPhoneNumber(c.Request().Context(), req.PhoneNumber)
	if existing != nil {
		return echo.NewHTTPError(http.StatusConflict, "Device already registered")
	}

	// Generate API key
	apiKey, err := generateAPIKey()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to generate API key")
	}

	// Create device in database
	device, err := h.db.CreateDevice(c.Request().Context(), req.PhoneNumber, apiKey)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to create device")
	}

	// Create WhatsApp client
	client, qrCode, err := h.clientManager.CreateClient(c.Request().Context(), device)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to create WhatsApp client")
	}

	// Prepare response
	response := models.DeviceResponse{
		ID:          device.ID,
		PhoneNumber: device.PhoneNumber,
		APIKey:      device.APIKey,
		Status:      device.Status,
		CreatedAt:   device.CreatedAt,
		QRCode:      qrCode,
	}

	if client.Store.ID != nil {
		response.DeviceJID = client.Store.ID.String()
	}

	return c.JSON(http.StatusCreated, response)
}

// ListDevices retrieves all devices
// GET /api/v1/devices
func (h *DeviceHandler) ListDevices(c echo.Context) error {
	devices, err := h.db.GetAllDevices(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to retrieve devices")
	}

	// Convert to response format (hide API keys)
	responses := make([]models.DeviceResponse, len(devices))
	for i, device := range devices {
		responses[i] = models.DeviceResponse{
			ID:          device.ID,
			PhoneNumber: device.PhoneNumber,
			DeviceJID:   device.DeviceJID,
			Status:      device.Status,
			CreatedAt:   device.CreatedAt,
		}
	}

	return c.JSON(http.StatusOK, responses)
}

// GetDevice retrieves a specific device
// GET /api/v1/devices/:phone
func (h *DeviceHandler) GetDevice(c echo.Context) error {
	phoneNumber := c.Param("phone")

	device, err := h.db.GetDeviceByPhoneNumber(c.Request().Context(), phoneNumber)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Device not found")
	}

	response := models.DeviceResponse{
		ID:          device.ID,
		PhoneNumber: device.PhoneNumber,
		DeviceJID:   device.DeviceJID,
		Status:      device.Status,
		CreatedAt:   device.CreatedAt,
	}

	return c.JSON(http.StatusOK, response)
}

// DeleteDevice removes a device
// DELETE /api/v1/devices/:phone
func (h *DeviceHandler) DeleteDevice(c echo.Context) error {
	phoneNumber := c.Param("phone")

	// Get device first
	device, err := h.db.GetDeviceByPhoneNumber(c.Request().Context(), phoneNumber)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Device not found")
	}

	// Disconnect WhatsApp client
	if err := h.clientManager.DisconnectClient(device.ID); err != nil {
		// Log error but continue with deletion
	}

	// Delete from database
	if err := h.db.DeleteDevice(c.Request().Context(), phoneNumber); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to delete device")
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Device deleted successfully",
	})
}

// GetQRCode retrieves QR code for pairing
// GET /api/v1/devices/:phone/qr
func (h *DeviceHandler) GetQRCode(c echo.Context) error {
	phoneNumber := c.Param("phone")

	device, err := h.db.GetDeviceByPhoneNumber(c.Request().Context(), phoneNumber)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Device not found")
	}

	if device.Status == "connected" {
		return echo.NewHTTPError(http.StatusBadRequest, "Device already connected")
	}

	// Try to get or create client
	_, qrCode, err := h.clientManager.CreateClient(c.Request().Context(), device)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to generate QR code")
	}

	if qrCode == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Device already connected")
	}

	return c.JSON(http.StatusOK, map[string]string{
		"qr_code": qrCode,
	})
}

// generateAPIKey generates a random API key
func generateAPIKey() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
