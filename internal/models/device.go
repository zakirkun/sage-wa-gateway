package models

import (
	"time"
)

// Device represents a WhatsApp device
type Device struct {
	ID          string    `json:"id"`
	PhoneNumber string    `json:"phone_number"`
	APIKey      string    `json:"api_key"`
	DeviceJID   string    `json:"device_jid,omitempty"`
	Status      string    `json:"status"` // pending, connected, disconnected, error
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// DeviceSession represents device session data
type DeviceSession struct {
	ID          string    `json:"id"`
	DeviceID    string    `json:"device_id"`
	SessionData []byte    `json:"session_data"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateDeviceRequest represents request to create a device
type CreateDeviceRequest struct {
	PhoneNumber string `json:"phone_number" validate:"required"`
}

// DeviceResponse represents device response without sensitive data
type DeviceResponse struct {
	ID          string    `json:"id"`
	PhoneNumber string    `json:"phone_number"`
	APIKey      string    `json:"api_key,omitempty"` // Only shown on creation
	DeviceJID   string    `json:"device_jid,omitempty"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	QRCode      string    `json:"qr_code,omitempty"` // Only for initial pairing
}
