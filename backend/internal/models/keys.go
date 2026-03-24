package models

import (
	"time"

	"github.com/google/uuid"
)

type IdentityKeys struct {
	DeviceID       uuid.UUID `json:"device_id"`
	IdentityKey    []byte    `json:"identity_key"`
	SignedPrekey   []byte    `json:"signed_prekey"`
	SignedPrekeySig []byte   `json:"signed_prekey_sig"`
	SignedPrekeyID int       `json:"signed_prekey_id"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Prekey struct {
	ID         int        `json:"id"`
	DeviceID   uuid.UUID  `json:"device_id"`
	PrekeyID   int        `json:"prekey_id"`
	PublicKey  []byte     `json:"public_key"`
	Used       bool       `json:"used"`
	ConsumedAt *time.Time `json:"consumed_at,omitempty"`
}

type KeyBundle struct {
	IdentityKey     []byte `json:"identity_key"`
	SignedPrekey    []byte `json:"signed_prekey"`
	SignedPrekeySig []byte `json:"signed_prekey_sig"`
	SignedPrekeyID  int    `json:"signed_prekey_id"`
	OneTimePrekey   []byte `json:"one_time_prekey,omitempty"`
	OneTimePrekeyID *int   `json:"one_time_prekey_id,omitempty"`
	PrekeysRemaining int  `json:"prekeys_remaining"`
}
