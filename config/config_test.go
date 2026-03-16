package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	os.Unsetenv("TELEGRAM_BOT_TOKEN")
	os.Unsetenv("TELEGRAM_CHAT_ID")
	os.Unsetenv("POLL_INTERVAL")

	cfg := Load()

	if cfg.TelegramBotToken != "" {
		t.Errorf("Expected empty token, got '%s'", cfg.TelegramBotToken)
	}
	if cfg.TelegramChatID != "" {
		t.Errorf("Expected empty chat ID, got '%s'", cfg.TelegramChatID)
	}
	if cfg.PollInterval != 1*time.Second {
		t.Errorf("Expected default poll interval 1s, got %v", cfg.PollInterval)
	}
	if cfg.BotUsername != "KittisMeowBot" {
		t.Errorf("Expected bot username 'KittisMeowBot', got '%s'", cfg.BotUsername)
	}
}

func TestLoadFromEnv(t *testing.T) {
	os.Setenv("TELEGRAM_BOT_TOKEN", "test-token-123")
	os.Setenv("TELEGRAM_CHAT_ID", "-1001234567890")
	os.Setenv("POLL_INTERVAL", "5s")
	defer os.Unsetenv("TELEGRAM_BOT_TOKEN")
	defer os.Unsetenv("TELEGRAM_CHAT_ID")
	defer os.Unsetenv("POLL_INTERVAL")

	cfg := Load()

	if cfg.TelegramBotToken != "test-token-123" {
		t.Errorf("Expected token 'test-token-123', got '%s'", cfg.TelegramBotToken)
	}
	if cfg.TelegramChatID != "-1001234567890" {
		t.Errorf("Expected chat ID '-1001234567890', got '%s'", cfg.TelegramChatID)
	}
	if cfg.PollInterval != 5*time.Second {
		t.Errorf("Expected poll interval 5s, got %v", cfg.PollInterval)
	}
}

func TestLoadInvalidPollInterval(t *testing.T) {
	os.Setenv("POLL_INTERVAL", "invalid")
	defer os.Unsetenv("POLL_INTERVAL")

	cfg := Load()

	if cfg.PollInterval != 1*time.Second {
		t.Errorf("Expected default poll interval 1s for invalid value, got %v", cfg.PollInterval)
	}
}
