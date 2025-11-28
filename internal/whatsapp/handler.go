package whatsapp

import (
	"context"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"

	"github.com/zakirkun/sage-wa-gateway/internal/database"
	"github.com/zakirkun/sage-wa-gateway/internal/models"
	"github.com/zakirkun/sage-wa-gateway/internal/webhook"
)

// MessageHandler handles WhatsApp events
type MessageHandler struct {
	db            *database.DB
	device        *models.Device
	client        *whatsmeow.Client
	webhookSender *webhook.Sender
	logger        waLog.Logger
}

// NewMessageHandler creates a new message handler
func NewMessageHandler(db *database.DB, device *models.Device, client *whatsmeow.Client) *MessageHandler {
	return &MessageHandler{
		db:            db,
		device:        device,
		client:        client,
		webhookSender: webhook.NewSender(db, 10*time.Second, 3),
		logger:        waLog.Stdout("MessageHandler", "INFO", true),
	}
}

// HandleEvent handles WhatsApp events
func (h *MessageHandler) HandleEvent(evt interface{}) {
	switch v := evt.(type) {
	case *events.Message:
		h.handleIncomingMessage(v)
	case *events.Receipt:
		h.handleReceipt(v)
	case *events.Connected:
		h.handleConnected()
	case *events.Disconnected:
		h.handleDisconnected()
	case *events.LoggedOut:
		h.handleLoggedOut()
	}
}

func (h *MessageHandler) handleIncomingMessage(evt *events.Message) {
	ctx := context.Background()

	// Extract message content
	var content string
	var messageType string = "text"

	if evt.Message.GetConversation() != "" {
		content = evt.Message.GetConversation()
	} else if evt.Message.GetExtendedTextMessage() != nil {
		content = evt.Message.GetExtendedTextMessage().GetText()
	} else if evt.Message.GetImageMessage() != nil {
		messageType = "image"
		content = evt.Message.GetImageMessage().GetCaption()
	} else if evt.Message.GetVideoMessage() != nil {
		messageType = "video"
		content = evt.Message.GetVideoMessage().GetCaption()
	} else if evt.Message.GetDocumentMessage() != nil {
		messageType = "document"
		content = evt.Message.GetDocumentMessage().GetFileName()
	} else if evt.Message.GetAudioMessage() != nil {
		messageType = "audio"
	}

	// Save message to database
	msg := &models.Message{
		DeviceID:    h.device.ID,
		MessageID:   evt.Info.ID,
		FromNumber:  evt.Info.Sender.User,
		ToNumber:    h.device.PhoneNumber,
		MessageType: messageType,
		Content:     content,
		Status:      "received",
		Direction:   "inbound",
	}

	if err := h.db.CreateMessage(ctx, msg); err != nil {
		h.logger.Errorf("Failed to save incoming message: %v", err)
		return
	}

	h.logger.Infof("Received message from %s: %s", evt.Info.Sender.User, content)

	// Send webhook
	webhookData := models.WebhookMessageData{
		MessageID:   evt.Info.ID,
		FromNumber:  evt.Info.Sender.User,
		ToNumber:    h.device.PhoneNumber,
		MessageType: messageType,
		Content:     content,
		Timestamp:   evt.Info.Timestamp,
	}

	payload := models.WebhookPayload{
		Event:     "message.received",
		Timestamp: time.Now(),
		Device:    h.device.PhoneNumber,
		Data:      webhookData,
	}

	if err := h.webhookSender.SendWebhook(ctx, h.device.ID, payload); err != nil {
		h.logger.Errorf("Failed to send webhook: %v", err)
	}
}

func (h *MessageHandler) handleReceipt(evt *events.Receipt) {
	ctx := context.Background()

	// Update message status based on receipt type
	var status string
	switch evt.Type {
	case events.ReceiptTypeDelivered:
		status = "delivered"
	case events.ReceiptTypeRead:
		status = "read"
	case events.ReceiptTypeSender:
		status = "sent"
	default:
		return
	}

	// Update all messages in the receipt
	for _, msgID := range evt.MessageIDs {
		if err := h.db.UpdateMessageStatus(ctx, msgID, status); err != nil {
			h.logger.Errorf("Failed to update message status: %v", err)
		}
	}

	h.logger.Infof("Updated %d messages to status: %s", len(evt.MessageIDs), status)
}

func (h *MessageHandler) handleConnected() {
	ctx := context.Background()

	h.logger.Infof("Device %s connected", h.device.PhoneNumber)

	// Update device status
	if err := h.db.UpdateDeviceStatus(ctx, h.device.ID, "connected"); err != nil {
		h.logger.Errorf("Failed to update device status: %v", err)
	}

	// Update device JID if available
	if h.client.Store.ID != nil {
		jid := h.client.Store.ID.String()
		if err := h.db.UpdateDeviceJID(ctx, h.device.ID, jid); err != nil {
			h.logger.Errorf("Failed to update device JID: %v", err)
		}
	}
}

func (h *MessageHandler) handleDisconnected() {
	ctx := context.Background()

	h.logger.Warnf("Device %s disconnected", h.device.PhoneNumber)

	if err := h.db.UpdateDeviceStatus(ctx, h.device.ID, "disconnected"); err != nil {
		h.logger.Errorf("Failed to update device status: %v", err)
	}
}

func (h *MessageHandler) handleLoggedOut() {
	ctx := context.Background()

	h.logger.Warnf("Device %s logged out", h.device.PhoneNumber)

	if err := h.db.UpdateDeviceStatus(ctx, h.device.ID, "error"); err != nil {
		h.logger.Errorf("Failed to update device status: %v", err)
	}
}
