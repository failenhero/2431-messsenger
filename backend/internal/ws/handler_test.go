package ws

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

const testJWTSecret = "test-secret"

func TestHandleUpgrade_MissingToken(t *testing.T) {
	hub := &Hub{
		clients:     make(map[uuid.UUID]*Client),
		userDevices: make(map[uuid.UUID]uuid.UUID),
		register:    make(chan *Client, 1),
		unregister:  make(chan *Client, 1),
	}

	handler := HandleUpgrade(hub, testJWTSecret, nil, nil)

	req := httptest.NewRequest("GET", "/ws", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestHandleUpgrade_InvalidToken(t *testing.T) {
	hub := &Hub{
		clients:     make(map[uuid.UUID]*Client),
		userDevices: make(map[uuid.UUID]uuid.UUID),
		register:    make(chan *Client, 1),
		unregister:  make(chan *Client, 1),
	}

	handler := HandleUpgrade(hub, testJWTSecret, nil, nil)

	req := httptest.NewRequest("GET", "/ws?token=invalid-token", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}
