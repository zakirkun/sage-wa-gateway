package middleware

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/zakirkun/sage-wa-gateway/internal/database"
)

// APIKeyAuth middleware validates API key and attaches device to context
func APIKeyAuth(db *database.DB) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Get API key from header
			apiKey := c.Request().Header.Get("X-API-Key")
			if apiKey == "" {
				// Try from Authorization header (Bearer token)
				authHeader := c.Request().Header.Get("Authorization")
				if strings.HasPrefix(authHeader, "Bearer ") {
					apiKey = strings.TrimPrefix(authHeader, "Bearer ")
				}
			}

			if apiKey == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "API key required")
			}

			// Validate API key
			device, err := db.GetDeviceByAPIKey(c.Request().Context(), apiKey)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "Invalid API key")
			}

			// Check if device is connected
			if device.Status != "connected" {
				return echo.NewHTTPError(http.StatusServiceUnavailable, 
					map[string]interface{}{
						"error": "Device not connected",
						"status": device.Status,
					})
			}

			// Attach device to context
			c.Set("device", device)

			return next(c)
		}
	}
}

// OptionalAPIKeyAuth middleware validates API key if present
func OptionalAPIKeyAuth(db *database.DB) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Get API key from header
			apiKey := c.Request().Header.Get("X-API-Key")
			if apiKey == "" {
				authHeader := c.Request().Header.Get("Authorization")
				if strings.HasPrefix(authHeader, "Bearer ") {
					apiKey = strings.TrimPrefix(authHeader, "Bearer ")
				}
			}

			if apiKey != "" {
				// Validate API key
				device, err := db.GetDeviceByAPIKey(c.Request().Context(), apiKey)
				if err == nil {
					// Attach device to context
					c.Set("device", device)
				}
			}

			return next(c)
		}
	}
}
