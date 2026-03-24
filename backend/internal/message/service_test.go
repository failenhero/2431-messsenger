package message

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/2431-messenger/backend/internal/conversation"
	"github.com/2431-messenger/backend/internal/models"
)

// Mock repositories
type mockMessageRepo struct {
	messages   map[uuid.UUID]*models.Message
	deliveries map[uuid.UUID][]models.MessageDelivery
}

func newMockMessageRepo() *mockMessageRepo {
	return &mockMessageRepo{
		messages:   make(map[uuid.UUID]*models.Message),
		deliveries: make(map[uuid.UUID][]models.MessageDelivery),
	}
}

func (m *mockMessageRepo) Create(ctx context.Context, msg *models.Message) error {
	m.messages[msg.ID] = msg
	return nil
}

func (m *mockMessageRepo) CreateDelivery(ctx context.Context, messageID, deviceID uuid.UUID) error {
	m.deliveries[messageID] = append(m.deliveries[messageID], models.MessageDelivery{
		MessageID: messageID,
		DeviceID:  deviceID,
		Status:    0,
	})
	return nil
}

func (m *mockMessageRepo) UpdateDeliveryStatus(ctx context.Context, messageID, deviceID uuid.UUID, status int16) error {
	return nil
}

func (m *mockMessageRepo) GetPendingForDevice(ctx context.Context, deviceID uuid.UUID) ([]models.Message, error) {
	return nil, nil
}

type mockDeviceRepo struct {
	devices map[uuid.UUID]*models.Device // userID -> device
}

func newMockDeviceRepo() *mockDeviceRepo {
	return &mockDeviceRepo{devices: make(map[uuid.UUID]*models.Device)}
}

func (m *mockDeviceRepo) GetByUserID(ctx context.Context, userID uuid.UUID) (*models.Device, error) {
	d, ok := m.devices[userID]
	if !ok {
		return nil, assert.AnError
	}
	return d, nil
}

func (m *mockDeviceRepo) Create(ctx context.Context, userID uuid.UUID, platform string) (*models.Device, error) {
	return nil, nil
}
func (m *mockDeviceRepo) Delete(ctx context.Context, deviceID uuid.UUID) error { return nil }
func (m *mockDeviceRepo) GetByID(ctx context.Context, deviceID uuid.UUID) (*models.Device, error) {
	return nil, nil
}
func (m *mockDeviceRepo) UpdatePushToken(ctx context.Context, deviceID uuid.UUID, token string) error {
	return nil
}

type mockConvRepo struct {
	conversations map[string]*models.Conversation // "userA:userB" -> conversation
}

func newMockConvRepo() *mockConvRepo {
	return &mockConvRepo{conversations: make(map[string]*models.Conversation)}
}

func (m *mockConvRepo) FindDirectConversation(ctx context.Context, userA, userB uuid.UUID) (*models.Conversation, error) {
	key1 := userA.String() + ":" + userB.String()
	key2 := userB.String() + ":" + userA.String()
	if c, ok := m.conversations[key1]; ok {
		return c, nil
	}
	if c, ok := m.conversations[key2]; ok {
		return c, nil
	}
	return nil, conversation.ErrConversationNotFound
}

func (m *mockConvRepo) Create(ctx context.Context, convType int16, memberIDs []uuid.UUID) (*models.Conversation, error) {
	conv := &models.Conversation{ID: uuid.New(), Type: convType}
	if len(memberIDs) == 2 {
		key := memberIDs[0].String() + ":" + memberIDs[1].String()
		m.conversations[key] = conv
	}
	return conv, nil
}

func (m *mockConvRepo) ListByUserID(ctx context.Context, userID uuid.UUID) ([]models.ConversationWithLastMessage, error) {
	return nil, nil
}

func TestIngestMessage_Success(t *testing.T) {
	msgRepo := newMockMessageRepo()
	deviceRepo := newMockDeviceRepo()
	convRepo := newMockConvRepo()

	senderID := uuid.New()
	senderDeviceID := uuid.New()
	recipientID := uuid.New()
	recipientDeviceID := uuid.New()

	deviceRepo.devices[recipientID] = &models.Device{ID: recipientDeviceID, UserID: recipientID}

	// Pre-create conversation
	conv := &models.Conversation{ID: uuid.New(), Type: 1}
	convRepo.conversations[senderID.String()+":"+recipientID.String()] = conv

	svc := &Service{
		repo:       msgRepo,
		deviceRepo: deviceRepo,
		convRepo:   convRepo,
		hub:        nil,
		publisher:  nil,
	}

	result, err := svc.Ingest(context.Background(), senderID, senderDeviceID, recipientID,
		[]byte("ciphertext"), 1, time.Now())

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, result.MessageID)
	assert.Len(t, msgRepo.messages, 1)
}

func TestIngestMessage_RecipientNotFound(t *testing.T) {
	msgRepo := newMockMessageRepo()
	deviceRepo := newMockDeviceRepo()
	convRepo := newMockConvRepo()

	svc := &Service{
		repo:       msgRepo,
		deviceRepo: deviceRepo,
		convRepo:   convRepo,
		hub:        nil,
		publisher:  nil,
	}

	_, err := svc.Ingest(context.Background(), uuid.New(), uuid.New(), uuid.New(),
		[]byte("ciphertext"), 1, time.Now())

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidRecipient, err)
}

func TestIngestMessage_AutoCreatesConversation(t *testing.T) {
	msgRepo := newMockMessageRepo()
	deviceRepo := newMockDeviceRepo()
	convRepo := newMockConvRepo()

	senderID := uuid.New()
	senderDeviceID := uuid.New()
	recipientID := uuid.New()
	recipientDeviceID := uuid.New()

	deviceRepo.devices[recipientID] = &models.Device{ID: recipientDeviceID, UserID: recipientID}

	// No pre-existing conversation

	svc := &Service{
		repo:       msgRepo,
		deviceRepo: deviceRepo,
		convRepo:   convRepo,
		hub:        nil,
		publisher:  nil,
	}

	result, err := svc.Ingest(context.Background(), senderID, senderDeviceID, recipientID,
		[]byte("ciphertext"), 1, time.Now())

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, result.MessageID)
	assert.Len(t, convRepo.conversations, 1)
}
