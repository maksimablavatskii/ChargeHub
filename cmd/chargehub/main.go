package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/maksimablavatskii/ChargeHub/internal/config"
	"github.com/maksimablavatskii/ChargeHub/internal/storage/postgres"
	httptransport "github.com/maksimablavatskii/ChargeHub/internal/transport/http"
)

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	connectCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	pool, err := postgres.NewPool(connectCtx, cfg.DB)
	cancel()

	if err != nil {
		return fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	defer pool.Close()
	log.Println("PostgreSQL connected successfully")

	partnerRepo := postgres.NewPartnerRepository(pool)
	stationRepo := postgres.NewStationRepository(pool)
	connectorRepo := postgres.NewConnectorRepository(pool)

	handler := httptransport.NewHandler(
		partnerRepo,
		stationRepo,
		connectorRepo,
	)

	requestsCtx, cancelRequests := context.WithCancel(context.Background())
	defer cancelRequests()

	server := &http.Server{
		Addr:    fmt.Sprintf(":%v", cfg.HTTPPort),
		Handler: handler,
		BaseContext: func(_ net.Listener) context.Context {
			return requestsCtx
		},
	}

	serverErr := make(chan error, 1)

	go func() {
		serverErr <- server.ListenAndServe()
	}()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer stop()

	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received, stopping HTTP server...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			cancelRequests()

			if closeErr := server.Close(); closeErr != nil {
				log.Printf("force close HTTP server: %v", closeErr)
			}

			return fmt.Errorf("failed to shutdown HTTP server: %w", err)
		}

	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return fmt.Errorf("error listen and serve: %w", err)
	}

	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
