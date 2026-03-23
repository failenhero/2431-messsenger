package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/2431-messenger/backend/internal/models"
)

const testJWTSecret = "test-secret-key"

type mockRepository struct {
	users   map[string]*models.User
	devices map[uuid.UUID]*models.Device
}

func newMockRepo() *mockRepository {
	return &mockRepository{
		users:   make(map[string]*models.User),
		devices: make(map[uuid.UUID]*models.Device),
	}
}

func (m *mockRepository) CreateUser(ctx context.Context, email, passwordHash string) (*models.User, error) {
	if _, exists := m.users[email]; exists {
		return nil, ErrDuplicateEmail
	}
	user := &models.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: passwordHash,
	}
	m.users[email] = user
	return user, nil
}

func (m *mockRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	user, ok := m.users[email]
	if !ok {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (m *mockRepository) CreateDevice(ctx context.Context, userID uuid.UUID, platform string) (*models.Device, error) {
	device := &models.Device{
		ID:       uuid.New(),
		UserID:   userID,
		Platform: platform,
	}
	m.devices[userID] = device
	return device, nil
}

func (m *mockRepository) GetDeviceByUserID(ctx context.Context, userID uuid.UUID) (*models.Device, error) {
	device, ok := m.devices[userID]
	if !ok {
		return nil, ErrDeviceNotFound
	}
	return device, nil
}

func (m *mockRepository) UpdateDeviceAuthToken(ctx context.Context, deviceID uuid.UUID, tokenHash string) error {
	return nil
}

func (m *mockRepository) ClearDeviceAuthToken(ctx context.Context, deviceID uuid.UUID) error {
	return nil
}

func setupHandler() (*Handler, *mockRepository) {
	repo := newMockRepo()
	svc := NewService(repo, testJWTSecret)
	handler := NewHandler(svc)
	return handler, repo
}

func TestRegister_Success(t *testing.T) {
	handler, _ := setupHandler()

	body, _ := json.Marshal(registerRequest{
		Email:    "test@example.com",
		Password: "password123",
		Platform: "android",
	})

	req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.Register(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)

	var resp map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Contains(t, string(resp["data"]), "access_token")
	assert.Contains(t, string(resp["data"]), "refresh_token")
}

func TestRegister_DuplicateEmail(t *testing.T) {
	handler, _ := setupHandler()

	body, _ := json.Marshal(registerRequest{
		Email:    "test@example.com",
		Password: "password123",
		Platform: "android",
	})

	// First registration
	req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.Register(rec, req)
	assert.Equal(t, http.StatusCreated, rec.Code)

	// Duplicate
	body2, _ := json.Marshal(registerRequest{
		Email:    "test@example.com",
		Password: "password456",
		Platform: "ios",
	})
	req2 := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(body2))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	handler.Register(rec2, req2)

	assert.Equal(t, http.StatusConflict, rec2.Code)
}

func TestRegister_InvalidInput(t *testing.T) {
	handler, _ := setupHandler()

	body, _ := json.Marshal(registerRequest{Email: "", Password: "password123", Platform: "android"})
	req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.Register(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestRegister_WeakPassword(t *testing.T) {
	handler, _ := setupHandler()

	body, _ := json.Marshal(registerRequest{Email: "test@example.com", Password: "short", Platform: "android"})
	req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.Register(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestLogin_Success(t *testing.T) {
	handler, _ := setupHandler()

	// Register first
	body, _ := json.Marshal(registerRequest{Email: "test@example.com", Password: "password123", Platform: "android"})
	req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.Register(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)

	// Login
	loginBody, _ := json.Marshal(loginRequest{Email: "test@example.com", Password: "password123", Platform: "android"})
	loginReq := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	handler.Login(loginRec, loginReq)

	assert.Equal(t, http.StatusOK, loginRec.Code)
	assert.Contains(t, loginRec.Body.String(), "access_token")
}

func TestLogin_WrongPassword(t *testing.T) {
	handler, _ := setupHandler()

	// Register first
	body, _ := json.Marshal(registerRequest{Email: "test@example.com", Password: "password123", Platform: "android"})
	req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.Register(rec, req)

	// Login with wrong password
	loginBody, _ := json.Marshal(loginRequest{Email: "test@example.com", Password: "wrongpassword", Platform: "android"})
	loginReq := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	handler.Login(loginRec, loginReq)

	assert.Equal(t, http.StatusUnauthorized, loginRec.Code)
}

func TestLogin_UserNotFound(t *testing.T) {
	handler, _ := setupHandler()

	body, _ := json.Marshal(loginRequest{Email: "nonexistent@example.com", Password: "password123", Platform: "android"})
	req := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.Login(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestRefresh_Success(t *testing.T) {
	handler, _ := setupHandler()

	// Register to get tokens
	body, _ := json.Marshal(registerRequest{Email: "test@example.com", Password: "password123", Platform: "android"})
	req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.Register(rec, req)

	var regResp map[string]map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &regResp)
	refreshToken := regResp["data"]["refresh_token"].(string)

	// Refresh
	refreshBody, _ := json.Marshal(refreshRequest{RefreshToken: refreshToken})
	refreshReq := httptest.NewRequest("POST", "/api/v1/auth/refresh", bytes.NewReader(refreshBody))
	refreshReq.Header.Set("Content-Type", "application/json")
	refreshRec := httptest.NewRecorder()
	handler.Refresh(refreshRec, refreshReq)

	assert.Equal(t, http.StatusOK, refreshRec.Code)
	assert.Contains(t, refreshRec.Body.String(), "access_token")
}

func TestRefresh_ExpiredToken(t *testing.T) {
	handler, _ := setupHandler()

	body, _ := json.Marshal(refreshRequest{RefreshToken: "invalid-token"})
	req := httptest.NewRequest("POST", "/api/v1/auth/refresh", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.Refresh(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}
