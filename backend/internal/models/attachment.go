package models

import (
	"time"

	"github.com/google/uuid"
)

type Attachment struct {
	ID            uuid.UUID  `json:"id"`
	MessageID     *uuid.UUID `json:"message_id,omitempty"`
	StorageKey    string     `json:"-"`
	EncryptedSize *int64     `json:"encrypted_size,omitempty"`
	ContentType   *string    `json:"content_type,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}
