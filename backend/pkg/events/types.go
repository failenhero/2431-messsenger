package events

import (
	"time"

	"github.com/google/uuid"
)

const (
	ChannelMsgNew       = "msg:new"
	ChannelMsgDelivered = "msg:delivered"
	ChannelDeviceOnline = "device:online"
	ChannelDeviceOffline = "device:offline"
)

type MsgNewEvent struct {
	MessageID        uuid.UUID `json:"message_id"`
	SenderID         uuid.UUID `json:"sender_id"`
	RecipientID      uuid.UUID `json:"recipient_id"`
	RecipientDeviceID uuid.UUID `json:"recipient_device_id"`
	Timestamp        time.Time `json:"timestamp"`
}

type MsgDeliveredEvent struct {
	MessageID   uuid.UUID `json:"message_id"`
	DeviceID    uuid.UUID `json:"device_id"`
	DeliveredAt time.Time `json:"delivered_at"`
}

type DeviceOnlineEvent struct {
	DeviceID   uuid.UUID `json:"device_id"`
	UserID     uuid.UUID `json:"user_id"`
	InstanceID string    `json:"instance_id"`
}

type DeviceOfflineEvent struct {
	DeviceID uuid.UUID `json:"device_id"`
	UserID   uuid.UUID `json:"user_id"`
}
