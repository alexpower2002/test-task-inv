package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	KafkaBrokers  []string
	KafkaTopic    string
	KafkaGroupID  string
	DatabaseURL   string
	MaxRetries    int
	BaseBackoffMs int
}

func Load() (*Config, error) {
	broker := os.Getenv("KAFKA_BROKER")
	if broker == "" {
		return nil, fmt.Errorf("KAFKA_BROKER is required")
	}

	topic := os.Getenv("KAFKA_TOPIC")
	if topic == "" {
		return nil, fmt.Errorf("KAFKA_TOPIC is required")
	}

	groupID := os.Getenv("KAFKA_GROUP_ID")
	if groupID == "" {
		return nil, fmt.Errorf("KAFKA_GROUP_ID is required")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	maxRetriesStr := os.Getenv("MAX_RETRIES")
	if maxRetriesStr == "" {
		return nil, fmt.Errorf("MAX_RETRIES is required")
	}
	maxRetries, err := strconv.Atoi(maxRetriesStr)
	if err != nil {
		return nil, fmt.Errorf("invalid MAX_RETRIES: %w", err)
	}

	baseBackoffMsStr := os.Getenv("BASE_BACKOFF_MS")
	if baseBackoffMsStr == "" {
		return nil, fmt.Errorf("BASE_BACKOFF_MS is required")
	}
	baseBackoffMs, err := strconv.Atoi(baseBackoffMsStr)
	if err != nil {
		return nil, fmt.Errorf("invalid BASE_BACKOFF_MS: %w", err)
	}

	return &Config{
		KafkaBrokers:  []string{broker},
		KafkaTopic:    topic,
		KafkaGroupID:  groupID,
		DatabaseURL:   dbURL,
		MaxRetries:    maxRetries,
		BaseBackoffMs: baseBackoffMs,
	}, nil
}
