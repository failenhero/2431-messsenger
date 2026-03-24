package conversation

import (
	"encoding/json"
	"errors"
	"net/http"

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

type createConversationRequest struct {
	ParticipantID uuid.UUID `json:"participant_id"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	var req createConversationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid request body")
		return
	}

	if req.ParticipantID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "participant_id is required")
		return
	}

	if req.ParticipantID == userID {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "cannot create conversation with yourself")
		return
	}

	// Check if conversation already exists (idempotent)
	existing, err := h.repo.FindDirectConversation(r.Context(), userID, req.ParticipantID)
	if err == nil {
		response.JSON(w, http.StatusOK, existing)
		return
	}
	if !errors.Is(err, ErrConversationNotFound) {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	conv, err := h.repo.Create(r.Context(), 1, []uuid.UUID{userID, req.ParticipantID})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	response.JSON(w, http.StatusCreated, conv)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	conversations, err := h.repo.ListByUserID(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	if conversations == nil {
		conversations = []models.ConversationWithLastMessage{}
	}

	response.JSON(w, http.StatusOK, conversations)
}
