package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/2431-messenger/backend/internal/conversation"
	"github.com/2431-messenger/backend/internal/device"
	"github.com/2431-messenger/backend/internal/keys"
	"github.com/2431-messenger/backend/internal/message"
	"github.com/2431-messenger/backend/internal/sync"
	"github.com/2431-messenger/backend/internal/ws"
	"github.com/2431-messenger/backend/pkg/config"
	"github.com/2431-messenger/backend/pkg/database"
	"github.com/2431-messenger/backend/pkg/events"
	"github.com/2431-messenger/backend/pkg/middleware"
)

func main() {
	cfg := config.Load()
	cfg.Port = getEnv("PORT", "8081")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Database
	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Redis
	redisClient, err := database.NewRedisClient(cfg.RedisURL)
	if err != nil {
		slog.Error("failed to connect to redis", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	// Events
	publisher := events.NewPublisher(redisClient)
	subscriber := events.NewSubscriber(redisClient)

	// Repositories
	deviceRepo := device.NewPostgresRepository(pool)
	convRepo := conversation.NewPostgresRepository(pool)
	msgRepo := message.NewPostgresRepository(pool)
	keysRepo := keys.NewPostgresRepository(pool)

	// WebSocket Hub
	hub := ws.NewHub(redisClient, publisher)
	go hub.Run(ctx)

	// Message Service
	msgService := message.NewService(msgRepo, deviceRepo, convRepo, hub, publisher)
	msgHandler := message.NewHandler(msgService)

	// Sync Service
	syncService := sync.NewService(pool, keysRepo)
	syncHandler := sync.NewHandler(syncService)

	// WS message handler - called when client sends a WS frame
	wsMessageHandler := func(client *ws.Client, raw []byte) {
		var frame map[string]interface{}
		if err := json.Unmarshal(raw, &frame); err != nil {
			slog.Error("invalid WS frame", "error", err)
			return
		}

		frameType, _ := frame["type"].(string)
		switch frameType {
		case "send_message":
			handleSendMessage(ctx, client, frame, msgService)
		case "ack_received":
			handleAckReceived(ctx, client, frame, msgRepo)
		default:
			slog.Warn("unknown WS frame type", "type", frameType)
		}
	}

	// Pending message getter for WS connection
	getPending := func(client *ws.Client) [][]byte {
		messages, err := msgRepo.GetPendingForDevice(ctx, client.DeviceID)
		if err != nil {
			slog.Error("failed to get pending messages", "error", err)
			return nil
		}
		var result [][]byte
		for _, msg := range messages {
			data, _ := json.Marshal(map[string]interface{}{
				"type":             "message",
				"message_id":       msg.ID,
				"conversation_id":  msg.ConversationID,
				"sender_id":        msg.SenderID,
				"sender_device_id": msg.SenderDeviceID,
				"ciphertext":       msg.Ciphertext,
				"message_type":     msg.MessageType,
				"timestamp":        msg.Timestamp,
				"server_timestamp": msg.ServerTimestamp,
			})
			result = append(result, data)
		}
		return result
	}

	// Redis msg:delivered subscriber — relay delivery confirmations to sender
	deliveredCh, deliveredCancel := subscriber.Subscribe(ctx, events.ChannelMsgDelivered)
	defer deliveredCancel()
	go func() {
		for msg := range deliveredCh {
			var evt events.MsgDeliveredEvent
			if err := json.Unmarshal([]byte(msg.Payload), &evt); err != nil {
				slog.Error("failed to unmarshal delivered event", "error", err)
				continue
			}
			// Find the original message's sender to relay the delivered status
			// For Phase 1, we just log it — sender relay requires looking up sender_id from message
			slog.Info("message delivered", "message_id", evt.MessageID, "device_id", evt.DeviceID)
		}
	}()

	// Router
	r := chi.NewRouter()
	r.Use(middleware.Logging())

	// WebSocket endpoint (auth via query param, not middleware)
	r.Get("/ws", ws.HandleUpgrade(hub, cfg.JWTSecret, wsMessageHandler, getPending))

	// HTTP endpoints (auth via middleware)
	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(cfg.JWTSecret))
		r.Post("/messaging/v1/messages", msgHandler.SendHTTP)
		r.Get("/messaging/v1/sync", syncHandler.Handle)
	})

	// Server
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh

		slog.Info("shutting down messaging service...")
		cancel()

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		srv.Shutdown(shutdownCtx)
	}()

	slog.Info("starting messaging service", "port", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}

func handleSendMessage(ctx context.Context, client *ws.Client, frame map[string]interface{}, msgService *message.Service) {
	clientID, _ := frame["id"].(string)
	recipientIDStr, _ := frame["recipient_id"].(string)
	recipientID, err := uuid.Parse(recipientIDStr)
	if err != nil {
		sendError(client, clientID, "INVALID_PAYLOAD", "invalid recipient_id")
		return
	}

	ciphertextB64, _ := frame["ciphertext"].(string)
	ciphertext := []byte(ciphertextB64)
	messageType := int16(1)
	if mt, ok := frame["message_type"].(float64); ok {
		messageType = int16(mt)
	}

	clientTimestamp := time.Now()
	if ts, ok := frame["timestamp"].(string); ok {
		if parsed, err := time.Parse(time.RFC3339, ts); err == nil {
			clientTimestamp = parsed
		}
	}

	result, err := msgService.Ingest(ctx, client.UserID, client.DeviceID, recipientID,
		ciphertext, messageType, clientTimestamp)
	if err != nil {
		sendError(client, clientID, "INVALID_RECIPIENT", err.Error())
		return
	}

	// Send ack back to sender
	ack, _ := json.Marshal(map[string]interface{}{
		"type":       "ack",
		"id":         clientID,
		"message_id": result.MessageID,
	})
	select {
	case client.Send <- ack:
	default:
	}
}

func handleAckReceived(ctx context.Context, client *ws.Client, frame map[string]interface{}, msgRepo *message.PostgresRepository) {
	messageIDStr, _ := frame["message_id"].(string)
	messageID, err := uuid.Parse(messageIDStr)
	if err != nil {
		return
	}
	msgRepo.UpdateDeliveryStatus(ctx, messageID, client.DeviceID, 1)
}

func sendError(client *ws.Client, clientID, code, reason string) {
	errFrame, _ := json.Marshal(map[string]interface{}{
		"type":   "error",
		"id":     clientID,
		"code":   code,
		"reason": reason,
	})
	select {
	case client.Send <- errFrame:
	default:
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
