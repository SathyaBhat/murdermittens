package config

import (
	"os"
	"time"
)

type Config struct {
	TelegramBotToken string
	TelegramChatID   string
	PollInterval     time.Duration
	BotUsername      string
}

func Load() *Config {
	pollInterval := 1 * time.Second
	if v := os.Getenv("POLL_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			pollInterval = d
		}
	}

	return &Config{
		TelegramBotToken: os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramChatID:   os.Getenv("TELEGRAM_CHAT_ID"),
		PollInterval:     pollInterval,
		BotUsername:      "KittisMeowBot",
	}
}
