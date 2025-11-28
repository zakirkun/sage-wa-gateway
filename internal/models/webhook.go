package models

import (
	"time"
)

// Webhook represents webhook configuration
type Webhook struct {
	ID        string    `json:"id"`
	DeviceID  string    `json:"device_id"`
	URL       string    `json:"url"`
	Secret    string    `json:"secret"`
	Events    []string  `json:"events"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// WebhookRequest represents webhook configuration request
type WebhookRequest struct {
	URL      string   `json:"url" validate:"required,url"`
	Secret   string   `json:"secret" validate:"required,min=16"`
	Events   []string `json:"events" validate:"required,min=1"`
	IsActive bool     `json:"is_active"`
}

// WebhookPayload represents the payload sent to webhook URL
type WebhookPayload struct {
	Event     string      `json:"event"`
	Timestamp time.Time   `json:"timestamp"`
	Device    string      `json:"device"` // phone number
	Data      interface{} `json:"data"`
}

// WebhookMessageData represents message data in webhook payload
type WebhookMessageData struct {
	MessageID   string    `json:"message_id"`
	FromNumber  string    `json:"from_number"`
	ToNumber    string    `json:"to_number"`
	MessageType string    `json:"message_type"`
	Content     string    `json:"content"`
	MediaURL    string    `json:"media_url,omitempty"`
	Timestamp   time.Time `json:"timestamp"`
}
