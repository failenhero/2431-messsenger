package ws

import (
	"log/slog"
	"net/http"

	"github.com/gorilla/websocket"

	appjwt "github.com/2431-messenger/backend/pkg/jwt"
	"github.com/2431-messenger/backend/pkg/response"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

// MessageRepository interface needed for pending message flush
type MessageRepository interface {
	GetPendingForDeviceJSON(deviceID interface{}) ([][]byte, error)
}

func HandleUpgrade(hub *Hub, jwtSecret string, messageHandler func(*Client, []byte), getPending func(*Client) [][]byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenStr := r.URL.Query().Get("token")
		if tokenStr == "" {
			response.Error(w, http.StatusUnauthorized, response.ErrUnauthorized, "missing token query parameter")
			return
		}

		claims, err := appjwt.ValidateToken(jwtSecret, tokenStr)
		if err != nil {
			response.Error(w, http.StatusUnauthorized, response.ErrUnauthorized, "invalid or expired token")
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			slog.Error("ws upgrade failed", "error", err)
			return
		}

		client := &Client{
			DeviceID:       claims.DeviceID,
			UserID:         claims.UserID,
			Conn:           conn,
			Hub:            hub,
			Send:           make(chan []byte, 256),
			MessageHandler: messageHandler,
		}

		hub.Register(client)

		// Flush pending messages
		if getPending != nil {
			pending := getPending(client)
			for _, msg := range pending {
				select {
				case client.Send <- msg:
				default:
					slog.Warn("client send buffer full during flush", "device_id", client.DeviceID)
				}
			}
		}

		go client.WritePump()
		go client.ReadPump()
	}
}
