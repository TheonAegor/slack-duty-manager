package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Debug             bool   `json:"debug"`
	SlackBotToken     string `json:"slack_bot_token"`
	SlackAppToken     string `json:"slack_app_token"`
	UsergroupHandle   string `json:"usergroup_handle"`
	NotifyChannelID   string `json:"notify_channel_id"`
	DailyRotationHour int    `json:"daily_rotation_hour"`
}

func Load() (*Config, error) {
	// Сначала пытаемся загрузить из переменных окружения
	config := &Config{
		SlackBotToken:     os.Getenv("SLACK_BOT_TOKEN"),
		SlackAppToken:     os.Getenv("SLACK_APP_TOKEN"),
		UsergroupHandle:   getEnvOrDefault("USERGROUP_HANDLE", "employees-on-call"),
		NotifyChannelID:   os.Getenv("NOTIFY_CHANNEL_ID"),
		DailyRotationHour: getEnvIntOrDefault("DAILY_ROTATION_HOUR", 9),
	}

	// Если основные токены не найдены, пытаемся загрузить из файла
	if config.SlackBotToken == "" || config.SlackAppToken == "" {
		if err := loadFromFile(config, "config/config.json"); err != nil {
			return nil, fmt.Errorf("не удалось загрузить конфигурацию: %v", err)
		}
	}

	// Валидация
	if config.SlackBotToken == "" {
		return nil, fmt.Errorf("SLACK_BOT_TOKEN не указан")
	}
	if config.SlackAppToken == "" {
		return nil, fmt.Errorf("SLACK_APP_TOKEN не указан")
	}

	return config, nil
}

func loadFromFile(config *Config, filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	return decoder.Decode(config)
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
