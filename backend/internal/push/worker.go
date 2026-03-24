package push

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/2431-messenger/backend/pkg/events"
)

type Worker struct {
	subscriber *events.Subscriber
	redis      *redis.Client
	db         *pgxpool.Pool
	sender     Sender
}

func NewWorker(subscriber *events.Subscriber, redisClient *redis.Client, db *pgxpool.Pool, sender Sender) *Worker {
	return &Worker{
		subscriber: subscriber,
		redis:      redisClient,
		db:         db,
		sender:     sender,
	}
}

func (w *Worker) Run(ctx context.Context) error {
	ch, cancel := w.subscriber.Subscribe(ctx, events.ChannelMsgNew)
	defer cancel()

	slog.Info("push worker started, listening for new messages")

	for {
		select {
		case <-ctx.Done():
			slog.Info("push worker shutting down")
			return nil
		case msg, ok := <-ch:
			if !ok {
				return nil
			}

			var evt events.MsgNewEvent
			if err := json.Unmarshal([]byte(msg.Payload), &evt); err != nil {
				slog.Error("failed to unmarshal msg:new event", "error", err)
				continue
			}

			w.handleNewMessage(ctx, evt)
		}
	}
}

func (w *Worker) handleNewMessage(ctx context.Context, evt events.MsgNewEvent) {
	// Check if device is online
	exists, err := w.redis.Exists(ctx, "ws:device:"+evt.RecipientDeviceID.String()).Result()
	if err != nil {
		slog.Error("failed to check device online status", "error", err, "device_id", evt.RecipientDeviceID)
		return
	}

	if exists > 0 {
		slog.Debug("device is online, skipping push", "device_id", evt.RecipientDeviceID)
		return
	}

	// Get push token from database
	var pushToken *string
	var platform string
	err = w.db.QueryRow(ctx,
		`SELECT push_token, platform FROM devices WHERE id = $1`, evt.RecipientDeviceID,
	).Scan(&pushToken, &platform)
	if err != nil {
		slog.Error("failed to query device", "error", err, "device_id", evt.RecipientDeviceID)
		return
	}

	if pushToken == nil || *pushToken == "" {
		slog.Debug("device has no push token, skipping", "device_id", evt.RecipientDeviceID)
		return
	}

	// Send push notification
	payload, _ := json.Marshal(map[string]interface{}{
		"type":      "sync",
		"timestamp": evt.Timestamp,
	})

	if err := w.sender.Send(ctx, *pushToken, platform, payload); err != nil {
		slog.Error("failed to send push", "error", err, "device_id", evt.RecipientDeviceID)
	}
}
