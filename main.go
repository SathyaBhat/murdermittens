package main

import (
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/sathyabhat/murdermittens/agent"
	"github.com/sathyabhat/murdermittens/api"
	"github.com/sathyabhat/murdermittens/bus"
	"github.com/sathyabhat/murdermittens/config"
	pluginsEcho "github.com/sathyabhat/murdermittens/plugins/echo"
	"github.com/sathyabhat/murdermittens/telegram"
)

func main() {
	cfg := config.Load()

	if cfg.TelegramBotToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is required")
	}
	if cfg.TelegramChatID == "" {
		log.Fatal("TELEGRAM_CHAT_ID is required")
	}

	chatID, err := strconv.ParseInt(cfg.TelegramChatID, 10, 64)
	if err != nil {
		log.Fatalf("Invalid TELEGRAM_CHAT_ID: %v", err)
	}

	registry := agent.NewRegistry()
	messageBus := bus.New()

	telegramClient := telegram.NewClient(cfg.TelegramBotToken)

	telegramPoller := telegram.NewPoller(telegramClient, cfg.BotUsername, chatID, messageBus)
	telegramAgent := NewTelegramAgent(telegramPoller, telegramClient, registry, cfg)
	registry.Register(telegramAgent)

	echoAgent := pluginsEcho.NewEchoAgent(messageBus, telegramClient)
	echoAgent.Start()
	registry.Register(echoAgent)

	runner := agent.NewRunner(registry, cfg.PollInterval)
	runner.Start()

	telegramPoller.Start(cfg.PollInterval)

	go func() {
		server := api.NewServer(":8080", registry)
		if err := server.Start(); err != nil {
			log.Printf("API server error: %v", err)
		}
	}()

	log.Println("Murdermittens started")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("Shutting down...")
	telegramPoller.Stop()
	runner.Stop()
	log.Println("Stopped")
}

type TelegramAgent struct {
	name     string
	poller   *telegram.Poller
	client   *telegram.Client
	registry *agent.Registry
	config   *config.Config
}

func NewTelegramAgent(poller *telegram.Poller, client *telegram.Client, registry *agent.Registry, cfg *config.Config) *TelegramAgent {
	return &TelegramAgent{
		name:     "telegram",
		poller:   poller,
		client:   client,
		registry: registry,
		config:   cfg,
	}
}

func (t *TelegramAgent) Name() string {
	return t.name
}

func (t *TelegramAgent) Tick() error {
	return nil
}

func (t *TelegramAgent) Health() agent.HealthStatus {
	if t.poller.IsRunning() {
		return agent.HealthStatusHealthy
	}
	return agent.HealthStatusUnhealthy
}

func (t *TelegramAgent) LastTick() time.Time {
	return t.poller.LastPollTime()
}
