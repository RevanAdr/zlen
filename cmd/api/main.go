package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/RevanAdr/zlen/internal/app"
	"github.com/RevanAdr/zlen/internal/auth"
	"github.com/RevanAdr/zlen/internal/config"
	"github.com/RevanAdr/zlen/internal/db/sqlc"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		panic("missing .env file")
	}
	pool := config.NewPgxPool()

	defer pool.Close()

	key := os.Getenv("JWT_KEY")

	if len(key) < 32 {
		log.Fatal("your jwt key is less than 32 or missing!")
	}

	query := sqlc.New(pool)

	tokens := auth.NewTokenManager([]byte(key))

	repo := auth.NewRepo(query)
	svc := auth.NewSvc(repo, tokens)
	controller := auth.NewController(svc)

	router := app.Routes(&app.Deps{
		Auth: controller,
	})

	server := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		IdleTimeout:  60 * time.Second,
		WriteTimeout: 30 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	log.Println("listening on port :8080")
	log.Fatal(server.ListenAndServe())

}
