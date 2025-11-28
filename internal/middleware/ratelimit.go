package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/zakirkun/sage-wa-gateway/internal/config"
	"github.com/zakirkun/sage-wa-gateway/internal/database"
	"github.com/zakirkun/sage-wa-gateway/internal/models"
)

// RateLimiter middleware implements rate limiting per device
func RateLimiter(db *database.DB, cfg *config.RateLimitConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Get device from context (set by auth middleware)
			deviceInterface := c.Get("device")
			if deviceInterface == nil {
				// No device in context, skip rate limiting
				return next(c)
			}

			device, ok := deviceInterface.(*models.Device)
			if !ok {
				return next(c)
			}

			// Check rate limit
			exceeded, err := db.CheckRateLimit(
				c.Request().Context(),
				device.ID,
				cfg.WindowMinutes,
				cfg.MessagesPerMinute,
			)

			if err != nil {
				// Log error but don't block request
				return next(c)
			}

			if exceeded {
				// Get current count for response headers
				count, _ := db.GetRateLimitInfo(
					c.Request().Context(),
					device.ID,
					cfg.WindowMinutes,
				)

				// Set rate limit headers
				c.Response().Header().Set("X-RateLimit-Limit", 
					string(rune(cfg.MessagesPerMinute)))
				c.Response().Header().Set("X-RateLimit-Remaining", "0")
				c.Response().Header().Set("X-RateLimit-Reset", 
					string(rune(cfg.WindowMinutes*60)))

				return echo.NewHTTPError(http.StatusTooManyRequests, 
					map[string]interface{}{
						"error":   "Rate limit exceeded",
						"limit":   cfg.MessagesPerMinute,
						"window":  cfg.WindowMinutes,
						"current": count,
					})
			}

			// Get current count for response headers
			count, _ := db.GetRateLimitInfo(
				c.Request().Context(),
				device.ID,
				cfg.WindowMinutes,
			)

			// Set rate limit headers
			remaining := cfg.MessagesPerMinute - count
			if remaining < 0 {
				remaining = 0
			}

			c.Response().Header().Set("X-RateLimit-Limit", 
				string(rune(cfg.MessagesPerMinute)))
			c.Response().Header().Set("X-RateLimit-Remaining", 
				string(rune(remaining)))

			return next(c)
		}
	}
}
