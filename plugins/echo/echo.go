package plugins

import (
	"log"
	"sync"
	"time"

	"github.com/sathyabhat/murdermittens/agent"
	"github.com/sathyabhat/murdermittens/bus"
	"github.com/sathyabhat/murdermittens/telegram"
)

type TelegramHandler interface {
	SendMessage(chatID int64, text string, replyToMessageID int64) error
}

type EchoAgent struct {
	name     string
	bus      *bus.MessageBus
	handler  TelegramHandler
	lastTick time.Time
	mu       sync.RWMutex
}

func NewEchoAgent(bus *bus.MessageBus, handler TelegramHandler) *EchoAgent {
	return &EchoAgent{
		name:     "echo",
		bus:      bus,
		handler:  handler,
		lastTick: time.Now(),
	}
}

func (e *EchoAgent) Name() string {
	return e.name
}

func (e *EchoAgent) Tick() error {
	e.mu.Lock()
	e.lastTick = time.Now()
	e.mu.Unlock()
	return nil
}

func (e *EchoAgent) Health() agent.HealthStatus {
	return agent.HealthStatusHealthy
}

func (e *EchoAgent) LastTick() time.Time {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.lastTick
}

func (e *EchoAgent) Start() {
	e.bus.Subscribe("telegram.message", e.handleMessage)
}

func (e *EchoAgent) handleMessage(msg bus.Message) {
	telegramMsg, ok := msg.Payload.(telegram.TelegramMessage)
	if !ok {
		return
	}

	if telegramMsg.Text == "" {
		return
	}

	log.Printf("Echo agent handling message: %s", telegramMsg.Text)
	err := e.handler.SendMessage(telegramMsg.ChatID, telegramMsg.Text, telegramMsg.MessageID)
	if err != nil {
		log.Printf("Error sending echo reply: %v", err)
	}
}
