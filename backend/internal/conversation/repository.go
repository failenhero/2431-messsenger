package conversation

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/2431-messenger/backend/internal/models"
)

var ErrConversationNotFound = errors.New("conversation not found")

type Repository interface {
	FindDirectConversation(ctx context.Context, userA, userB uuid.UUID) (*models.Conversation, error)
	Create(ctx context.Context, convType int16, memberIDs []uuid.UUID) (*models.Conversation, error)
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]models.ConversationWithLastMessage, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) FindDirectConversation(ctx context.Context, userA, userB uuid.UUID) (*models.Conversation, error) {
	conv := &models.Conversation{}
	err := r.pool.QueryRow(ctx,
		`SELECT c.id, c.type, c.created_at, c.updated_at
		 FROM conversations c
		 JOIN conversation_members cm1 ON cm1.conversation_id = c.id AND cm1.user_id = $1
		 JOIN conversation_members cm2 ON cm2.conversation_id = c.id AND cm2.user_id = $2
		 WHERE c.type = 1`,
		userA, userB,
	).Scan(&conv.ID, &conv.Type, &conv.CreatedAt, &conv.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrConversationNotFound
		}
		return nil, err
	}
	return conv, nil
}

func (r *PostgresRepository) Create(ctx context.Context, convType int16, memberIDs []uuid.UUID) (*models.Conversation, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	conv := &models.Conversation{}
	err = tx.QueryRow(ctx,
		`INSERT INTO conversations (type) VALUES ($1) RETURNING id, type, created_at, updated_at`,
		convType,
	).Scan(&conv.ID, &conv.Type, &conv.CreatedAt, &conv.UpdatedAt)
	if err != nil {
		return nil, err
	}

	for _, memberID := range memberIDs {
		_, err = tx.Exec(ctx,
			`INSERT INTO conversation_members (conversation_id, user_id) VALUES ($1, $2)`,
			conv.ID, memberID,
		)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return conv, nil
}

func (r *PostgresRepository) ListByUserID(ctx context.Context, userID uuid.UUID) ([]models.ConversationWithLastMessage, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT c.id, c.type, c.created_at, c.updated_at,
		        m.id, m.conversation_id, m.sender_id, m.recipient_id, m.sender_device_id,
		        m.ciphertext, m.message_type, m.timestamp, m.server_timestamp
		 FROM conversations c
		 JOIN conversation_members cm ON cm.conversation_id = c.id AND cm.user_id = $1
		 LEFT JOIN LATERAL (
		     SELECT * FROM messages WHERE conversation_id = c.id ORDER BY server_timestamp DESC LIMIT 1
		 ) m ON true
		 ORDER BY COALESCE(m.server_timestamp, c.created_at) DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.ConversationWithLastMessage
	for rows.Next() {
		var cwm models.ConversationWithLastMessage
		var msgID *uuid.UUID
		var msgConvID, msgSenderID, msgRecipientID, msgSenderDeviceID *uuid.UUID
		var msgCiphertext []byte
		var msgType *int16
		var msgTimestamp, msgServerTimestamp *time.Time

		err := rows.Scan(
			&cwm.ID, &cwm.Type, &cwm.CreatedAt, &cwm.UpdatedAt,
			&msgID, &msgConvID, &msgSenderID, &msgRecipientID, &msgSenderDeviceID,
			&msgCiphertext, &msgType, &msgTimestamp, &msgServerTimestamp,
		)
		if err != nil {
			return nil, err
		}

		if msgID != nil {
			cwm.LastMessage = &models.Message{
				ID:              *msgID,
				ConversationID:  *msgConvID,
				SenderID:        *msgSenderID,
				RecipientID:     *msgRecipientID,
				SenderDeviceID:  *msgSenderDeviceID,
				Ciphertext:      msgCiphertext,
				MessageType:     *msgType,
				Timestamp:       *msgTimestamp,
				ServerTimestamp: *msgServerTimestamp,
			}
		}

		results = append(results, cwm)
	}

	return results, rows.Err()
}
