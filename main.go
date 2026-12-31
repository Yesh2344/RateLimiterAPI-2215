package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/yourusername/ratelimiterapi/config"
	"github.com/yourusername/ratelimiterapi/handler"
	"github.com/yourusername/ratelimiterapi/middleware"
	"github.com/yourusername/ratelimiterapi/utils"
	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
)
// small cleanup

func main() {
	// Load .env (optional)
	_ = godotenv.Load()

	// Initialize configuration
	if err := config.Load(); err != nil {
		utils.Logger.Fatalf("failed to load configuration: %v", err)
	}

	// Initialize logger based on config
	utils.InitLogger(config.Cfg.Log.Level, config.Cfg.Log.Format)

	// Build router
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logging)
	r.Use(middleware.RateLimiter(config.Cfg.RateLimiter.RPS, config.Cfg.RateLimiter.Burst))

	// Register handlers
	r.Get("/api/resource", handler.Resource)

	// Server setup
	srv := &http.Server{
		Addr:    ":" + config.Cfg.Server.Port,
		Handler: r,
	}

	// Graceful shutdown handling
	go func() {
		utils.Logger.Infof("starting server on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			utils.Logger.Fatalf("listen: %s", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	utils.Logger.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		utils.Logger.Fatalf("server forced to shutdown: %v", err)
	}
	utils.Logger.Info("server exiting")
}