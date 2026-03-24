package ws

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// mockRedisClient and mockPublisher for testing without real Redis
type mockRedisForHub struct{}

func TestHub_RegisterClient(t *testing.T) {
	// Use a simple in-memory test without Redis
	hub := &Hub{
		clients:     make(map[uuid.UUID]*Client),
		userDevices: make(map[uuid.UUID]uuid.UUID),
		register:    make(chan *Client, 1),
		unregister:  make(chan *Client, 1),
	}

	client := &Client{
		DeviceID: uuid.New(),
		UserID:   uuid.New(),
		Send:     make(chan []byte, 256),
		Hub:      hub,
	}

	// Directly register (bypass channel for unit test)
	hub.mu.Lock()
	hub.clients[client.DeviceID] = client
	hub.userDevices[client.UserID] = client.DeviceID
	hub.mu.Unlock()

	assert.True(t, hub.IsOnline(client.DeviceID))
}

func TestHub_UnregisterClient(t *testing.T) {
	hub := &Hub{
		clients:     make(map[uuid.UUID]*Client),
		userDevices: make(map[uuid.UUID]uuid.UUID),
		register:    make(chan *Client, 1),
		unregister:  make(chan *Client, 1),
	}

	client := &Client{
		DeviceID: uuid.New(),
		UserID:   uuid.New(),
		Send:     make(chan []byte, 256),
		Hub:      hub,
	}

	// Register then unregister
	hub.mu.Lock()
	hub.clients[client.DeviceID] = client
	hub.userDevices[client.UserID] = client.DeviceID
	hub.mu.Unlock()

	hub.mu.Lock()
	delete(hub.clients, client.DeviceID)
	delete(hub.userDevices, client.UserID)
	close(client.Send)
	hub.mu.Unlock()

	assert.False(t, hub.IsOnline(client.DeviceID))
}

func TestHub_SendToUser(t *testing.T) {
	hub := &Hub{
		clients:     make(map[uuid.UUID]*Client),
		userDevices: make(map[uuid.UUID]uuid.UUID),
		register:    make(chan *Client, 1),
		unregister:  make(chan *Client, 1),
	}

	userID := uuid.New()
	client := &Client{
		DeviceID: uuid.New(),
		UserID:   userID,
		Send:     make(chan []byte, 256),
		Hub:      hub,
	}

	hub.mu.Lock()
	hub.clients[client.DeviceID] = client
	hub.userDevices[client.UserID] = client.DeviceID
	hub.mu.Unlock()

	msg := []byte(`{"type":"message","id":"test"}`)
	delivered := hub.SendToUser(userID, msg)
	assert.True(t, delivered)

	// Read the message
	select {
	case received := <-client.Send:
		assert.Equal(t, msg, received)
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for message")
	}
}

func TestHub_SendToOfflineUser(t *testing.T) {
	hub := &Hub{
		clients:     make(map[uuid.UUID]*Client),
		userDevices: make(map[uuid.UUID]uuid.UUID),
		register:    make(chan *Client, 1),
		unregister:  make(chan *Client, 1),
	}

	delivered := hub.SendToUser(uuid.New(), []byte(`{"type":"message"}`))
	assert.False(t, delivered)
}
