package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"fittrack/pkg/httpx"
	"fittrack/services/auth-service/internal/model"
	"fittrack/services/auth-service/internal/repository"
	"fittrack/services/auth-service/internal/service"
)

type Handler struct {
	service *service.Service
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	res, err := h.service.Register(r.Context(), req)
	if errors.Is(err, repository.ErrUserAlreadyExists) {
		httpx.Error(w, http.StatusConflict, "user already exists")
		return
	}
	if errors.Is(err, service.ErrInvalidInput) {
		httpx.Error(w, http.StatusBadRequest, "invalid input")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "registration failed")
		return
	}
	httpx.JSON(w, http.StatusCreated, res)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	res, err := h.service.Login(r.Context(), req)
	if errors.Is(err, service.ErrInvalidCredentials) {
		httpx.Error(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "login failed")
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}
