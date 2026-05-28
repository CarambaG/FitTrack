package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"fittrack/pkg/httpx"
	fitjwt "fittrack/pkg/jwt"
	"fittrack/services/user-profile-service/internal/model"
	"fittrack/services/user-profile-service/internal/service"
)

type Handler struct {
	service *service.Service
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) SaveMe(w http.ResponseWriter, r *http.Request) {
	userID, _ := fitjwt.UserID(r.Context())
	var req model.Profile
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.UserID = userID
	res, err := h.service.Save(r.Context(), req)
	if errors.Is(err, service.ErrInvalidProfile) {
		httpx.Error(w, http.StatusBadRequest, "invalid profile")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "profile save failed")
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, _ := fitjwt.UserID(r.Context())
	res, err := h.service.Get(r.Context(), userID)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "profile not found")
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}
