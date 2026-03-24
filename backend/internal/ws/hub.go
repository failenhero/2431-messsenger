package ws

import (
	"context"
	"log/slog"
	"sync"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/2431-messenger/backend/pkg/events"
)

type Hub struct {
	clients     map[uuid.UUID]*Client   // device_id -> client
	userDevices map[uuid.UUID]uuid.UUID // user_id -> device_id (single device Phase 1)
	register    chan *Client
	unregister  chan *Client
	mu          sync.RWMutex
	redis       *redis.Client
	publisher   *events.Publisher
}

func NewHub(redisClient *redis.Client, publisher *events.Publisher) *Hub {
	return &Hub{
		clients:     make(map[uuid.UUID]*Client),
		userDevices: make(map[uuid.UUID]uuid.UUID),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
		redis:       redisClient,
		publisher:   publisher,
	}
}

func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.DeviceID] = client
			h.userDevices[client.UserID] = client.DeviceID
			h.mu.Unlock()

			// Set online status in Redis
			h.redis.Set(ctx, "ws:device:"+client.DeviceID.String(), "1", 0)

			// Publish device online event
			h.publisher.Publish(ctx, events.ChannelDeviceOnline, events.DeviceOnlineEvent{
				DeviceID: client.DeviceID,
				UserID:   client.UserID,
			})

			slog.Info("client registered", "device_id", client.DeviceID, "user_id", client.UserID)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.DeviceID]; ok {
				delete(h.clients, client.DeviceID)
				delete(h.userDevices, client.UserID)
				close(client.Send)
			}
			h.mu.Unlock()

			// Remove online status from Redis
			h.redis.Del(ctx, "ws:device:"+client.DeviceID.String())

			// Publish device offline event
			h.publisher.Publish(ctx, events.ChannelDeviceOffline, events.DeviceOfflineEvent{
				DeviceID: client.DeviceID,
				UserID:   client.UserID,
			})

			slog.Info("client unregistered", "device_id", client.DeviceID, "user_id", client.UserID)
		}
	}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

func (h *Hub) SendToUser(userID uuid.UUID, msg []byte) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()

	deviceID, ok := h.userDevices[userID]
	if !ok {
		return false
	}

	client, ok := h.clients[deviceID]
	if !ok {
		return false
	}

	select {
	case client.Send <- msg:
		return true
	default:
		return false
	}
}

func (h *Hub) IsOnline(deviceID uuid.UUID) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.clients[deviceID]
	return ok
}
