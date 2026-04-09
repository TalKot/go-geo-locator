package bootstrap

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"geo-locator/config"
	"geo-locator/database"
	"geo-locator/handler"
	"geo-locator/logger"
	"geo-locator/ratelimit"
	"geo-locator/router"
)

// Run wires all dependencies, starts the HTTP server, and blocks until a
// shutdown signal (SIGINT or SIGTERM) is received.
func Run(log *logger.Logger) {
	cfg, err := config.Load()
	if err != nil {
		log.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	log.Info("configuration loaded",
		"env", cfg.Env,
		"port", cfg.Port,
		"db_type", cfg.DBType,
		"db_path", cfg.DBPath,
		"rate_limit_requests", cfg.RateLimitRequests,
		"rate_limit_window_seconds", int(cfg.RateLimitWindow.Seconds()),
	)

	db, err := database.New(cfg, log)
	if err != nil {
		log.Error("failed to initialize database", "error", err)
		os.Exit(1)
	}

	h := handler.New(db, ratelimit.New(cfg.RateLimitRequests, cfg.RateLimitWindow), log)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router.New(h),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info("server starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	waitForShutdown(srv, log)
}

// waitForShutdown blocks until SIGINT or SIGTERM is received, then gracefully
// drains in-flight requests before returning.
func waitForShutdown(srv *http.Server, log *logger.Logger) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}

	log.Info("server stopped")
}
