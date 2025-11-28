package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/zakirkun/sage-wa-gateway/internal/database"
	"github.com/zakirkun/sage-wa-gateway/internal/models"
)

// Sender handles webhook delivery
type Sender struct {
	db         *database.DB
	httpClient *http.Client
	maxRetries int
}

// NewSender creates a new webhook sender
func NewSender(db *database.DB, timeout time.Duration, maxRetries int) *Sender {
	return &Sender{
		db: db,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		maxRetries: maxRetries,
	}
}

// SendWebhook sends a webhook payload to the configured URL for a device
func (s *Sender) SendWebhook(ctx context.Context, deviceID string, payload models.WebhookPayload) error {
	// Get webhook configuration
	webhook, err := s.db.GetWebhookByDeviceID(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("no webhook configured: %w", err)
	}

	if !webhook.IsActive {
		return fmt.Errorf("webhook is not active")
	}

	// Check if event is subscribed
	if !s.isEventSubscribed(webhook.Events, payload.Event) {
		return nil // Not subscribed to this event, skip silently
	}

	// Marshal payload
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Generate HMAC signature
	signature := s.generateSignature(payloadBytes, webhook.Secret)

	// Send with retries
	return s.sendWithRetries(webhook.URL, payloadBytes, signature)
}

// sendWithRetries sends the webhook with exponential backoff retry
func (s *Sender) sendWithRetries(url string, payload []byte, signature string) error {
	var lastErr error

	for attempt := 0; attempt <= s.maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff: 1s, 2s, 4s, 8s...
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			time.Sleep(backoff)
		}

		err := s.sendWebhookRequest(url, payload, signature)
		if err == nil {
			return nil // Success
		}

		lastErr = err
	}

	return fmt.Errorf("failed after %d retries: %w", s.maxRetries, lastErr)
}

// sendWebhookRequest sends a single webhook HTTP request
func (s *Sender) sendWebhookRequest(url string, payload []byte, signature string) error {
	req, err := http.NewRequest("POST", url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Signature", signature)
	req.Header.Set("User-Agent", "WhatsApp-Gateway-Webhook/1.0")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body for logging
	_, _ = io.ReadAll(resp.Body)

	// Check response status
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}

	return nil
}

// generateSignature generates HMAC-SHA256 signature
func (s *Sender) generateSignature(payload []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// isEventSubscribed checks if an event is in the subscribed events list
func (s *Sender) isEventSubscribed(events []string, event string) bool {
	for _, e := range events {
		if e == event {
			return true
		}
	}
	return false
}

// VerifySignature verifies webhook signature
func VerifySignature(payload []byte, signature, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	expectedSignature := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}
