package conversation

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/2431-messenger/backend/internal/models"
	appjwt "github.com/2431-messenger/backend/pkg/jwt"
	"github.com/2431-messenger/backend/pkg/middleware"
)

const testJWTSecret = "test-secret"

type mockRepository struct {
	conversations map[uuid.UUID]*models.Conversation
	members       map[uuid.UUID][]uuid.UUID // conversationID -> userIDs
}

func newMockRepo() *mockRepository {
	return &mockRepository{
		conversations: make(map[uuid.UUID]*models.Conversation),
		members:       make(map[uuid.UUID][]uuid.UUID),
	}
}

func (m *mockRepository) FindDirectConversation(ctx context.Context, userA, userB uuid.UUID) (*models.Conversation, error) {
	for id, members := range m.members {
		hasA, hasB := false, false
		for _, uid := range members {
			if uid == userA {
				hasA = true
			}
			if uid == userB {
				hasB = true
			}
		}
		if hasA && hasB {
			return m.conversations[id], nil
		}
	}
	return nil, ErrConversationNotFound
}

func (m *mockRepository) Create(ctx context.Context, convType int16, memberIDs []uuid.UUID) (*models.Conversation, error) {
	conv := &models.Conversation{ID: uuid.New(), Type: convType}
	m.conversations[conv.ID] = conv
	m.members[conv.ID] = memberIDs
	return conv, nil
}

func (m *mockRepository) ListByUserID(ctx context.Context, userID uuid.UUID) ([]models.ConversationWithLastMessage, error) {
	var results []models.ConversationWithLastMessage
	for id, members := range m.members {
		for _, uid := range members {
			if uid == userID {
				conv := m.conversations[id]
				results = append(results, models.ConversationWithLastMessage{Conversation: *conv})
				break
			}
		}
	}
	return results, nil
}

func setupRouter(handler *Handler) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Auth(testJWTSecret))
	r.Post("/api/v1/conversations", handler.Create)
	r.Get("/api/v1/conversations", handler.List)
	return r
}

func authedRequest(method, url string, body []byte, userID, deviceID uuid.UUID) *http.Request {
	var req *http.Request
	if body != nil {
		req = httptest.NewRequest(method, url, bytes.NewReader(body))
	} else {
		req = httptest.NewRequest(method, url, nil)
	}
	req.Header.Set("Content-Type", "application/json")
	token, _ := appjwt.CreateAccessToken(testJWTSecret, userID, deviceID)
	req.Header.Set("Authorization", "Bearer "+token)
	return req
}

func TestCreateConversation_Success(t *testing.T) {
	repo := newMockRepo()
	handler := NewHandler(repo)
	router := setupRouter(handler)

	userID := uuid.New()
	deviceID := uuid.New()
	otherID := uuid.New()

	body, _ := json.Marshal(createConversationRequest{ParticipantID: otherID})
	req := authedRequest("POST", "/api/v1/conversations", body, userID, deviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
}

func TestCreateConversation_AlreadyExists(t *testing.T) {
	repo := newMockRepo()
	handler := NewHandler(repo)
	router := setupRouter(handler)

	userID := uuid.New()
	deviceID := uuid.New()
	otherID := uuid.New()

	// Create first
	body, _ := json.Marshal(createConversationRequest{ParticipantID: otherID})
	req := authedRequest("POST", "/api/v1/conversations", body, userID, deviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)

	// Create again — should return existing
	req2 := authedRequest("POST", "/api/v1/conversations", body, userID, deviceID)
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)
	assert.Equal(t, http.StatusOK, rec2.Code)
}

func TestCreateConversation_SelfChat(t *testing.T) {
	repo := newMockRepo()
	handler := NewHandler(repo)
	router := setupRouter(handler)

	userID := uuid.New()
	deviceID := uuid.New()

	body, _ := json.Marshal(createConversationRequest{ParticipantID: userID})
	req := authedRequest("POST", "/api/v1/conversations", body, userID, deviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestListConversations_Success(t *testing.T) {
	repo := newMockRepo()
	handler := NewHandler(repo)
	router := setupRouter(handler)

	userID := uuid.New()
	deviceID := uuid.New()
	otherID := uuid.New()

	// Create a conversation first
	body, _ := json.Marshal(createConversationRequest{ParticipantID: otherID})
	req := authedRequest("POST", "/api/v1/conversations", body, userID, deviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	// List
	listReq := authedRequest("GET", "/api/v1/conversations", nil, userID, deviceID)
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, listReq)

	assert.Equal(t, http.StatusOK, listRec.Code)
}

func TestListConversations_Empty(t *testing.T) {
	repo := newMockRepo()
	handler := NewHandler(repo)
	router := setupRouter(handler)

	userID := uuid.New()
	deviceID := uuid.New()

	req := authedRequest("GET", "/api/v1/conversations", nil, userID, deviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "[]")
}
