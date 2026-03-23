package device

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/2431-messenger/backend/internal/models"
)

var ErrDeviceNotFound = errors.New("device not found")

type Repository interface {
	Create(ctx context.Context, userID uuid.UUID, platform string) (*models.Device, error)
	Delete(ctx context.Context, deviceID uuid.UUID) error
	GetByID(ctx context.Context, deviceID uuid.UUID) (*models.Device, error)
	UpdatePushToken(ctx context.Context, deviceID uuid.UUID, token string) error
	GetByUserID(ctx context.Context, userID uuid.UUID) (*models.Device, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, userID uuid.UUID, platform string) (*models.Device, error) {
	device := &models.Device{}
	err := r.pool.QueryRow(ctx,
		`INSERT INTO devices (user_id, platform) VALUES ($1, $2)
		 RETURNING id, user_id, platform, push_token, auth_token_hash, created_at, last_seen_at`,
		userID, platform,
	).Scan(&device.ID, &device.UserID, &device.Platform, &device.PushToken, &device.AuthTokenHash, &device.CreatedAt, &device.LastSeenAt)
	if err != nil {
		return nil, err
	}
	return device, nil
}

func (r *PostgresRepository) Delete(ctx context.Context, deviceID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM devices WHERE id = $1`, deviceID)
	return err
}

func (r *PostgresRepository) GetByID(ctx context.Context, deviceID uuid.UUID) (*models.Device, error) {
	device := &models.Device{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, platform, push_token, auth_token_hash, created_at, last_seen_at FROM devices WHERE id = $1`,
		deviceID,
	).Scan(&device.ID, &device.UserID, &device.Platform, &device.PushToken, &device.AuthTokenHash, &device.CreatedAt, &device.LastSeenAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDeviceNotFound
		}
		return nil, err
	}
	return device, nil
}

func (r *PostgresRepository) UpdatePushToken(ctx context.Context, deviceID uuid.UUID, token string) error {
	_, err := r.pool.Exec(ctx, `UPDATE devices SET push_token = $1 WHERE id = $2`, token, deviceID)
	return err
}

func (r *PostgresRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*models.Device, error) {
	device := &models.Device{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, platform, push_token, auth_token_hash, created_at, last_seen_at
		 FROM devices WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1`,
		userID,
	).Scan(&device.ID, &device.UserID, &device.Platform, &device.PushToken, &device.AuthTokenHash, &device.CreatedAt, &device.LastSeenAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDeviceNotFound
		}
		return nil, err
	}
	return device, nil
}
