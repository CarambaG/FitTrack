package handler

import (
	"encoding/json"
	"net/http"

	"fittrack/pkg/httpx"
	fitjwt "fittrack/pkg/jwt"
	"fittrack/services/recommendation-service/internal/model"
	"fittrack/services/recommendation-service/internal/service"
)

type Handler struct{ service *service.Service }

func New(service *service.Service) *Handler { return &Handler{service: service} }

func (h *Handler) Generate(w http.ResponseWriter, r *http.Request) {
	userID, _ := fitjwt.UserID(r.Context())
	var req model.GenerateRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	rec, err := h.service.Generate(r.Context(), userID, req)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "recommendation failed")
		return
	}
	httpx.JSON(w, http.StatusCreated, rec)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, _ := fitjwt.UserID(r.Context())
	items, err := h.service.List(r.Context(), userID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "recommendations failed")
		return
	}
	httpx.JSON(w, http.StatusOK, items)
}
