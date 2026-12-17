package app

import (
	"github.com/RevanAdr/zlen/internal/auth"
	"github.com/RevanAdr/zlen/internal/httpx/middleware"
	"github.com/go-chi/chi/v5"
)

type Deps struct {
	Auth *auth.Controller
}

func Routes(d *Deps) *chi.Mux {
	r := chi.NewMux()

	r.Use(middleware.Logging)

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", d.Auth.Register)
		r.Post("/login", d.Auth.Login)
	})

	return r
}
