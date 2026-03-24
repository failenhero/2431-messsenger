//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/2431-messenger/backend/internal/auth"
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

const jwtSecret = "integration-test-secret"

func TestFullMessageFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	ctx := context.Background()

	// Setup: Connect to test database and Redis
	// Requires DATABASE_URL and REDIS_URL env vars or defaults
	cfg := config.Load()
	cfg.JWTSecret = jwtSecret

	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseURL)
	require.NoError(t, err, "failed to connect to Postgres - is it running?")
	defer pool.Close()

	redisClient, err := database.NewRedisClient(cfg.RedisURL)
	require.NoError(t, err, "failed to connect to Redis - is it running?")
	defer redisClient.Close()

	// Clean up test data
	defer func() {
		pool.Exec(ctx, "DELETE FROM message_deliveries")
		pool.Exec(ctx, "DELETE FROM messages")
		pool.Exec(ctx, "DELETE FROM attachments")
		pool.Exec(ctx, "DELETE FROM prekeys")
		pool.Exec(ctx, "DELETE FROM identity_keys")
		pool.Exec(ctx, "DELETE FROM conversation_members")
		pool.Exec(ctx, "DELETE FROM conversations")
		pool.Exec(ctx, "DELETE FROM devices")
		pool.Exec(ctx, "DELETE FROM users")
	}()

	// Initialize repositories
	authRepo := auth.NewPostgresRepository(pool)
	authService := auth.NewService(authRepo, jwtSecret)
	authHandler := auth.NewHandler(authService)

	deviceRepo := device.NewPostgresRepository(pool)
	keysRepo := keys.NewPostgresRepository(pool)
	keysHandler := keys.NewHandler(keysRepo)

	convRepo := conversation.NewPostgresRepository(pool)

	publisher := events.NewPublisher(redisClient)
	hub := ws.NewHub(redisClient, publisher)
	go hub.Run(ctx)

	msgRepo := message.NewPostgresRepository(pool)
	msgService := message.NewService(msgRepo, deviceRepo, convRepo, hub, publisher)
	msgHandler := message.NewHandler(msgService)

	syncService := sync.NewService(pool, keysRepo)
	syncHandler := sync.NewHandler(syncService)

	// Setup router
	r := chi.NewRouter()
	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
	})
	r.Route("/api/v1/keys", func(r chi.Router) {
		r.Use(middleware.Auth(jwtSecret))
		r.Post("/bundle", keysHandler.UploadBundle)
		r.Get("/bundle/{userId}", keysHandler.FetchBundle)
	})
	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(jwtSecret))
		r.Post("/messaging/v1/messages", msgHandler.SendHTTP)
		r.Get("/messaging/v1/sync", syncHandler.Handle)
	})

	server := httptest.NewServer(r)
	defer server.Close()

	// ====== Step 1: Register Alice ======
	aliceResult := register(t, server.URL, "alice@test.com", "password123", "android")
	aliceToken := aliceResult["access_token"].(string)
	aliceUser := aliceResult["user"].(map[string]interface{})
	aliceID := aliceUser["id"].(string)
	t.Logf("Alice registered: %s", aliceID)

	// ====== Step 2: Register Bob ======
	bobResult := register(t, server.URL, "bob@test.com", "password123", "ios")
	bobToken := bobResult["access_token"].(string)
	bobUser := bobResult["user"].(map[string]interface{})
	bobID := bobUser["id"].(string)
	t.Logf("Bob registered: %s", bobID)

	// ====== Step 3: Alice uploads key bundle ======
	uploadBundle(t, server.URL, aliceToken)

	// ====== Step 4: Bob uploads key bundle ======
	uploadBundle(t, server.URL, bobToken)

	// ====== Step 5: Alice fetches Bob's key bundle ======
	bundle := fetchBundle(t, server.URL, aliceToken, bobID)
	assert.NotNil(t, bundle["identity_key"])
	assert.NotNil(t, bundle["signed_prekey"])
	t.Log("Alice fetched Bob's key bundle")

	// ====== Step 6: Alice sends message to Bob via HTTP ======
	sendResult := sendMessage(t, server.URL, aliceToken, bobID)
	messageID := sendResult["message_id"].(string)
	t.Logf("Alice sent message: %s", messageID)

	// ====== Step 7: Bob syncs and receives the message ======
	syncResult := syncMessages(t, server.URL, bobToken)
	messages := syncResult["messages"].([]interface{})
	assert.GreaterOrEqual(t, len(messages), 1, "Bob should have at least 1 message")
	t.Logf("Bob synced and received %d messages", len(messages))

	// ====== Step 8: Verify replenish_prekeys ======
	// After key bundle fetch consumed 1 prekey, Bob should have 9 remaining (started with 10)
	// If < 20, replenish_prekeys should be true
	replenish, _ := syncResult["replenish_prekeys"].(bool)
	assert.True(t, replenish, "Bob should be told to replenish prekeys")

	t.Log("Full message flow integration test passed!")
}

// Helper functions

func register(t *testing.T, baseURL, email, password, platform string) map[string]interface{} {
	body, _ := json.Marshal(map[string]string{
		"email":    email,
		"password": password,
		"platform": platform,
	})
	resp, err := http.Post(baseURL+"/api/v1/auth/register", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	resp.Body.Close()

	data := result["data"].(map[string]interface{})
	return data
}

func uploadBundle(t *testing.T, baseURL, token string) {
	body, _ := json.Marshal(map[string]interface{}{
		"identity_key":     []byte("test-identity-key-32-bytes-long!!"),
		"signed_prekey":    []byte("test-signed-prekey-32-bytes-lg!!"),
		"signed_prekey_sig": []byte("test-signature"),
		"signed_prekey_id": 1,
		"prekeys": []map[string]interface{}{
			{"prekey_id": 1, "public_key": []byte("pk1-32-bytes-long-for-testing!!")},
			{"prekey_id": 2, "public_key": []byte("pk2-32-bytes-long-for-testing!!")},
			{"prekey_id": 3, "public_key": []byte("pk3-32-bytes-long-for-testing!!")},
			{"prekey_id": 4, "public_key": []byte("pk4-32-bytes-long-for-testing!!")},
			{"prekey_id": 5, "public_key": []byte("pk5-32-bytes-long-for-testing!!")},
			{"prekey_id": 6, "public_key": []byte("pk6-32-bytes-long-for-testing!!")},
			{"prekey_id": 7, "public_key": []byte("pk7-32-bytes-long-for-testing!!")},
			{"prekey_id": 8, "public_key": []byte("pk8-32-bytes-long-for-testing!!")},
			{"prekey_id": 9, "public_key": []byte("pk9-32-bytes-long-for-testing!!")},
			{"prekey_id": 10, "public_key": []byte("pk10-32-bytes-long-for-testing!")},
		},
	})

	req, _ := http.NewRequest("POST", baseURL+"/api/v1/keys/bundle", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	resp.Body.Close()
}

func fetchBundle(t *testing.T, baseURL, token, userID string) map[string]interface{} {
	req, _ := http.NewRequest("GET", baseURL+"/api/v1/keys/bundle/"+userID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	resp.Body.Close()

	data := result["data"].(map[string]interface{})
	return data
}

func sendMessage(t *testing.T, baseURL, token, recipientID string) map[string]interface{} {
	body, _ := json.Marshal(map[string]interface{}{
		"recipient_id": recipientID,
		"ciphertext":   []byte("encrypted-hello-world"),
		"message_type": 1,
		"timestamp":    time.Now().Format(time.RFC3339),
	})

	req, _ := http.NewRequest("POST", baseURL+"/messaging/v1/messages", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	resp.Body.Close()

	data := result["data"].(map[string]interface{})
	return data
}

func syncMessages(t *testing.T, baseURL, token string) map[string]interface{} {
	req, _ := http.NewRequest("GET", baseURL+"/messaging/v1/sync", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	resp.Body.Close()

	data := result["data"].(map[string]interface{})
	return data
}
