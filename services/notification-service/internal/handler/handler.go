package handler

import (
	"encoding/json"
	"net/http"

	"fittrack/pkg/event"
	"fittrack/pkg/httpx"
	fitjwt "fittrack/pkg/jwt"
	"fittrack/services/notification-service/internal/service"
)

type Handler struct{ service *service.Service }

func New(service *service.Service) *Handler { return &Handler{service: service} }

func (h *Handler) Event(w http.ResponseWriter, r *http.Request) {
	var e event.Envelope
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid event")
		return
	}
	n, err := h.service.HandleEvent(r.Context(), e)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "notification failed")
		return
	}
	httpx.JSON(w, http.StatusCreated, n)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, _ := fitjwt.UserID(r.Context())
	items, err := h.service.List(r.Context(), userID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "notifications failed")
		return
	}
	httpx.JSON(w, http.StatusOK, items)
}
