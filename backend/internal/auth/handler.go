package auth

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/2431-messenger/backend/pkg/middleware"
	"github.com/2431-messenger/backend/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Platform string `json:"platform"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Platform string `json:"platform"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" || req.Platform == "" {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "email, password, and platform are required")
		return
	}

	result, err := h.service.Register(r.Context(), req.Email, req.Password, req.Platform)
	if err != nil {
		switch {
		case errors.Is(err, ErrDuplicateEmail):
			response.Error(w, http.StatusConflict, response.ErrConflict, "email already registered")
		case errors.Is(err, ErrWeakPassword):
			response.Error(w, http.StatusBadRequest, response.ErrValidation, err.Error())
		case errors.Is(err, ErrInvalidEmail):
			response.Error(w, http.StatusBadRequest, response.ErrValidation, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		}
		return
	}

	response.JSON(w, http.StatusCreated, result)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "email and password are required")
		return
	}

	result, err := h.service.Login(r.Context(), req.Email, req.Password, req.Platform)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			response.Error(w, http.StatusUnauthorized, response.ErrUnauthorized, "invalid email or password")
		} else {
			response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		}
		return
	}

	response.JSON(w, http.StatusOK, result)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "invalid request body")
		return
	}

	if req.RefreshToken == "" {
		response.Error(w, http.StatusBadRequest, response.ErrValidation, "refresh_token is required")
		return
	}

	accessToken, err := h.service.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			response.Error(w, http.StatusUnauthorized, response.ErrUnauthorized, "invalid or expired refresh token")
		} else {
			response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		}
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{"access_token": accessToken})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	deviceID := middleware.DeviceIDFromContext(r.Context())

	if err := h.service.Logout(r.Context(), deviceID); err != nil {
		response.Error(w, http.StatusInternalServerError, response.ErrInternal, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}
