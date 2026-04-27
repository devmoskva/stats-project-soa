package config

import (
	"os"
	"time"
)


type Config struct {
	HTTPPort        string
	StatsGRPCAddr   string
	ShutdownTimeout time.Duration
}


func Load() Config {
	return Config{
		HTTPPort:        getenv("HTTP_PORT", "8080"),
		StatsGRPCAddr:   getenv("STATS_GRPC_ADDR", "stats-service:50051"),
		ShutdownTimeout: 10 * time.Second,
	}
}

func getenv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}
