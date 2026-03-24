package sync

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/2431-messenger/backend/internal/models"
	appjwt "github.com/2431-messenger/backend/pkg/jwt"
	"github.com/2431-messenger/backend/pkg/middleware"
)

const testJWTSecret = "test-secret"

// Since the service uses pgxpool directly, we test the handler with a mock service approach
// Create a testable version by making service functionality injectable

type mockKeysCounter struct {
	count int
}

func (m *mockKeysCounter) CountUnusedPrekeys(ctx context.Context, deviceID uuid.UUID) (int, error) {
	return m.count, nil
}

func setupRouter(handler *Handler) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Auth(testJWTSecret))
	r.Get("/messaging/v1/sync", handler.Handle)
	return r
}

func authedRequest(url string, userID, deviceID uuid.UUID) *http.Request {
	req := httptest.NewRequest("GET", url, nil)
	token, _ := appjwt.CreateAccessToken(testJWTSecret, userID, deviceID)
	req.Header.Set("Authorization", "Bearer "+token)
	return req
}

func TestSync_Unauthorized(t *testing.T) {
	handler := NewHandler(nil)
	router := setupRouter(handler)

	req := httptest.NewRequest("GET", "/messaging/v1/sync", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestSync_InvalidCursor(t *testing.T) {
	// Since we need a real pool for the service, test parameter validation only
	handler := &Handler{service: &Service{}}
	router := setupRouter(handler)

	req := authedRequest("/messaging/v1/sync?cursor=not-a-date", uuid.New(), uuid.New())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
