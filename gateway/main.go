package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/yu/gateway/internal/cache"
	"github.com/yu/gateway/internal/client"
	"github.com/yu/gateway/internal/config"
	"github.com/yu/gateway/internal/handler"
	"github.com/yu/gateway/internal/middleware"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.LoadConfig()

	c, err := cache.NewRedisCache(cfg.RedisURL)
	if err != nil {
		slog.Error("Failed to connect to Redis", "error", err)
		os.Exit(1)
	}

	ragClient := client.NewRAGClient(cfg.RAGServiceURL)
	ragHandler := handler.NewRAGHandler(c, ragClient)

	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(60 * time.Second))
	r.Use(middleware.RateLimiter(c, 100, 1*time.Minute))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	r.Group(func(r chi.Router) {
		r.Use(middleware.JWTValidator(cfg.JWTSecret))
		r.Post("/api/v1/ask", ragHandler.HandleAsk)
	})

	slog.Info("Starting Gateway server", "port", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		slog.Error("Server failed", "error", err)
		os.Exit(1)
	}
}
