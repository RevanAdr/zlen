package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/RevanAdr/zlen/internal/app"
	"github.com/RevanAdr/zlen/internal/httpx"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	router := app.Router()
	server := &http.Server{
		Addr:              ":8000",
		Handler:           httpx.Logging(router),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	logger.Info("listening", "addr", server.Addr)
	log.Fatal(server.ListenAndServe())
}
