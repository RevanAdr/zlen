package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/RevanAdr/zlen/internal/app"
	"github.com/RevanAdr/zlen/internal/config"
	"github.com/RevanAdr/zlen/internal/user"
	"github.com/joho/godotenv"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := godotenv.Load(".env"); err != nil {
		panic(err)
	}

	strKey := os.Getenv("JWT_KEY")
	key := []byte(strKey)

	db := config.NewConfig()
	validator := config.NewValidator()

	defer db.Close()

	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService, key, validator)

	handler := app.New(userHandler)

	server := &http.Server{
		Addr:              ":8000",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	logger.Info("listening", "addr", server.Addr)
	log.Fatal(server.ListenAndServe())
}
