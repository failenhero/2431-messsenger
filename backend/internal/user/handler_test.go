package user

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
	"github.com/2431-messenger/backend/pkg/middleware"
	appjwt "github.com/2431-messenger/backend/pkg/jwt"
)

const testJWTSecret = "test-secret"

type mockRepository struct {
	users map[uuid.UUID]*models.User
}

func newMockRepo() *mockRepository {
	return &mockRepository{users: make(map[uuid.UUID]*models.User)}
}

func (m *mockRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	user, ok := m.users[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (m *mockRepository) UpdateDisplayName(ctx context.Context, id uuid.UUID, name string) error {
	user, ok := m.users[id]
	if !ok {
		return ErrUserNotFound
	}
	user.DisplayName = &name
	return nil
}

func (m *mockRepository) SearchByEmail(ctx context.Context, email string) (*models.PublicUser, error) {
	for _, u := range m.users {
		if u.Email == email {
			return &models.PublicUser{ID: u.ID, DisplayName: u.DisplayName}, nil
		}
	}
	return nil, nil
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

func setupRouter(handler *Handler) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Auth(testJWTSecret))
	r.Get("/api/v1/users/me", handler.GetMe)
	r.Patch("/api/v1/users/me", handler.UpdateMe)
	r.Get("/api/v1/users/search", handler.SearchByEmail)
	r.Get("/api/v1/users/{id}", handler.GetByID)
	return r
}

func TestGetMe_Success(t *testing.T) {
	repo := newMockRepo()
	userID := uuid.New()
	deviceID := uuid.New()
	name := "Alice"
	repo.users[userID] = &models.User{ID: userID, Email: "alice@test.com", DisplayName: &name}

	handler := NewHandler(repo)
	router := setupRouter(handler)

	req := authedRequest("GET", "/api/v1/users/me", nil, userID, deviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "alice@test.com")
}

func TestUpdateMe_Success(t *testing.T) {
	repo := newMockRepo()
	userID := uuid.New()
	deviceID := uuid.New()
	repo.users[userID] = &models.User{ID: userID, Email: "alice@test.com"}

	handler := NewHandler(repo)
	router := setupRouter(handler)

	body, _ := json.Marshal(updateMeRequest{DisplayName: "Alice"})
	req := authedRequest("PATCH", "/api/v1/users/me", body, userID, deviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "Alice")
}

func TestGetUser_Success(t *testing.T) {
	repo := newMockRepo()
	targetID := uuid.New()
	name := "Bob"
	repo.users[targetID] = &models.User{ID: targetID, Email: "bob@test.com", DisplayName: &name}

	handler := NewHandler(repo)
	router := setupRouter(handler)

	callerID := uuid.New()
	callerDeviceID := uuid.New()
	req := authedRequest("GET", "/api/v1/users/"+targetID.String(), nil, callerID, callerDeviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "Bob")
}

func TestGetUser_NotFound(t *testing.T) {
	repo := newMockRepo()
	handler := NewHandler(repo)
	router := setupRouter(handler)

	callerID := uuid.New()
	callerDeviceID := uuid.New()
	req := authedRequest("GET", "/api/v1/users/"+uuid.New().String(), nil, callerID, callerDeviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestSearchByEmail_Found(t *testing.T) {
	repo := newMockRepo()
	targetID := uuid.New()
	name := "Alice"
	repo.users[targetID] = &models.User{ID: targetID, Email: "alice@example.com", DisplayName: &name}

	handler := NewHandler(repo)
	router := setupRouter(handler)

	callerID := uuid.New()
	callerDeviceID := uuid.New()
	req := authedRequest("GET", "/api/v1/users/search?email=alice@example.com", nil, callerID, callerDeviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "Alice")
}

func TestSearchByEmail_NotFound(t *testing.T) {
	repo := newMockRepo()
	handler := NewHandler(repo)
	router := setupRouter(handler)

	callerID := uuid.New()
	callerDeviceID := uuid.New()
	req := authedRequest("GET", "/api/v1/users/search?email=nobody@example.com", nil, callerID, callerDeviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), "[]")
}
