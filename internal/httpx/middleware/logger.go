package middleware

import (
	"log/slog"
	"net/http"
	"os"
	"time"
)

type statusRecorder struct {
	status int
	http.ResponseWriter
}

func (rw *statusRecorder) WriteHeader(status int) {
	rw.ResponseWriter.WriteHeader(status)
	rw.status = status
}

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
		slog.SetDefault(logger)
		start := time.Now()
		rw := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		origin := r.Header.Get("Origin")

		if origin == "http://localhost:5173" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(rw, r)
		logger.InfoContext(r.Context(), "request",
			"Method", r.Method,
			"Path", r.URL.Path,
			"Status", rw.status,
			"Duration", time.Since(start).Seconds(),
		)
	})
}
