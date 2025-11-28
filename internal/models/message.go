package models

import (
	"time"
)

// Message represents a WhatsApp message
type Message struct {
	ID          string    `json:"id"`
	DeviceID    string    `json:"device_id"`
	MessageID   string    `json:"message_id"`
	FromNumber  string    `json:"from_number"`
	ToNumber    string    `json:"to_number"`
	MessageType string    `json:"message_type"` // text, image, video, document, audio
	Content     string    `json:"content"`
	MediaURL    string    `json:"media_url,omitempty"`
	Status      string    `json:"status"` // pending, sent, delivered, read, failed
	Direction   string    `json:"direction"` // inbound, outbound
	CreatedAt   time.Time `json:"created_at"`
}

// SendMessageRequest represents request to send a message
type SendMessageRequest struct {
	ToNumber    string `json:"to_number" validate:"required"`
	MessageType string `json:"message_type" validate:"required,oneof=text image video document audio"`
	Content     string `json:"content"`
	MediaURL    string `json:"media_url,omitempty"`
}

// MessageHistoryQuery represents query parameters for message history
type MessageHistoryQuery struct {
	Limit     int    `query:"limit"`
	Offset    int    `query:"offset"`
	Direction string `query:"direction"` // inbound, outbound, or empty for all
	Status    string `query:"status"`
}
