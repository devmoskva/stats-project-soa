package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	statspb "github.com/example/stats-project/proto"
	"github.com/example/stats-project/stats-service/internal/config"
	"github.com/example/stats-project/stats-service/internal/consumer"
	"github.com/example/stats-project/stats-service/internal/repository"
	"github.com/example/stats-project/stats-service/internal/server"
	"github.com/example/stats-project/stats-service/internal/service"
)

func main() {
	logger := log.New(os.Stdout, "[stats] ", log.LstdFlags|log.Lmicroseconds)

	cfg := config.Load()
	logger.Printf("starting stats service: grpc=%s ch=%v topics=%v",
		cfg.GRPCPort, cfg.ClickHouseAddrs, cfg.KafkaTopics)

	
	repo, err := connectRepoWithRetry(cfg, logger)
	if err != nil {
		logger.Fatalf("clickhouse connect: %v", err)
	}
	defer repo.Close()

	svc := service.New(repo)
	grpcSrv := grpc.NewServer()
	statspb.RegisterStatsServiceServer(grpcSrv, server.New(svc))

	
	cons, err := consumer.New(consumer.Config{
		Brokers:       cfg.KafkaBrokers,
		Topics:        cfg.KafkaTopics,
		GroupID:       cfg.KafkaGroupID,
		BatchSize:     cfg.KafkaBatchSize,
		BatchInterval: cfg.KafkaBatchInterval,
	}, repo, logger)
	if err != nil {
		logger.Fatalf("consumer init: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		logger.Printf("consumer: starting")
		if err := cons.Run(ctx); err != nil && err != context.Canceled {
			logger.Printf("consumer: stopped: %v", err)
		}
	}()

	
	listener, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		logger.Fatalf("grpc listen: %v", err)
	}

	go func() {
		logger.Printf("grpc: listening on :%s", cfg.GRPCPort)
		if err := grpcSrv.Serve(listener); err != nil {
			logger.Printf("grpc serve: %v", err)
		}
	}()

	
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	logger.Printf("shutdown signal received")
	cancel()
	grpcSrv.GracefulStop()
	logger.Printf("shutdown complete")
}

func connectRepoWithRetry(cfg config.Config, logger *log.Logger) (repository.Repository, error) {
	var lastErr error
	for i := 0; i < 10; i++ {
		repo, err := repository.New(repository.Config{
			Addrs:    cfg.ClickHouseAddrs,
			Database: cfg.ClickHouseDB,
			Username: cfg.ClickHouseUser,
			Password: cfg.ClickHousePassword,
		})
		if err == nil {
			return repo, nil
		}
		lastErr = err
		logger.Printf("clickhouse connect failed (attempt %d/10): %v", i+1, err)
		time.Sleep(3 * time.Second)
	}
	return nil, lastErr
}
