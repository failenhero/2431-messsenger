package message

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/2431-messenger/backend/internal/conversation"
	"github.com/2431-messenger/backend/internal/device"
	"github.com/2431-messenger/backend/internal/models"
	"github.com/2431-messenger/backend/internal/ws"
	"github.com/2431-messenger/backend/pkg/events"
)

var ErrInvalidRecipient = errors.New("INVALID_RECIPIENT")

type Service struct {
	repo       Repository
	deviceRepo device.Repository
	convRepo   conversation.Repository
	hub        *ws.Hub
	publisher  *events.Publisher
}

func NewService(repo Repository, deviceRepo device.Repository, convRepo conversation.Repository, hub *ws.Hub, publisher *events.Publisher) *Service {
	return &Service{
		repo:       repo,
		deviceRepo: deviceRepo,
		convRepo:   convRepo,
		hub:        hub,
		publisher:  publisher,
	}
}

type IngestResult struct {
	MessageID uuid.UUID `json:"message_id"`
}

func (s *Service) Ingest(ctx context.Context, senderID, senderDeviceID, recipientID uuid.UUID,
	ciphertext []byte, messageType int16, clientTimestamp time.Time) (*IngestResult, error) {

	// 1. Resolve recipient's device
	recipientDevice, err := s.deviceRepo.GetByUserID(ctx, recipientID)
	if err != nil {
		return nil, ErrInvalidRecipient
	}

	// 2. Resolve or create conversation
	conv, err := s.convRepo.FindDirectConversation(ctx, senderID, recipientID)
	if err != nil {
		if errors.Is(err, conversation.ErrConversationNotFound) {
			conv, err = s.convRepo.Create(ctx, 1, []uuid.UUID{senderID, recipientID})
			if err != nil {
				return nil, fmt.Errorf("create conversation: %w", err)
			}
		} else {
			return nil, fmt.Errorf("find conversation: %w", err)
		}
	}

	// 3. Create message
	msg := &models.Message{
		ID:             uuid.New(),
		ConversationID: conv.ID,
		SenderID:       senderID,
		RecipientID:    recipientID,
		SenderDeviceID: senderDeviceID,
		Ciphertext:     ciphertext,
		MessageType:    messageType,
		Timestamp:      clientTimestamp,
	}

	if err := s.repo.Create(ctx, msg); err != nil {
		return nil, fmt.Errorf("create message: %w", err)
	}

	// 4. Create delivery record
	if err := s.repo.CreateDelivery(ctx, msg.ID, recipientDevice.ID); err != nil {
		return nil, fmt.Errorf("create delivery: %w", err)
	}

	// 5. Publish msg:new to Redis
	if s.publisher != nil {
		s.publisher.Publish(ctx, events.ChannelMsgNew, events.MsgNewEvent{
			MessageID:         msg.ID,
			SenderID:          senderID,
			RecipientID:       recipientID,
			RecipientDeviceID: recipientDevice.ID,
			Timestamp:         clientTimestamp,
		})
	}

	// 6. Try to deliver via WebSocket
	msgJSON, _ := json.Marshal(map[string]interface{}{
		"type":             "message",
		"message_id":       msg.ID,
		"conversation_id":  msg.ConversationID,
		"sender_id":        msg.SenderID,
		"sender_device_id": msg.SenderDeviceID,
		"ciphertext":       msg.Ciphertext,
		"message_type":     msg.MessageType,
		"timestamp":        msg.Timestamp,
		"server_timestamp": msg.ServerTimestamp,
	})

	if s.hub != nil && s.hub.SendToUser(recipientID, msgJSON) {
		// Mark as delivered
		s.repo.UpdateDeliveryStatus(ctx, msg.ID, recipientDevice.ID, 1)
		if s.publisher != nil {
			s.publisher.Publish(ctx, events.ChannelMsgDelivered, events.MsgDeliveredEvent{
				MessageID:   msg.ID,
				DeviceID:    recipientDevice.ID,
				DeliveredAt: time.Now(),
			})
		}
	}

	return &IngestResult{MessageID: msg.ID}, nil
}
