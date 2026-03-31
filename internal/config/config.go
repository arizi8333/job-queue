package config

import (
	"os"
	"strconv"
)

type Config struct {
	RedisAddr    string
	APIPort      string
	QueueName    string
	DLQName      string
	ScheduledKey string
	MaxRetries   int
	APIKey       string
}

func Load() *Config {
	return &Config{
		RedisAddr:    getEnv("REDIS_ADDR", "localhost:6379"),
		APIPort:      getEnv("API_PORT", "8081"),
		QueueName:    getEnv("QUEUE_NAME", "jobs"),
		DLQName:      getEnv("DLQ_NAME", "jobs_dlq"),
		ScheduledKey: getEnv("SCHEDULED_KEY", "jobs_scheduled"),
		MaxRetries:   getEnvInt("MAX_RETRIES", 3),
		APIKey:       getEnv("API_KEY", "secret-key"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value, ok := os.LookupEnv(key); ok {
		if val, err := strconv.Atoi(value); err == nil {
			return val
		}
	}
	return fallback
}
