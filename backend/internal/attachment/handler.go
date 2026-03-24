package attachment

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/2431-messenger/backend/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type uploadURLResponse struct {
	AttachmentID uuid.UUID `json:"attachment_id"`
	UploadURL    string    `json:"upload_url"`
	ExpiresIn    int       `json:"expires_in"`
}

type downloadURLResponse struct {
	DownloadURL string `json:"download_url"`
	ExpiresIn   int    `json:"expires_in"`
}

func (h *Handler) GetUploadURL(w http.ResponseWriter, r *http.Request) {
	attachmentID, uploadURL, err := h.service.GenerateUploadURL(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, uploadURLResponse{
		AttachmentID: attachmentID,
		UploadURL:    uploadURL,
		ExpiresIn:    900,
	})
}

func (h *Handler) GetDownloadURL(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	attachmentID, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid attachment ID")
		return
	}

	downloadURL, err := h.service.GenerateDownloadURL(r.Context(), attachmentID)
	if err != nil {
		if errors.Is(err, ErrAttachmentNotFound) {
			response.Error(w, http.StatusNotFound, response.ErrNotFound, "attachment not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, downloadURLResponse{
		DownloadURL: downloadURL,
		ExpiresIn:   900,
	})
}
