package app

import (
	"net/http"

	"github.com/RevanAdr/zlen/internal/auth"
)

type Deps struct {
	Auth *auth.Controler
}

func Routes(d *Deps) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/register", d.Auth.Register)

	return mux
}
