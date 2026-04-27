package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"

	"github.com/example/stats-project/api-service/internal/client"
	"github.com/example/stats-project/api-service/internal/config"
	"github.com/example/stats-project/api-service/internal/handlers"
	"github.com/example/stats-project/api-service/internal/middleware"
)

func main() {
	logger := log.New(os.Stdout, "[api] ", log.LstdFlags|log.Lmicroseconds)

	cfg := config.Load()
	logger.Printf("starting api service: http=:%s stats_grpc=%s", cfg.HTTPPort, cfg.StatsGRPCAddr)

	
	var statsClient *client.StatsClient
	var err error
	for i := 0; i < 10; i++ {
		statsClient, err = client.Dial(cfg.StatsGRPCAddr)
		if err == nil {
			break
		}
		logger.Printf("stats grpc dial failed (attempt %d/10): %v", i+1, err)
		time.Sleep(3 * time.Second)
	}
	if err != nil {
		logger.Fatalf("giving up dialing stats service: %v", err)
	}
	defer statsClient.Close()

	
	router := mux.NewRouter()
	router.Use(middleware.Recover(logger))
	router.Use(middleware.Logging(logger))
	h := handlers.New(statsClient.Client)
	handlers.Register(router, h)

	srv := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
	}

	go func() {
		logger.Printf("http: listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatalf("http serve: %v", err)
		}
	}()

	
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	logger.Printf("shutdown signal received")
	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Printf("http shutdown: %v", err)
	}
	logger.Printf("shutdown complete")
}
