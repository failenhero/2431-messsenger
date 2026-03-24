package keys

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/2431-messenger/backend/internal/models"
)

var ErrKeysNotFound = errors.New("identity keys not found")

type Repository interface {
	UpsertIdentityKeys(ctx context.Context, deviceID uuid.UUID, keys *models.IdentityKeys) error
	GetIdentityKeys(ctx context.Context, deviceID uuid.UUID) (*models.IdentityKeys, error)
	GetIdentityKeysByUserID(ctx context.Context, userID uuid.UUID) (*models.IdentityKeys, uuid.UUID, error)
	InsertPrekeys(ctx context.Context, deviceID uuid.UUID, prekeys []models.Prekey) error
	ConsumeOnePrekey(ctx context.Context, deviceID uuid.UUID) (*models.Prekey, error)
	CountUnusedPrekeys(ctx context.Context, deviceID uuid.UUID) (int, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) UpsertIdentityKeys(ctx context.Context, deviceID uuid.UUID, keys *models.IdentityKeys) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO identity_keys (device_id, identity_key, signed_prekey, signed_prekey_sig, signed_prekey_id)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (device_id) DO UPDATE SET
		   identity_key = EXCLUDED.identity_key,
		   signed_prekey = EXCLUDED.signed_prekey,
		   signed_prekey_sig = EXCLUDED.signed_prekey_sig,
		   signed_prekey_id = EXCLUDED.signed_prekey_id,
		   updated_at = NOW()`,
		deviceID, keys.IdentityKey, keys.SignedPrekey, keys.SignedPrekeySig, keys.SignedPrekeyID,
	)
	return err
}

func (r *PostgresRepository) GetIdentityKeys(ctx context.Context, deviceID uuid.UUID) (*models.IdentityKeys, error) {
	keys := &models.IdentityKeys{}
	err := r.pool.QueryRow(ctx,
		`SELECT device_id, identity_key, signed_prekey, signed_prekey_sig, signed_prekey_id, updated_at
		 FROM identity_keys WHERE device_id = $1`, deviceID,
	).Scan(&keys.DeviceID, &keys.IdentityKey, &keys.SignedPrekey, &keys.SignedPrekeySig, &keys.SignedPrekeyID, &keys.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrKeysNotFound
		}
		return nil, err
	}
	return keys, nil
}

func (r *PostgresRepository) GetIdentityKeysByUserID(ctx context.Context, userID uuid.UUID) (*models.IdentityKeys, uuid.UUID, error) {
	keys := &models.IdentityKeys{}
	var deviceID uuid.UUID
	err := r.pool.QueryRow(ctx,
		`SELECT ik.device_id, ik.identity_key, ik.signed_prekey, ik.signed_prekey_sig, ik.signed_prekey_id, ik.updated_at
		 FROM identity_keys ik
		 JOIN devices d ON d.id = ik.device_id
		 WHERE d.user_id = $1
		 ORDER BY d.created_at DESC LIMIT 1`, userID,
	).Scan(&keys.DeviceID, &keys.IdentityKey, &keys.SignedPrekey, &keys.SignedPrekeySig, &keys.SignedPrekeyID, &keys.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, uuid.Nil, ErrKeysNotFound
		}
		return nil, uuid.Nil, err
	}
	deviceID = keys.DeviceID
	return keys, deviceID, nil
}

func (r *PostgresRepository) InsertPrekeys(ctx context.Context, deviceID uuid.UUID, prekeys []models.Prekey) error {
	for _, pk := range prekeys {
		_, err := r.pool.Exec(ctx,
			`INSERT INTO prekeys (device_id, prekey_id, public_key) VALUES ($1, $2, $3)
			 ON CONFLICT (device_id, prekey_id) DO NOTHING`,
			deviceID, pk.PrekeyID, pk.PublicKey,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *PostgresRepository) ConsumeOnePrekey(ctx context.Context, deviceID uuid.UUID) (*models.Prekey, error) {
	pk := &models.Prekey{}
	err := r.pool.QueryRow(ctx,
		`UPDATE prekeys SET used = true, consumed_at = NOW()
		 WHERE id = (SELECT id FROM prekeys WHERE device_id = $1 AND used = false ORDER BY prekey_id LIMIT 1)
		 RETURNING id, device_id, prekey_id, public_key, used, consumed_at`,
		deviceID,
	).Scan(&pk.ID, &pk.DeviceID, &pk.PrekeyID, &pk.PublicKey, &pk.Used, &pk.ConsumedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // No prekeys available
		}
		return nil, err
	}
	return pk, nil
}

func (r *PostgresRepository) CountUnusedPrekeys(ctx context.Context, deviceID uuid.UUID) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM prekeys WHERE device_id = $1 AND used = false`, deviceID,
	).Scan(&count)
	return count, err
}
