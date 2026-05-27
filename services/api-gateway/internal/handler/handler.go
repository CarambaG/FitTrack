package handler

import (
	"net/http"
)

type Handler struct {
	routes []route
}

type route struct {
	prefix  string
	handler http.Handler
	public  bool
}

func New() *Handler {
	return &Handler{}
}

func (h *Handler) Add(prefix string, public bool, handler http.Handler) {
	h.routes = append(h.routes, route{prefix: prefix, public: public, handler: handler})
}
