package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	RateLimit RateLimitConfig
	Webhook  WebhookConfig
	Session  SessionConfig
	WhatsApp WhatsAppConfig
}

type ServerConfig struct {
	Port string
	Host string
}

type DatabaseConfig struct {
	Host           string
	Port           string
	User           string
	Password       string
	DBName         string
	SSLMode        string
	MaxConnections int
	MaxIdleConns   int
	MaxLifetime    int // in minutes
}

type RateLimitConfig struct {
	MessagesPerMinute int
	WindowMinutes     int
}

type WebhookConfig struct {
	TimeoutSeconds    int
	MaxRetries        int
	RetryDelaySeconds int
}

type SessionConfig struct {
	EncryptionKey string
}

type WhatsAppConfig struct {
	LogLevel string
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
		},
		Database: DatabaseConfig{
			Host:           getEnv("DB_HOST", "localhost"),
			Port:           getEnv("DB_PORT", "5432"),
			User:           getEnv("DB_USER", "wagateway"),
			Password:       getEnv("DB_PASSWORD", "wagateway123"),
			DBName:         getEnv("DB_NAME", "wagateway"),
			SSLMode:        getEnv("DB_SSLMODE", "disable"),
			MaxConnections: getEnvAsInt("DB_MAX_CONNECTIONS", 25),
			MaxIdleConns:   getEnvAsInt("DB_MAX_IDLE_CONNECTIONS", 5),
			MaxLifetime:    getEnvAsInt("DB_MAX_LIFETIME_MINUTES", 30),
		},
		RateLimit: RateLimitConfig{
			MessagesPerMinute: getEnvAsInt("RATE_LIMIT_MESSAGES_PER_MINUTE", 100),
			WindowMinutes:     getEnvAsInt("RATE_LIMIT_WINDOW_MINUTES", 1),
		},
		Webhook: WebhookConfig{
			TimeoutSeconds:    getEnvAsInt("WEBHOOK_TIMEOUT_SECONDS", 10),
			MaxRetries:        getEnvAsInt("WEBHOOK_MAX_RETRIES", 3),
			RetryDelaySeconds: getEnvAsInt("WEBHOOK_RETRY_DELAY_SECONDS", 5),
		},
		Session: SessionConfig{
			EncryptionKey: getEnv("SESSION_ENCRYPTION_KEY", ""),
		},
		WhatsApp: WhatsAppConfig{
			LogLevel: getEnv("WHATSAPP_LOG_LEVEL", "INFO"),
		},
	}

	// Validate required fields
	if cfg.Session.EncryptionKey == "" {
		return nil, fmt.Errorf("SESSION_ENCRYPTION_KEY is required")
	}

	if len(cfg.Session.EncryptionKey) != 32 {
		return nil, fmt.Errorf("SESSION_ENCRYPTION_KEY must be exactly 32 bytes")
	}

	return cfg, nil
}

// GetDSN returns PostgreSQL connection string
func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode,
	)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}
