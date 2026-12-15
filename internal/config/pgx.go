package config

import (
	"context"
	"net"
	"net/url"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func NewPgxPool() *pgxpool.Pool {
	_ = godotenv.Load(".env")
	dsn := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD")),
		Host:   net.JoinHostPort("localhost", "5432"),
		Path:   os.Getenv("POSTGRES_DB"),
	}

	q := dsn.Query()
	q.Set("sslmode", "disable")
	dsn.RawQuery = q.Encode()

	url := dsn.String()

	pool, err := pgxpool.New(context.Background(), url)

	if err != nil {
		panic(err)
	}

	return pool
}
