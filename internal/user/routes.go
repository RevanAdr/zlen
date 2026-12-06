package user

import "net/http"

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /register", h.Create)
	mux.HandleFunc("POST /login", h.Login)
}
