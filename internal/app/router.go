package app

import (
	"net/http"

	"github.com/RevanAdr/zlen/internal/httpx"
	"github.com/RevanAdr/zlen/internal/user"
)

func New(userH *user.Handler) http.Handler {
	mux := http.NewServeMux()

	userH.RegisterRoutes(mux)

	var handler http.Handler = mux

	handler = httpx.Logging(handler)

	return handler
}
