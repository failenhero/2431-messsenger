package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/2431-messenger/backend/internal/models"
)

var ErrUserNotFound = errors.New("user not found")
var ErrDeviceNotFound = errors.New("device not found")
var ErrDuplicateEmail = errors.New("email already exists")

type Repository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	CreateDevice(ctx context.Context, userID uuid.UUID, platform string) (*models.Device, error)
	GetDeviceByUserID(ctx context.Context, userID uuid.UUID) (*models.Device, error)
	UpdateDeviceAuthToken(ctx context.Context, deviceID uuid.UUID, tokenHash string) error
	ClearDeviceAuthToken(ctx context.Context, deviceID uuid.UUID) error
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) CreateUser(ctx context.Context, email, passwordHash string) (*models.User, error) {
	user := &models.User{}
	err := r.pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash) VALUES ($1, $2)
		 RETURNING id, email, password_hash, display_name, created_at, updated_at`,
		email, passwordHash,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.DisplayName, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if isDuplicateKeyError(err) {
			return nil, ErrDuplicateEmail
		}
		return nil, err
	}
	return user, nil
}

func (r *PostgresRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	user := &models.User{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, email, password_hash, display_name, created_at, updated_at FROM users WHERE email = $1`,
		email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.DisplayName, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

func (r *PostgresRepository) CreateDevice(ctx context.Context, userID uuid.UUID, platform string) (*models.Device, error) {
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

func (r *PostgresRepository) GetDeviceByUserID(ctx context.Context, userID uuid.UUID) (*models.Device, error) {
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

func (r *PostgresRepository) UpdateDeviceAuthToken(ctx context.Context, deviceID uuid.UUID, tokenHash string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE devices SET auth_token_hash = $1, last_seen_at = NOW() WHERE id = $2`,
		tokenHash, deviceID,
	)
	return err
}

func (r *PostgresRepository) ClearDeviceAuthToken(ctx context.Context, deviceID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE devices SET auth_token_hash = NULL WHERE id = $1`,
		deviceID,
	)
	return err
}

func isDuplicateKeyError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "duplicate key")
}
