package device

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/2431-messenger/backend/pkg/middleware"
	"github.com/2431-messenger/backend/pkg/response"
)

type Handler struct {
	repo Repository
}

func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

type registerDeviceRequest struct {
	Platform string `json:"platform"`
}

type updatePushTokenRequest struct {
	PushToken string `json:"push_token"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	var req registerDeviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid request body")
		return
	}

	if req.Platform == "" {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "platform is required")
		return
	}

	device, err := h.repo.Create(r.Context(), userID, req.Platform)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	response.JSON(w, http.StatusCreated, device)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	deviceID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid device ID")
		return
	}

	device, err := h.repo.GetByID(r.Context(), deviceID)
	if err != nil {
		if errors.Is(err, ErrDeviceNotFound) {
			response.Error(w, http.StatusNotFound, response.ErrNotFound, "device not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	if device.UserID != userID {
		response.Error(w, http.StatusForbidden, response.ErrForbidden, "cannot delete another user's device")
		return
	}

	if err := h.repo.Delete(r.Context(), deviceID); err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdatePushToken(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	deviceID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid device ID")
		return
	}

	device, err := h.repo.GetByID(r.Context(), deviceID)
	if err != nil {
		if errors.Is(err, ErrDeviceNotFound) {
			response.Error(w, http.StatusNotFound, response.ErrNotFound, "device not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	if device.UserID != userID {
		response.Error(w, http.StatusForbidden, response.ErrForbidden, "cannot modify another user's device")
		return
	}

	var req updatePushTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid request body")
		return
	}

	if err := h.repo.UpdatePushToken(r.Context(), deviceID, req.PushToken); err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{"message": "push token updated"})
}
