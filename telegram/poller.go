package telegram

import (
	"log"
	"strings"
	"sync"
	"time"

	"github.com/sathyabhat/murdermittens/bus"
)

type Poller struct {
	client       ClientInterface
	botUsername  string
	chatID       int64
	bus          *bus.MessageBus
	mu           sync.RWMutex
	lastUpdateID int64
	stopCh       chan struct{}
	running      bool
	lastPoll     time.Time
}

type ClientInterface interface {
	GetUpdates(offset int64) ([]Update, error)
}

type TelegramMessage struct {
	MessageID int64
	ChatID    int64
	Text      string
	UserID    int64
	Username  string
	TopicID   int64
	TopicName string
}

func NewPoller(client ClientInterface, botUsername string, chatID int64, bus *bus.MessageBus) *Poller {
	return &Poller{
		client:       client,
		botUsername:  botUsername,
		chatID:       chatID,
		bus:          bus,
		lastUpdateID: 0,
		stopCh:       make(chan struct{}),
		running:      false,
	}
}

func (p *Poller) Start(interval time.Duration) {
	p.mu.Lock()
	if p.running {
		p.mu.Unlock()
		return
	}
	p.running = true
	p.mu.Unlock()

	go p.run(interval)
}

func (p *Poller) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.running {
		return
	}
	p.running = false
	close(p.stopCh)
	p.stopCh = make(chan struct{})
}

func (p *Poller) run(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-p.stopCh:
			return
		case <-ticker.C:
			p.poll()
		}
	}
}

func (p *Poller) poll() {
	updates, err := p.client.GetUpdates(p.lastUpdateID)
	if err != nil {
		log.Printf("Error polling Telegram: %v", err)
		return
	}

	p.lastPoll = time.Now()

	for _, update := range updates {
		if update.UpdateID >= p.lastUpdateID {
			p.lastUpdateID = update.UpdateID + 1
		}

		if update.Message == nil {
			continue
		}

		if !p.isRelevantMessage(update.Message) {
			continue
		}

		log.Printf("Received mention from @%s: %s", update.Message.From.Username, update.Message.Text)

		msg := TelegramMessage{
			MessageID: update.Message.MessageID,
			ChatID:    update.Message.Chat.ID,
			Text:      p.stripMention(update.Message.Text),
			UserID:    0,
			Username:  "",
			TopicID:   update.Message.MessageThreadID,
		}

		if update.Message.From != nil {
			msg.UserID = update.Message.From.ID
			msg.Username = update.Message.From.Username
		}

		if update.Message.ForumTopicCreated != nil {
			msg.TopicName = update.Message.ForumTopicCreated.Name
		} else if update.Message.ReplyToMessage != nil && update.Message.ReplyToMessage.ForumTopicCreated != nil {
			msg.TopicName = update.Message.ReplyToMessage.ForumTopicCreated.Name
		}

		log.Printf("Publishing message to bus: %+v", msg)
		p.bus.Publish("telegram.message", msg)
	}
}

func (p *Poller) isRelevantMessage(msg *Message) bool {
	if msg.Chat.ID != p.chatID {
		return false
	}

	if msg.Text == "" {
		return false
	}

	mention := "@" + p.botUsername
	return strings.Contains(msg.Text, mention)
}

func (p *Poller) stripMention(text string) string {
	mention := "@" + p.botUsername
	return strings.ReplaceAll(text, mention, "")
}

func (p *Poller) LastPollTime() time.Time {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.lastPoll
}

func (p *Poller) IsRunning() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.running
}
