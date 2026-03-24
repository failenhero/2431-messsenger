package message

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/2431-messenger/backend/pkg/middleware"
	"github.com/2431-messenger/backend/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type sendMessageRequest struct {
	RecipientID uuid.UUID `json:"recipient_id"`
	Ciphertext  []byte    `json:"ciphertext"`
	MessageType int16     `json:"message_type"`
	Timestamp   time.Time `json:"timestamp"`
}

func (h *Handler) SendHTTP(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	deviceID := middleware.DeviceIDFromContext(r.Context())

	var req sendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid request body")
		return
	}

	if req.RecipientID == uuid.Nil || req.Ciphertext == nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "recipient_id and ciphertext are required")
		return
	}

	result, err := h.service.Ingest(r.Context(), userID, deviceID, req.RecipientID,
		req.Ciphertext, req.MessageType, req.Timestamp)
	if err != nil {
		if errors.Is(err, ErrInvalidRecipient) {
			response.Error(w, http.StatusBadRequest, "INVALID_RECIPIENT", "recipient not found or has no device")
			return
		}
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	response.JSON(w, http.StatusCreated, result)
}
