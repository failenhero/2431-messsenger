package message

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	appjwt "github.com/2431-messenger/backend/pkg/jwt"
	"github.com/2431-messenger/backend/pkg/middleware"

	"github.com/2431-messenger/backend/internal/models"
)

const testJWTSecret = "test-secret"

func setupHTTPRouter(handler *Handler) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Auth(testJWTSecret))
	r.Post("/messaging/v1/messages", handler.SendHTTP)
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

func TestSendMessage_HTTP_Success(t *testing.T) {
	msgRepo := newMockMessageRepo()
	deviceRepo := newMockDeviceRepo()
	convRepo := newMockConvRepo()

	senderID := uuid.New()
	senderDeviceID := uuid.New()
	recipientID := uuid.New()
	recipientDeviceID := uuid.New()

	deviceRepo.devices[recipientID] = &models.Device{ID: recipientDeviceID, UserID: recipientID}
	conv := &models.Conversation{ID: uuid.New(), Type: 1}
	convRepo.conversations[senderID.String()+":"+recipientID.String()] = conv

	svc := &Service{repo: msgRepo, deviceRepo: deviceRepo, convRepo: convRepo}
	handler := NewHandler(svc)
	router := setupHTTPRouter(handler)

	body, _ := json.Marshal(sendMessageRequest{
		RecipientID: recipientID,
		Ciphertext:  []byte("encrypted-data"),
		MessageType: 1,
		Timestamp:   time.Now(),
	})

	req := authedRequest("POST", "/messaging/v1/messages", body, senderID, senderDeviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Contains(t, rec.Body.String(), "message_id")
}

func TestSendMessage_HTTP_Unauthorized(t *testing.T) {
	handler := NewHandler(nil)
	router := setupHTTPRouter(handler)

	req := httptest.NewRequest("POST", "/messaging/v1/messages", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestSendMessage_HTTP_InvalidBody(t *testing.T) {
	svc := &Service{repo: newMockMessageRepo(), deviceRepo: newMockDeviceRepo(), convRepo: newMockConvRepo()}
	handler := NewHandler(svc)
	router := setupHTTPRouter(handler)

	body, _ := json.Marshal(sendMessageRequest{})
	req := authedRequest("POST", "/messaging/v1/messages", body, uuid.New(), uuid.New())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
