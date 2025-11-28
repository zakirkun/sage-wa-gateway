package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/lib/pq"
	"github.com/zakirkun/sage-wa-gateway/internal/models"
)

// ===== DEVICE QUERIES =====

// CreateDevice creates a new device
func (db *DB) CreateDevice(ctx context.Context, phoneNumber, apiKey string) (*models.Device, error) {
	query := `
		INSERT INTO devices (phone_number, api_key, status)
		VALUES ($1, $2, 'pending')
		RETURNING id, phone_number, api_key, device_jid, status, created_at, updated_at
	`

	var device models.Device
	err := db.QueryRowContext(ctx, query, phoneNumber, apiKey).Scan(
		&device.ID,
		&device.PhoneNumber,
		&device.APIKey,
		&device.DeviceJID,
		&device.Status,
		&device.CreatedAt,
		&device.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create device: %w", err)
	}

	return &device, nil
}

// GetDeviceByAPIKey retrieves a device by API key
func (db *DB) GetDeviceByAPIKey(ctx context.Context, apiKey string) (*models.Device, error) {
	query := `
		SELECT id, phone_number, api_key, device_jid, status, created_at, updated_at
		FROM devices
		WHERE api_key = $1
	`

	var device models.Device
	err := db.QueryRowContext(ctx, query, apiKey).Scan(
		&device.ID,
		&device.PhoneNumber,
		&device.APIKey,
		&device.DeviceJID,
		&device.Status,
		&device.CreatedAt,
		&device.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("device not found")
		}
		return nil, fmt.Errorf("failed to get device: %w", err)
	}

	return &device, nil
}

// GetDeviceByPhoneNumber retrieves a device by phone number
func (db *DB) GetDeviceByPhoneNumber(ctx context.Context, phoneNumber string) (*models.Device, error) {
	query := `
		SELECT id, phone_number, api_key, device_jid, status, created_at, updated_at
		FROM devices
		WHERE phone_number = $1
	`

	var device models.Device
	err := db.QueryRowContext(ctx, query, phoneNumber).Scan(
		&device.ID,
		&device.PhoneNumber,
		&device.APIKey,
		&device.DeviceJID,
		&device.Status,
		&device.CreatedAt,
		&device.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("device not found")
		}
		return nil, fmt.Errorf("failed to get device: %w", err)
	}

	return &device, nil
}

// GetAllDevices retrieves all devices
func (db *DB) GetAllDevices(ctx context.Context) ([]*models.Device, error) {
	query := `
		SELECT id, phone_number, api_key, device_jid, status, created_at, updated_at
		FROM devices
		ORDER BY created_at DESC
	`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get devices: %w", err)
	}
	defer rows.Close()

	var devices []*models.Device
	for rows.Next() {
		var device models.Device
		if err := rows.Scan(
			&device.ID,
			&device.PhoneNumber,
			&device.APIKey,
			&device.DeviceJID,
			&device.Status,
			&device.CreatedAt,
			&device.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan device: %w", err)
		}
		devices = append(devices, &device)
	}

	return devices, nil
}

// UpdateDeviceStatus updates device status
func (db *DB) UpdateDeviceStatus(ctx context.Context, deviceID, status string) error {
	query := `
		UPDATE devices
		SET status = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`

	_, err := db.ExecContext(ctx, query, status, deviceID)
	if err != nil {
		return fmt.Errorf("failed to update device status: %w", err)
	}

	return nil
}

// UpdateDeviceJID updates device JID
func (db *DB) UpdateDeviceJID(ctx context.Context, deviceID, jid string) error {
	query := `
		UPDATE devices
		SET device_jid = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`

	_, err := db.ExecContext(ctx, query, jid, deviceID)
	if err != nil {
		return fmt.Errorf("failed to update device JID: %w", err)
	}

	return nil
}

// DeleteDevice deletes a device
func (db *DB) DeleteDevice(ctx context.Context, phoneNumber string) error {
	query := `DELETE FROM devices WHERE phone_number = $1`

	result, err := db.ExecContext(ctx, query, phoneNumber)
	if err != nil {
		return fmt.Errorf("failed to delete device: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("device not found")
	}

	return nil
}

// ===== SESSION QUERIES =====

// SaveSession saves device session data
func (db *DB) SaveSession(ctx context.Context, deviceID string, sessionData []byte) error {
	query := `
		INSERT INTO device_sessions (device_id, session_data)
		VALUES ($1, $2)
		ON CONFLICT (device_id)
		DO UPDATE SET session_data = $2, updated_at = CURRENT_TIMESTAMP
	`

	_, err := db.ExecContext(ctx, query, deviceID, sessionData)
	if err != nil {
		return fmt.Errorf("failed to save session: %w", err)
	}

	return nil
}

// GetSession retrieves device session data
func (db *DB) GetSession(ctx context.Context, deviceID string) ([]byte, error) {
	query := `
		SELECT session_data
		FROM device_sessions
		WHERE device_id = $1
	`

	var sessionData []byte
	err := db.QueryRowContext(ctx, query, deviceID).Scan(&sessionData)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No session found, return nil without error
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	return sessionData, nil
}

// ===== MESSAGE QUERIES =====

// CreateMessage creates a new message record
func (db *DB) CreateMessage(ctx context.Context, msg *models.Message) error {
	query := `
		INSERT INTO messages (device_id, message_id, from_number, to_number, message_type, content, media_url, status, direction)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at
	`

	err := db.QueryRowContext(ctx, query,
		msg.DeviceID,
		msg.MessageID,
		msg.FromNumber,
		msg.ToNumber,
		msg.MessageType,
		msg.Content,
		msg.MediaURL,
		msg.Status,
		msg.Direction,
	).Scan(&msg.ID, &msg.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create message: %w", err)
	}

	return nil
}

// GetMessageHistory retrieves message history
func (db *DB) GetMessageHistory(ctx context.Context, deviceID string, query *models.MessageHistoryQuery) ([]*models.Message, error) {
	sql := `
		SELECT id, device_id, message_id, from_number, to_number, message_type, content, media_url, status, direction, created_at
		FROM messages
		WHERE device_id = $1
	`
	args := []interface{}{deviceID}
	argPos := 2

	if query.Direction != "" {
		sql += fmt.Sprintf(" AND direction = $%d", argPos)
		args = append(args, query.Direction)
		argPos++
	}

	if query.Status != "" {
		sql += fmt.Sprintf(" AND status = $%d", argPos)
		args = append(args, query.Status)
		argPos++
	}

	sql += " ORDER BY created_at DESC"

	if query.Limit > 0 {
		sql += fmt.Sprintf(" LIMIT $%d", argPos)
		args = append(args, query.Limit)
		argPos++
	} else {
		sql += fmt.Sprintf(" LIMIT $%d", argPos)
		args = append(args, 50) // Default limit
		argPos++
	}

	if query.Offset > 0 {
		sql += fmt.Sprintf(" OFFSET $%d", argPos)
		args = append(args, query.Offset)
	}

	rows, err := db.QueryContext(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get message history: %w", err)
	}
	defer rows.Close()

	var messages []*models.Message
	for rows.Next() {
		var msg models.Message
		if err := rows.Scan(
			&msg.ID,
			&msg.DeviceID,
			&msg.MessageID,
			&msg.FromNumber,
			&msg.ToNumber,
			&msg.MessageType,
			&msg.Content,
			&msg.MediaURL,
			&msg.Status,
			&msg.Direction,
			&msg.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan message: %w", err)
		}
		messages = append(messages, &msg)
	}

	return messages, nil
}

// UpdateMessageStatus updates message status
func (db *DB) UpdateMessageStatus(ctx context.Context, messageID, status string) error {
	query := `
		UPDATE messages
		SET status = $1
		WHERE message_id = $2
	`

	_, err := db.ExecContext(ctx, query, status, messageID)
	if err != nil {
		return fmt.Errorf("failed to update message status: %w", err)
	}

	return nil
}

// ===== WEBHOOK QUERIES =====

// CreateWebhook creates a new webhook configuration
func (db *DB) CreateWebhook(ctx context.Context, deviceID string, webhook *models.WebhookRequest) (*models.Webhook, error) {
	query := `
		INSERT INTO webhooks (device_id, url, secret, events, is_active)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (device_id)
		DO UPDATE SET url = $2, secret = $3, events = $4, is_active = $5, updated_at = CURRENT_TIMESTAMP
		RETURNING id, device_id, url, secret, events, is_active, created_at, updated_at
	`

	var w models.Webhook
	err := db.QueryRowContext(ctx, query,
		deviceID,
		webhook.URL,
		webhook.Secret,
		pq.Array(webhook.Events),
		webhook.IsActive,
	).Scan(
		&w.ID,
		&w.DeviceID,
		&w.URL,
		&w.Secret,
		pq.Array(&w.Events),
		&w.IsActive,
		&w.CreatedAt,
		&w.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create webhook: %w", err)
	}

	return &w, nil
}

// GetWebhookByDeviceID retrieves webhook configuration by device ID
func (db *DB) GetWebhookByDeviceID(ctx context.Context, deviceID string) (*models.Webhook, error) {
	query := `
		SELECT id, device_id, url, secret, events, is_active, created_at, updated_at
		FROM webhooks
		WHERE device_id = $1
	`

	var w models.Webhook
	err := db.QueryRowContext(ctx, query, deviceID).Scan(
		&w.ID,
		&w.DeviceID,
		&w.URL,
		&w.Secret,
		pq.Array(&w.Events),
		&w.IsActive,
		&w.CreatedAt,
		&w.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("webhook not found")
		}
		return nil, fmt.Errorf("failed to get webhook: %w", err)
	}

	return &w, nil
}

// DeleteWebhook deletes webhook configuration
func (db *DB) DeleteWebhook(ctx context.Context, deviceID string) error {
	query := `DELETE FROM webhooks WHERE device_id = $1`

	result, err := db.ExecContext(ctx, query, deviceID)
	if err != nil {
		return fmt.Errorf("failed to delete webhook: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("webhook not found")
	}

	return nil
}

// ===== RATE LIMIT QUERIES =====

// CheckRateLimit checks if rate limit is exceeded
func (db *DB) CheckRateLimit(ctx context.Context, deviceID string, windowMinutes int, maxMessages int) (bool, error) {
	windowStart := time.Now().Truncate(time.Duration(windowMinutes) * time.Minute)

	query := `
		INSERT INTO rate_limits (device_id, window_start, message_count)
		VALUES ($1, $2, 1)
		ON CONFLICT (device_id, window_start)
		DO UPDATE SET message_count = rate_limits.message_count + 1, updated_at = CURRENT_TIMESTAMP
		RETURNING message_count
	`

	var count int
	err := db.QueryRowContext(ctx, query, deviceID, windowStart).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check rate limit: %w", err)
	}

	// Return true if limit exceeded
	return count > maxMessages, nil
}

// GetRateLimitInfo gets current rate limit info for a device
func (db *DB) GetRateLimitInfo(ctx context.Context, deviceID string, windowMinutes int) (int, error) {
	windowStart := time.Now().Truncate(time.Duration(windowMinutes) * time.Minute)

	query := `
		SELECT COALESCE(message_count, 0)
		FROM rate_limits
		WHERE device_id = $1 AND window_start = $2
	`

	var count int
	err := db.QueryRowContext(ctx, query, deviceID, windowStart).Scan(&count)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, fmt.Errorf("failed to get rate limit info: %w", err)
	}

	return count, nil
}

// CleanupOldRateLimits removes old rate limit records (older than 24 hours)
func (db *DB) CleanupOldRateLimits(ctx context.Context) error {
	query := `
		DELETE FROM rate_limits
		WHERE window_start < NOW() - INTERVAL '24 hours'
	`

	_, err := db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to cleanup old rate limits: %w", err)
	}

	return nil
}
