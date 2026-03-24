package sync

import (
	"net/http"
	"strconv"
	"time"

	"github.com/2431-messenger/backend/pkg/middleware"
	"github.com/2431-messenger/backend/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	deviceID := middleware.DeviceIDFromContext(r.Context())

	var cursor *time.Time
	if cursorStr := r.URL.Query().Get("cursor"); cursorStr != "" {
		t, err := time.Parse(time.RFC3339Nano, cursorStr)
		if err != nil {
			response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid cursor format, use RFC3339")
			return
		}
		cursor = &t
	}

	limit := 50
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	result, err := h.service.Sync(r.Context(), userID, deviceID, cursor, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, result)
}
