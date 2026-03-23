package device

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

	"github.com/2431-messenger/backend/internal/models"
	appjwt "github.com/2431-messenger/backend/pkg/jwt"
	"github.com/2431-messenger/backend/pkg/middleware"
)

const testJWTSecret = "test-secret"

type mockRepository struct {
	devices map[uuid.UUID]*models.Device
}

func newMockRepo() *mockRepository {
	return &mockRepository{devices: make(map[uuid.UUID]*models.Device)}
}

func (m *mockRepository) Create(ctx context.Context, userID uuid.UUID, platform string) (*models.Device, error) {
	d := &models.Device{ID: uuid.New(), UserID: userID, Platform: platform}
	m.devices[d.ID] = d
	return d, nil
}

func (m *mockRepository) Delete(ctx context.Context, deviceID uuid.UUID) error {
	delete(m.devices, deviceID)
	return nil
}

func (m *mockRepository) GetByID(ctx context.Context, deviceID uuid.UUID) (*models.Device, error) {
	d, ok := m.devices[deviceID]
	if !ok {
		return nil, ErrDeviceNotFound
	}
	return d, nil
}

func (m *mockRepository) UpdatePushToken(ctx context.Context, deviceID uuid.UUID, token string) error {
	d, ok := m.devices[deviceID]
	if !ok {
		return ErrDeviceNotFound
	}
	d.PushToken = &token
	return nil
}

func (m *mockRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*models.Device, error) {
	for _, d := range m.devices {
		if d.UserID == userID {
			return d, nil
		}
	}
	return nil, ErrDeviceNotFound
}

func setupRouter(handler *Handler) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Auth(testJWTSecret))
	r.Post("/api/v1/devices", handler.Register)
	r.Delete("/api/v1/devices/{id}", handler.Delete)
	r.Put("/api/v1/devices/{id}/push-token", handler.UpdatePushToken)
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

func TestRegisterDevice_Success(t *testing.T) {
	repo := newMockRepo()
	handler := NewHandler(repo)
	router := setupRouter(handler)

	userID := uuid.New()
	deviceID := uuid.New()
	body, _ := json.Marshal(registerDeviceRequest{Platform: "android"})
	req := authedRequest("POST", "/api/v1/devices", body, userID, deviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
}

func TestDeleteDevice_Success(t *testing.T) {
	repo := newMockRepo()
	userID := uuid.New()
	authDeviceID := uuid.New()
	targetDevice := &models.Device{ID: uuid.New(), UserID: userID, Platform: "android"}
	repo.devices[targetDevice.ID] = targetDevice

	handler := NewHandler(repo)
	router := setupRouter(handler)

	req := authedRequest("DELETE", "/api/v1/devices/"+targetDevice.ID.String(), nil, userID, authDeviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestDeleteDevice_NotOwned(t *testing.T) {
	repo := newMockRepo()
	ownerID := uuid.New()
	callerID := uuid.New()
	callerDeviceID := uuid.New()
	targetDevice := &models.Device{ID: uuid.New(), UserID: ownerID, Platform: "android"}
	repo.devices[targetDevice.ID] = targetDevice

	handler := NewHandler(repo)
	router := setupRouter(handler)

	req := authedRequest("DELETE", "/api/v1/devices/"+targetDevice.ID.String(), nil, callerID, callerDeviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusForbidden, rec.Code)
}

func TestUpdatePushToken_Success(t *testing.T) {
	repo := newMockRepo()
	userID := uuid.New()
	authDeviceID := uuid.New()
	targetDevice := &models.Device{ID: uuid.New(), UserID: userID, Platform: "android"}
	repo.devices[targetDevice.ID] = targetDevice

	handler := NewHandler(repo)
	router := setupRouter(handler)

	body, _ := json.Marshal(updatePushTokenRequest{PushToken: "fcm-token-123"})
	req := authedRequest("PUT", "/api/v1/devices/"+targetDevice.ID.String()+"/push-token", body, userID, authDeviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}
