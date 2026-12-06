package app

import (
	"log"
	"net/http"
	"os"

	"github.com/RevanAdr/zlen/internal/config"
	"github.com/RevanAdr/zlen/internal/user"
	"github.com/joho/godotenv"
)

func Router() *http.ServeMux {

	if err := godotenv.Load(".env"); err != nil {
		log.Fatal("missing .env file!")
	}

	rawKey := os.Getenv("JWT_KEY")
	if len(rawKey) < 32 {
		log.Fatal("jwt key is missing or too short on .env file!")
	}

	byteKey := []byte(rawKey)

	postgres := config.NewConfig()
	validator := config.NewValidator()

	defer postgres.Close()

	userRepo := user.NewRepository(postgres)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService, byteKey, validator)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /login", userHandler.Login)
	mux.HandleFunc("POST /register", userHandler.Create)

	return mux
}
