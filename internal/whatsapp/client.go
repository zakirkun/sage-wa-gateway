package whatsapp

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/skip2/go-qrcode"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waTypes "go.mau.fi/whatsmeow/types"
	waLog "go.mau.fi/whatsmeow/util/log"

	"github.com/zakirkun/sage-wa-gateway/internal/database"
	"github.com/zakirkun/sage-wa-gateway/internal/models"
)

// ClientManager manages multiple WhatsApp clients
type ClientManager struct {
	db       *database.DB
	clients  map[string]*whatsmeow.Client // map[deviceID]client
	handlers map[string]*MessageHandler   // map[deviceID]handler
	mu       sync.RWMutex
	sqlStore *sqlstore.Container
	logger   waLog.Logger
}

// NewClientManager creates a new client manager
func NewClientManager(db *database.DB, dbPath string) (*ClientManager, error) {
	// Create whatsmeow SQL store for internal use
	container, err := sqlstore.New(context.Background(), "sqlite3", fmt.Sprintf("file:%s?_foreign_keys=on", dbPath), waLog.Stdout("Database", "INFO", true))
	if err != nil {
		return nil, fmt.Errorf("failed to create sqlstore: %w", err)
	}

	return &ClientManager{
		db:       db,
		clients:  make(map[string]*whatsmeow.Client),
		handlers: make(map[string]*MessageHandler),
		sqlStore: container,
		logger:   waLog.Stdout("ClientManager", "INFO", true),
	}, nil
}

// CreateClient creates a new WhatsApp client for a device
func (cm *ClientManager) CreateClient(ctx context.Context, device *models.Device) (*whatsmeow.Client, string, error) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	// Check if client already exists
	if client, exists := cm.clients[device.ID]; exists {
		if client.IsConnected() {
			return client, "", nil
		}
	}

	// Get or create store device
	deviceStore, err := cm.sqlStore.GetFirstDevice(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get device store: %w", err)
	}

	if deviceStore == nil {
		deviceStore = cm.sqlStore.NewDevice()
	}

	// Create client
	client := whatsmeow.NewClient(deviceStore, cm.logger)

	// Set up event handler
	handler := NewMessageHandler(cm.db, device, client)
	client.AddEventHandler(handler.HandleEvent)

	// Store client and handler
	cm.clients[device.ID] = client
	cm.handlers[device.ID] = handler

	// If not connected, generate QR code
	if !client.IsLoggedIn() {
		qrChan, err := client.GetQRChannel(ctx)
		if err != nil {
			return nil, "", fmt.Errorf("failed to get QR channel: %w", err)
		}

		err = client.Connect()
		if err != nil {
			return nil, "", fmt.Errorf("failed to connect: %w", err)
		}

		// Get first QR code
		for evt := range qrChan {
			if evt.Event == "code" {
				// Generate QR code image as base64
				qrPNG, err := qrcode.Encode(evt.Code, qrcode.Medium, 256)
				if err != nil {
					return nil, "", fmt.Errorf("failed to encode QR: %w", err)
				}

				// Return QR code as data URL
				qrDataURL := fmt.Sprintf("data:image/png;base64,%s", qrPNG)
				return client, qrDataURL, nil
			}
		}
	} else {
		// Already logged in, just connect
		err = client.Connect()
		if err != nil {
			return nil, "", fmt.Errorf("failed to connect: %w", err)
		}

		// Update device status
		if err := cm.db.UpdateDeviceStatus(ctx, device.ID, "connected"); err != nil {
			cm.logger.Errorf("Failed to update device status: %v", err)
		}

		// Update device JID
		if client.Store.ID != nil {
			jid := client.Store.ID.String()
			if err := cm.db.UpdateDeviceJID(ctx, device.ID, jid); err != nil {
				cm.logger.Errorf("Failed to update device JID: %v", err)
			}
		}
	}

	return client, "", nil
}

// GetClient retrieves a client by device ID
func (cm *ClientManager) GetClient(deviceID string) (*whatsmeow.Client, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	client, exists := cm.clients[deviceID]
	if !exists {
		return nil, fmt.Errorf("client not found for device %s", deviceID)
	}

	return client, nil
}

// DisconnectClient disconnects a client
func (cm *ClientManager) DisconnectClient(deviceID string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	client, exists := cm.clients[deviceID]
	if !exists {
		return fmt.Errorf("client not found")
	}

	client.Disconnect()
	delete(cm.clients, deviceID)
	delete(cm.handlers, deviceID)

	return nil
}

// SendTextMessage sends a text message
func (cm *ClientManager) SendTextMessage(ctx context.Context, deviceID, toNumber, content string) (string, error) {
	client, err := cm.GetClient(deviceID)
	if err != nil {
		return "", err
	}

	if !client.IsConnected() {
		return "", fmt.Errorf("client not connected")
	}

	// Buat JID dari nomor. Terima masukan berbentuk JID penuh atau nomor saja.
	var jid waTypes.JID
	if strings.Contains(toNumber, "@") {
		jid, err = waTypes.ParseJID(toNumber)
		if err != nil {
			return "", fmt.Errorf("invalid JID: %w", err)
		}
	} else {
		jid = waTypes.NewJID(toNumber, waTypes.DefaultUserServer)
	}

	// Send message
	msg := &waE2E.Message{
		Conversation: &content,
	}

	resp, err := client.SendMessage(ctx, jid, msg)
	if err != nil {
		return "", fmt.Errorf("failed to send message: %w", err)
	}

	return resp.ID, nil
}

// Shutdown gracefully shuts down all clients
func (cm *ClientManager) Shutdown() {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	for deviceID, client := range cm.clients {
		cm.logger.Infof("Disconnecting client for device %s", deviceID)
		client.Disconnect()
	}

	cm.clients = make(map[string]*whatsmeow.Client)
	cm.handlers = make(map[string]*MessageHandler)
}
