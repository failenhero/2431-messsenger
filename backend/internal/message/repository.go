package message

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/2431-messenger/backend/internal/models"
)

var ErrMessageNotFound = errors.New("message not found")

type Repository interface {
	Create(ctx context.Context, msg *models.Message) error
	CreateDelivery(ctx context.Context, messageID, deviceID uuid.UUID) error
	UpdateDeliveryStatus(ctx context.Context, messageID, deviceID uuid.UUID, status int16) error
	GetPendingForDevice(ctx context.Context, deviceID uuid.UUID) ([]models.Message, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, msg *models.Message) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO messages (id, conversation_id, sender_id, recipient_id, sender_device_id, ciphertext, message_type, timestamp)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		msg.ID, msg.ConversationID, msg.SenderID, msg.RecipientID, msg.SenderDeviceID, msg.Ciphertext, msg.MessageType, msg.Timestamp,
	)
	return err
}

func (r *PostgresRepository) CreateDelivery(ctx context.Context, messageID, deviceID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO message_deliveries (message_id, device_id, status) VALUES ($1, $2, 0)`,
		messageID, deviceID,
	)
	return err
}

func (r *PostgresRepository) UpdateDeliveryStatus(ctx context.Context, messageID, deviceID uuid.UUID, status int16) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE message_deliveries SET status = $1, delivered_at = NOW() WHERE message_id = $2 AND device_id = $3`,
		status, messageID, deviceID,
	)
	return err
}

func (r *PostgresRepository) GetPendingForDevice(ctx context.Context, deviceID uuid.UUID) ([]models.Message, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT m.id, m.conversation_id, m.sender_id, m.recipient_id, m.sender_device_id,
		        m.ciphertext, m.message_type, m.timestamp, m.server_timestamp
		 FROM messages m
		 JOIN message_deliveries md ON md.message_id = m.id
		 WHERE md.device_id = $1 AND md.status = 0
		 ORDER BY m.server_timestamp ASC`,
		deviceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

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
