package sync

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/2431-messenger/backend/internal/models"
)

type KeysCounter interface {
	CountUnusedPrekeys(ctx context.Context, deviceID uuid.UUID) (int, error)
}

type SyncResponse struct {
	Messages         []models.Message `json:"messages"`
	NextCursor       *time.Time       `json:"next_cursor,omitempty"`
	HasMore          bool             `json:"has_more"`
	ReplenishPrekeys bool             `json:"replenish_prekeys"`
}

type Service struct {
	pool        *pgxpool.Pool
	keysCounter KeysCounter
}

func NewService(pool *pgxpool.Pool, keysCounter KeysCounter) *Service {
	return &Service{pool: pool, keysCounter: keysCounter}
}

func (s *Service) Sync(ctx context.Context, userID, deviceID uuid.UUID, cursor *time.Time, limit int) (*SyncResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	var messages []models.Message
	var err error

	if cursor != nil {
		rows, qErr := s.pool.Query(ctx,
			`SELECT id, conversation_id, sender_id, recipient_id, sender_device_id,
			        ciphertext, message_type, timestamp, server_timestamp
			 FROM messages WHERE recipient_id = $1 AND server_timestamp > $2
			 ORDER BY server_timestamp ASC LIMIT $3`,
			userID, *cursor, limit+1,
		)
		if qErr != nil {
			return nil, qErr
		}
		defer rows.Close()
		messages, err = scanMessages(rows)
	} else {
		rows, qErr := s.pool.Query(ctx,
			`SELECT id, conversation_id, sender_id, recipient_id, sender_device_id,
			        ciphertext, message_type, timestamp, server_timestamp
			 FROM messages WHERE recipient_id = $1
			 ORDER BY server_timestamp ASC LIMIT $2`,
			userID, limit+1,
		)
		if qErr != nil {
			return nil, qErr
		}
		defer rows.Close()
		messages, err = scanMessages(rows)
	}

	if err != nil {
		return nil, err
	}

	hasMore := len(messages) > limit
	if hasMore {
		messages = messages[:limit]
	}

	resp := &SyncResponse{
		Messages: messages,
		HasMore:  hasMore,
	}

	if len(messages) == 0 {
		resp.Messages = []models.Message{}
	}

	if len(messages) > 0 {
		last := messages[len(messages)-1].ServerTimestamp
		resp.NextCursor = &last
	}

	// Check prekey count
	if s.keysCounter != nil {
		count, err := s.keysCounter.CountUnusedPrekeys(ctx, deviceID)
		if err == nil && count < 20 {
			resp.ReplenishPrekeys = true
		}
	}

	return resp, nil
}

func scanMessages(rows interface{ Next() bool; Scan(dest ...any) error; Err() error }) ([]models.Message, error) {
	var messages []models.Message
	for rows.Next() {
		var msg models.Message
		if err := rows.Scan(&msg.ID, &msg.ConversationID, &msg.SenderID, &msg.RecipientID,
			&msg.SenderDeviceID, &msg.Ciphertext, &msg.MessageType, &msg.Timestamp, &msg.ServerTimestamp); err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}
	return messages, rows.Err()
}
