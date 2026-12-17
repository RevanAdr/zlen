package app

import (
	"net/http"

	"github.com/RevanAdr/zlen/internal/auth"
)

type Deps struct {
	Auth *auth.Controller
}

func Routes(d *Deps) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/register", d.Auth.Register)
	mux.HandleFunc("POST /auth/login", d.Auth.Login)

	return mux
}
