package keys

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
	appjwt "github.com/2431-messenger/backend/pkg/jwt"
	"github.com/2431-messenger/backend/pkg/middleware"
)

const testJWTSecret = "test-secret"

type mockRepository struct {
	identityKeys map[uuid.UUID]*models.IdentityKeys
	prekeys      map[uuid.UUID][]models.Prekey
	userDevices  map[uuid.UUID]uuid.UUID // userID -> deviceID
}

func newMockRepo() *mockRepository {
	return &mockRepository{
		identityKeys: make(map[uuid.UUID]*models.IdentityKeys),
		prekeys:      make(map[uuid.UUID][]models.Prekey),
		userDevices:  make(map[uuid.UUID]uuid.UUID),
	}
}

func (m *mockRepository) UpsertIdentityKeys(ctx context.Context, deviceID uuid.UUID, keys *models.IdentityKeys) error {
	m.identityKeys[deviceID] = keys
	return nil
}

func (m *mockRepository) GetIdentityKeys(ctx context.Context, deviceID uuid.UUID) (*models.IdentityKeys, error) {
	keys, ok := m.identityKeys[deviceID]
	if !ok {
		return nil, ErrKeysNotFound
	}
	return keys, nil
}

func (m *mockRepository) GetIdentityKeysByUserID(ctx context.Context, userID uuid.UUID) (*models.IdentityKeys, uuid.UUID, error) {
	deviceID, ok := m.userDevices[userID]
	if !ok {
		return nil, uuid.Nil, ErrKeysNotFound
	}
	keys, ok := m.identityKeys[deviceID]
	if !ok {
		return nil, uuid.Nil, ErrKeysNotFound
	}
	return keys, deviceID, nil
}

func (m *mockRepository) InsertPrekeys(ctx context.Context, deviceID uuid.UUID, prekeys []models.Prekey) error {
	m.prekeys[deviceID] = append(m.prekeys[deviceID], prekeys...)
	return nil
}

func (m *mockRepository) ConsumeOnePrekey(ctx context.Context, deviceID uuid.UUID) (*models.Prekey, error) {
	pks := m.prekeys[deviceID]
	for i, pk := range pks {
		if !pk.Used {
			pks[i].Used = true
			return &pks[i], nil
		}
	}
	return nil, nil
}

func (m *mockRepository) CountUnusedPrekeys(ctx context.Context, deviceID uuid.UUID) (int, error) {
	count := 0
	for _, pk := range m.prekeys[deviceID] {
		if !pk.Used {
			count++
		}
	}
	return count, nil
}

func setupRouter(handler *Handler) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Auth(testJWTSecret))
	r.Post("/api/v1/keys/bundle", handler.UploadBundle)
	r.Get("/api/v1/keys/bundle/{userId}", handler.FetchBundle)
	r.Post("/api/v1/keys/prekeys", handler.ReplenishPrekeys)
	return r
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

func TestUploadBundle_Success(t *testing.T) {
	repo := newMockRepo()
	handler := NewHandler(repo)
	router := setupRouter(handler)

	userID := uuid.New()
	deviceID := uuid.New()

	body, _ := json.Marshal(uploadBundleRequest{
		IdentityKey:    []byte("identity-key"),
		SignedPrekey:   []byte("signed-prekey"),
		SignedPrekeySig: []byte("signature"),
		SignedPrekeyID: 1,
		Prekeys: []struct {
			PrekeyID  int    `json:"prekey_id"`
			PublicKey []byte `json:"public_key"`
		}{
			{PrekeyID: 1, PublicKey: []byte("pk1")},
			{PrekeyID: 2, PublicKey: []byte("pk2")},
		},
	})

	req := authedRequest("POST", "/api/v1/keys/bundle", body, userID, deviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
}

func TestUploadBundle_MissingFields(t *testing.T) {
	repo := newMockRepo()
	handler := NewHandler(repo)
	router := setupRouter(handler)

	body, _ := json.Marshal(uploadBundleRequest{SignedPrekeyID: 1})

	req := authedRequest("POST", "/api/v1/keys/bundle", body, uuid.New(), uuid.New())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestFetchBundle_Success(t *testing.T) {
	repo := newMockRepo()
	handler := NewHandler(repo)
	router := setupRouter(handler)

	targetUserID := uuid.New()
	targetDeviceID := uuid.New()
	repo.userDevices[targetUserID] = targetDeviceID
	repo.identityKeys[targetDeviceID] = &models.IdentityKeys{
		DeviceID:       targetDeviceID,
		IdentityKey:    []byte("identity-key"),
		SignedPrekey:   []byte("signed-prekey"),
		SignedPrekeySig: []byte("signature"),
		SignedPrekeyID: 1,
	}
	repo.prekeys[targetDeviceID] = []models.Prekey{
		{PrekeyID: 1, PublicKey: []byte("pk1")},
		{PrekeyID: 2, PublicKey: []byte("pk2")},
	}

	callerID := uuid.New()
	callerDeviceID := uuid.New()
	req := authedRequest("GET", "/api/v1/keys/bundle/"+targetUserID.String(), nil, callerID, callerDeviceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Contains(t, string(resp["data"]), "one_time_prekey")
	assert.Contains(t, string(resp["data"]), "prekeys_remaining")
}

func TestFetchBundle_NoPrekeys(t *testing.T) {
	repo := newMockRepo()
	handler := NewHandler(repo)
	router := setupRouter(handler)

	targetUserID := uuid.New()
	targetDeviceID := uuid.New()
	repo.userDevices[targetUserID] = targetDeviceID
	repo.identityKeys[targetDeviceID] = &models.IdentityKeys{
		DeviceID:       targetDeviceID,
		IdentityKey:    []byte("identity-key"),
		SignedPrekey:   []byte("signed-prekey"),
		SignedPrekeySig: []byte("signature"),
		SignedPrekeyID: 1,
	}
	// No prekeys loaded

	req := authedRequest("GET", "/api/v1/keys/bundle/"+targetUserID.String(), nil, uuid.New(), uuid.New())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"prekeys_remaining":0`)
}

func TestFetchBundle_UserNotFound(t *testing.T) {
	repo := newMockRepo()
	handler := NewHandler(repo)
	router := setupRouter(handler)

	req := authedRequest("GET", "/api/v1/keys/bundle/"+uuid.New().String(), nil, uuid.New(), uuid.New())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestReplenishPrekeys_Success(t *testing.T) {
	repo := newMockRepo()
	handler := NewHandler(repo)
	router := setupRouter(handler)

	body, _ := json.Marshal(replenishRequest{
		Prekeys: []struct {
			PrekeyID  int    `json:"prekey_id"`
			PublicKey []byte `json:"public_key"`
		}{
			{PrekeyID: 10, PublicKey: []byte("pk10")},
			{PrekeyID: 11, PublicKey: []byte("pk11")},
		},
	})

	req := authedRequest("POST", "/api/v1/keys/prekeys", body, uuid.New(), uuid.New())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
}
