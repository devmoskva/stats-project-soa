package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)


type Config struct {
	GRPCPort string

	ClickHouseAddrs    []string
	ClickHouseDB       string
	ClickHouseUser     string
	ClickHousePassword string

	KafkaBrokers       []string
	KafkaTopics        []string
	KafkaGroupID       string
	KafkaBatchSize     int
	KafkaBatchInterval time.Duration
}


func Load() Config {
	return Config{
		GRPCPort: getenv("GRPC_PORT", "50051"),

		ClickHouseAddrs:    splitCSV(getenv("CLICKHOUSE_ADDRS", "clickhouse:9000")),
		ClickHouseDB:       getenv("CLICKHOUSE_DB", "stats"),
		ClickHouseUser:     getenv("CLICKHOUSE_USER", "default"),
		ClickHousePassword: getenv("CLICKHOUSE_PASSWORD", ""),

		KafkaBrokers:       splitCSV(getenv("KAFKA_BROKERS", "kafka:9092")),
		KafkaTopics:        splitCSV(getenv("KAFKA_TOPICS", "post-events,promo-events")),
		KafkaGroupID:       getenv("KAFKA_GROUP_ID", "stats-service"),
		KafkaBatchSize:     getenvInt("KAFKA_BATCH_SIZE", 500),
		KafkaBatchInterval: getenvDuration("KAFKA_BATCH_INTERVAL", 5*time.Second),
	}
}

func getenv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func getenvDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
