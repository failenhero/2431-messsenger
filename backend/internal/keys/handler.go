package keys

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/2431-messenger/backend/internal/models"
	"github.com/2431-messenger/backend/pkg/middleware"
	"github.com/2431-messenger/backend/pkg/response"
)

type Handler struct {
	repo Repository
}

func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

type uploadBundleRequest struct {
	IdentityKey    []byte `json:"identity_key"`
	SignedPrekey   []byte `json:"signed_prekey"`
	SignedPrekeySig []byte `json:"signed_prekey_sig"`
	SignedPrekeyID int    `json:"signed_prekey_id"`
	Prekeys        []struct {
		PrekeyID  int    `json:"prekey_id"`
		PublicKey []byte `json:"public_key"`
	} `json:"prekeys"`
}

type replenishRequest struct {
	Prekeys []struct {
		PrekeyID  int    `json:"prekey_id"`
		PublicKey []byte `json:"public_key"`
	} `json:"prekeys"`
}

func (h *Handler) UploadBundle(w http.ResponseWriter, r *http.Request) {
	deviceID := middleware.DeviceIDFromContext(r.Context())

	var req uploadBundleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid request body")
		return
	}

	if req.IdentityKey == nil || req.SignedPrekey == nil || req.SignedPrekeySig == nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "identity_key, signed_prekey, and signed_prekey_sig are required")
		return
	}

	keys := &models.IdentityKeys{
		DeviceID:       deviceID,
		IdentityKey:    req.IdentityKey,
		SignedPrekey:   req.SignedPrekey,
		SignedPrekeySig: req.SignedPrekeySig,
		SignedPrekeyID: req.SignedPrekeyID,
	}

	if err := h.repo.UpsertIdentityKeys(r.Context(), deviceID, keys); err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	if len(req.Prekeys) > 0 {
		prekeys := make([]models.Prekey, len(req.Prekeys))
		for i, pk := range req.Prekeys {
			prekeys[i] = models.Prekey{PrekeyID: pk.PrekeyID, PublicKey: pk.PublicKey}
		}
		if err := h.repo.InsertPrekeys(r.Context(), deviceID, prekeys); err != nil {
			response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
			return
		}
	}

	response.JSON(w, http.StatusCreated, map[string]string{"message": "bundle uploaded"})
}

func (h *Handler) FetchBundle(w http.ResponseWriter, r *http.Request) {
	// TODO: rate limit 10/min per caller
	userIDStr := chi.URLParam(r, "userId")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid user ID")
		return
	}

	keys, deviceID, err := h.repo.GetIdentityKeysByUserID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, ErrKeysNotFound) {
			response.Error(w, http.StatusNotFound, response.ErrNotFound, "no keys found for user")
			return
		}
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	bundle := models.KeyBundle{
		IdentityKey:     keys.IdentityKey,
		SignedPrekey:    keys.SignedPrekey,
		SignedPrekeySig: keys.SignedPrekeySig,
		SignedPrekeyID:  keys.SignedPrekeyID,
	}

	prekey, err := h.repo.ConsumeOnePrekey(r.Context(), deviceID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}
	if prekey != nil {
		bundle.OneTimePrekey = prekey.PublicKey
		bundle.OneTimePrekeyID = &prekey.PrekeyID
	}

	remaining, err := h.repo.CountUnusedPrekeys(r.Context(), deviceID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}
	bundle.PrekeysRemaining = remaining

	response.JSON(w, http.StatusOK, bundle)
}

func (h *Handler) ReplenishPrekeys(w http.ResponseWriter, r *http.Request) {
	deviceID := middleware.DeviceIDFromContext(r.Context())

	var req replenishRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid request body")
		return
	}

	if len(req.Prekeys) == 0 {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "prekeys array is required")
		return
	}

	prekeys := make([]models.Prekey, len(req.Prekeys))
	for i, pk := range req.Prekeys {
		prekeys[i] = models.Prekey{PrekeyID: pk.PrekeyID, PublicKey: pk.PublicKey}
	}

	if err := h.repo.InsertPrekeys(r.Context(), deviceID, prekeys); err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	response.JSON(w, http.StatusCreated, map[string]string{"message": "prekeys replenished"})
}
