package attachment

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"

	"github.com/2431-messenger/backend/internal/models"
)

const (
	bucketName    = "attachments"
	presignExpiry = 15 * time.Minute
)

var ErrAttachmentNotFound = errors.New("attachment not found")

type Service struct {
	minio *minio.Client
	pool  *pgxpool.Pool
}

func NewService(minioClient *minio.Client, pool *pgxpool.Pool) *Service {
	return &Service{minio: minioClient, pool: pool}
}

func (s *Service) EnsureBucket(ctx context.Context) error {
	exists, err := s.minio.BucketExists(ctx, bucketName)
	if err != nil {
		return fmt.Errorf("check bucket: %w", err)
	}
	if !exists {
		if err := s.minio.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{}); err != nil {
			return fmt.Errorf("create bucket: %w", err)
		}
	}
	return nil
}

func (s *Service) GenerateUploadURL(ctx context.Context) (uuid.UUID, string, error) {
	attachmentID := uuid.New()
	storageKey := fmt.Sprintf("attachments/%s", attachmentID.String())

	_, err := s.pool.Exec(ctx,
		`INSERT INTO attachments (id, storage_key) VALUES ($1, $2)`,
		attachmentID, storageKey,
	)
	if err != nil {
		return uuid.Nil, "", fmt.Errorf("create attachment row: %w", err)
	}

	presignedURL, err := s.minio.PresignedPutObject(ctx, bucketName, attachmentID.String(), presignExpiry)
	if err != nil {
		return uuid.Nil, "", fmt.Errorf("generate presigned URL: %w", err)
	}

	return attachmentID, presignedURL.String(), nil
}

func (s *Service) GenerateDownloadURL(ctx context.Context, attachmentID uuid.UUID) (string, error) {
	var storageKey string
	err := s.pool.QueryRow(ctx,
		`SELECT storage_key FROM attachments WHERE id = $1`, attachmentID,
	).Scan(&storageKey)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrAttachmentNotFound
		}
		return "", fmt.Errorf("query attachment: %w", err)
	}

	reqParams := make(url.Values)
	presignedURL, err := s.minio.PresignedGetObject(ctx, bucketName, attachmentID.String(), presignExpiry, reqParams)
	if err != nil {
		return "", fmt.Errorf("generate presigned URL: %w", err)
	}

	return presignedURL.String(), nil
}

func (s *Service) GetByID(ctx context.Context, attachmentID uuid.UUID) (*models.Attachment, error) {
	att := &models.Attachment{}
	err := s.pool.QueryRow(ctx,
		`SELECT id, message_id, storage_key, encrypted_size, content_type, created_at FROM attachments WHERE id = $1`,
		attachmentID,
	).Scan(&att.ID, &att.MessageID, &att.StorageKey, &att.EncryptedSize, &att.ContentType, &att.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAttachmentNotFound
		}
		return nil, err
	}
	return att, nil
}
