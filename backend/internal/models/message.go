package models

import (
	"time"

	"github.com/google/uuid"
)

type Message struct {
	ID              uuid.UUID `json:"id"`
	ConversationID  uuid.UUID `json:"conversation_id"`
	SenderID        uuid.UUID `json:"sender_id"`
	RecipientID     uuid.UUID `json:"recipient_id"`
	SenderDeviceID  uuid.UUID `json:"sender_device_id"`
	Ciphertext      []byte    `json:"ciphertext"`
	MessageType     int16     `json:"message_type"`
	Timestamp       time.Time `json:"timestamp"`
	ServerTimestamp time.Time `json:"server_timestamp"`
}

type MessageDelivery struct {
	ID          int        `json:"id"`
	MessageID   uuid.UUID  `json:"message_id"`
	DeviceID    uuid.UUID  `json:"device_id"`
	Status      int16      `json:"status"`
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
}
