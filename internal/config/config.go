package config

import (
	"os"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
)

type Config struct {
	HTTP         HTTPConfig
	Metrics      MetricsConfig
	Health       HealthConfig
	Postgres     PostgresConfig
	OrderService OrderServiceConfig
	Kafka        KafkaConfig
	Pprof        PprofConfig
}

type PprofConfig struct {
	Host string `validate:"required"`
	Port string `validate:"required"`
}

type HTTPConfig struct {
	Port string `validate:"required"`
}

type MetricsConfig struct {
	Port string `validate:"required"`
}

type HealthConfig struct {
	Port string `validate:"required"`
}

type PostgresConfig struct {
	Host     string `validate:"required"`
	Port     string `validate:"required"`
	User     string `validate:"required"`
	Password string `validate:"required"`
	DB       string `validate:"required"`
}

type OrderServiceConfig struct {
	URL          string        `validate:"required"`
	PollInterval time.Duration `validate:"required"`
}

type KafkaConfig struct {
	Brokers  []string `validate:"required,min=1"`
	Topic    string   `validate:"required"`
	DLQTopic string   `validate:"required"`
	GroupID  string   `validate:"required"`
}

func Load() (Config, error) {
	orderPollInterval, err := time.ParseDuration(getEnv("ORDER_POLL_INTERVAL", "5s"))
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		HTTP: HTTPConfig{
			Port: getEnv("PORT", "3000"),
		},
		Pprof: PprofConfig{
			Host: getEnv("PPROF_HOST", "127.0.0.1"),
			Port: getEnv("PPROF_PORT", "6060"),
		},
		Metrics: MetricsConfig{
			Port: getEnv("METRICS_PORT", "9091"),
		},
		Health: HealthConfig{
			Port: getEnv("HEALTH_PORT", "9093"),
		},
		Postgres: PostgresConfig{
			Host:     os.Getenv("POSTGRES_HOST"),
			Port:     os.Getenv("POSTGRES_PORT"),
			User:     os.Getenv("POSTGRES_USER"),
			Password: os.Getenv("POSTGRES_PASSWORD"),
			DB:       os.Getenv("POSTGRES_DB"),
		},
		OrderService: OrderServiceConfig{
			URL:          getEnv("ORDER_SERVICE_URL", "http://localhost:8080"),
			PollInterval: orderPollInterval,
		},
		Kafka: KafkaConfig{
			Brokers:  strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ","),
			Topic:    getEnv("KAFKA_ORDER_EVENTS_TOPIC", "order-events"),
			DLQTopic: getEnv("KAFKA_ORDER_EVENTS_DLQ_TOPIC", "order-events-dlq"),
			GroupID:  getEnv("KAFKA_CONSUMER_GROUP", "service-courier"),
		},
	}

	validate := validator.New()
	if err := validate.Struct(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
