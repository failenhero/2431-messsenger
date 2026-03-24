package models

import (
	"time"

	"github.com/google/uuid"
)

type Device struct {
	ID            uuid.UUID  `json:"id"`
	UserID        uuid.UUID  `json:"user_id"`
	Platform      string     `json:"platform"`
	PushToken     *string    `json:"push_token,omitempty"`
	AuthTokenHash *string    `json:"-"`
	CreatedAt     time.Time  `json:"created_at"`
	LastSeenAt    *time.Time `json:"last_seen_at,omitempty"`
}
