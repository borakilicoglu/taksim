package platform

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Name         string
	Version      string
	Host         string
	Port         int
	RabbitMQURL  string
	DatabaseURL  string
	RedisURL     string
	OTELEndpoint string
}

func LoadConfig(serviceName string, defaultPort int) Config {
	envPrefix := strings.ToUpper(strings.ReplaceAll(serviceName, "-", "_"))

	return Config{
		Name:         serviceName,
		Version:      getenv("TAKSIM_VERSION", "0.1.0"),
		Host:         getenv("HOST", "0.0.0.0"),
		Port:         getenvInt(envPrefix+"_PORT", getenvInt("PORT", defaultPort)),
		RabbitMQURL:  getenv("RABBITMQ_URL", "amqp://guest:guest@rabbitmq:5672/"),
		DatabaseURL:  getenv("DATABASE_URL", "postgresql://taksim:taksim@postgres:5432/taksim"),
		RedisURL:     getenv("REDIS_URL", "redis://redis:6379/0"),
		OTELEndpoint: getenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://otel-collector:4318"),
	}
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
