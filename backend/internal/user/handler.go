package user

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

type updateMeRequest struct {
	DisplayName string `json:"display_name"`
}

func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	user, err := h.repo.GetByID(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, user)
}

func (h *Handler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	var req updateMeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid request body")
		return
	}

	if req.DisplayName == "" {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "display_name is required")
		return
	}

	if err := h.repo.UpdateDisplayName(r.Context(), userID, req.DisplayName); err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	user, err := h.repo.GetByID(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, user)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid user ID")
		return
	}

	user, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			response.Error(w, http.StatusNotFound, response.ErrNotFound, "user not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	publicUser := &models.PublicUser{ID: user.ID, DisplayName: user.DisplayName}
	response.JSON(w, http.StatusOK, publicUser)
}

func (h *Handler) SearchByEmail(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")
	if email == "" {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "email query parameter is required")
		return
	}

	user, err := h.repo.SearchByEmail(r.Context(), email)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	if user == nil {
		response.JSON(w, http.StatusOK, []interface{}{})
		return
	}

	response.JSON(w, http.StatusOK, user)
}
