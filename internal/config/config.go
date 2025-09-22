package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Структура для хранения конфигурационных параметров приложения
type Config struct {
	BotToken    string
	DatabaseURL string
}

// Загружает конфигурацию из env
func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		return nil, err
	}

	return &Config{
		BotToken:    getEnv("BOT_TOKEN", ""),
		DatabaseURL: getEnv("DATABASE_URL", ""),
	}, nil
}

// Вспомогательная функция для LoadConfig
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
