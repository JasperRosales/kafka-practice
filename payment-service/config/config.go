package config

import "os"

// Config holds all configuration for the service
type Config struct {
	ServerPort    string
	DatabaseURL   string
	KafkaBroker   string
	ConsumerGroup string
}

// Load loads configuration from environment variables
func Load() *Config {
	return &Config{
		ServerPort:    getEnv("SERVER_PORT", "8082"),
		DatabaseURL:   getEnv("DATABASE_URL", "payment-service.db"),
		KafkaBroker:   getEnv("KAFKA_BROKER", "localhost:9092"),
		ConsumerGroup: getEnv("CONSUMER_GROUP", "payment-service"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
