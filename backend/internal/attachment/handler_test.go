package attachment

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	appjwt "github.com/2431-messenger/backend/pkg/jwt"
	"github.com/2431-messenger/backend/pkg/middleware"
)

const testJWTSecret = "test-secret"

// mockService wraps a Handler and overrides the service behavior for testing
// Since Service depends on MinIO and pgxpool, we test at the handler level
// by creating a simple mock that simulates the service interface

type mockAttachmentService struct {
	uploadURL    string
	downloadURL  string
	attachmentID uuid.UUID
	err          error
	notFound     bool
}

// We'll test via HTTP by directly calling the handler methods with a fake context
// For proper testing, we'd need to refactor Service into an interface
// For now, test the handler routing and auth middleware

func setupRouter() *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Auth(testJWTSecret))
	// We'll add routes in individual tests
	return r
}

func authedRequest(method, url string, userID, deviceID uuid.UUID) *http.Request {
	req := httptest.NewRequest(method, url, nil)
	req.Header.Set("Content-Type", "application/json")
	token, _ := appjwt.CreateAccessToken(testJWTSecret, userID, deviceID)
	req.Header.Set("Authorization", "Bearer "+token)
	return req
}

func TestGetUploadURL_Unauthorized(t *testing.T) {
	// Handler with nil service - testing auth middleware only
	r := chi.NewRouter()
	r.Use(middleware.Auth(testJWTSecret))
	r.Post("/api/v1/attachments/upload-url", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest("POST", "/api/v1/attachments/upload-url", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestGetUploadURL_Authed(t *testing.T) {
	r := chi.NewRouter()
	r.Use(middleware.Auth(testJWTSecret))
	r.Post("/api/v1/attachments/upload-url", func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.UserIDFromContext(r.Context())
		assert.NotEqual(t, uuid.Nil, userID)
		w.WriteHeader(http.StatusOK)
	})

	req := authedRequest("POST", "/api/v1/attachments/upload-url", uuid.New(), uuid.New())
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestGetDownloadURL_Unauthorized(t *testing.T) {
	r := chi.NewRouter()
	r.Use(middleware.Auth(testJWTSecret))
	r.Get("/api/v1/attachments/{id}/download-url", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest("GET", "/api/v1/attachments/"+uuid.New().String()+"/download-url", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestGetDownloadURL_InvalidID(t *testing.T) {
	handler := &Handler{service: nil}
	r := chi.NewRouter()
	r.Use(middleware.Auth(testJWTSecret))
	r.Get("/api/v1/attachments/{id}/download-url", handler.GetDownloadURL)

	req := authedRequest("GET", "/api/v1/attachments/not-a-uuid/download-url", uuid.New(), uuid.New())
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
