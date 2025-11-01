package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kart-challenge/internal/config"
	"kart-challenge/internal/data"
	"kart-challenge/internal/logging"
	"kart-challenge/internal/repository"
	"kart-challenge/internal/service/pricing"
	httptransport "kart-challenge/internal/transport/http"
)

func main() {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	logger := logging.New()
	logger.Info("config_loaded", "port", cfg.Port, "coupon_files", len(cfg.CouponFiles))

	// dependencies
	prodRepo := repository.NewInMemoryProductRepository(data.DefaultProducts())

	priceSvc := pricing.New(prodRepo)
	mux := httptransport.NewMux(logger, prodRepo, priceSvc, cfg.APIKey)
	addr := fmt.Sprintf(":%d", cfg.Port)
	srv := &http.Server{Addr: addr, Handler: mux}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("server_starting", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server_error", slog.Any("err", err))
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server_shutdown_error", slog.Any("err", err))
		os.Exit(1)
	}
	logger.Info("server_stopped")
}
