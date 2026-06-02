package handler

import (
	"encoding/json"
	"net/http"

	"fittrack/pkg/event"
	"fittrack/pkg/httpx"
	fitjwt "fittrack/pkg/jwt"
	"fittrack/services/progress-analytics-service/internal/service"
)

type Handler struct{ service *service.Service }

func New(service *service.Service) *Handler { return &Handler{service: service} }

func (h *Handler) Event(w http.ResponseWriter, r *http.Request) {
	var e event.Envelope
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid event")
		return
	}
	if err := h.service.HandleEvent(r.Context(), e); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "event processing failed")
		return
	}
	httpx.JSON(w, http.StatusAccepted, map[string]string{"status": "accepted"})
}

func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	userID, _ := fitjwt.UserID(r.Context())
	stats, err := h.service.Get(r.Context(), userID)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "stats not found")
		return
	}
	httpx.JSON(w, http.StatusOK, stats)
}
