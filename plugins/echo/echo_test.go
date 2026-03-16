package plugins

import (
	"github.com/sathyabhat/murdermittens/agent"
	"github.com/sathyabhat/murdermittens/bus"
	"github.com/sathyabhat/murdermittens/telegram"
	"sync"
	"testing"
	"time"
)

type mockTelegramHandler struct {
	mu       sync.Mutex
	messages []sentMessage
}

type sentMessage struct {
	chatID           int64
	text             string
	replyToMessageID int64
}

func (m *mockTelegramHandler) SendMessage(chatID int64, text string, replyToMessageID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, sentMessage{
		chatID:           chatID,
		text:             text,
		replyToMessageID: replyToMessageID,
	})
	return nil
}

func (m *mockTelegramHandler) getMessages() []sentMessage {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.messages
}

func TestEchoAgent_Name(t *testing.T) {
	b := bus.New()
	handler := &mockTelegramHandler{}
	ag := NewEchoAgent(b, handler)

	if ag.Name() != "echo" {
		t.Errorf("Expected name 'echo', got '%s'", ag.Name())
	}
}

func TestEchoAgent_Health(t *testing.T) {
	b := bus.New()
	handler := &mockTelegramHandler{}
	ag := NewEchoAgent(b, handler)

	if ag.Health() != agent.HealthStatusHealthy {
		t.Error("Expected healthy status")
	}
}

func TestEchoAgent_Tick(t *testing.T) {
	b := bus.New()
	handler := &mockTelegramHandler{}
	ag := NewEchoAgent(b, handler)

	before := ag.LastTick()
	time.Sleep(10 * time.Millisecond)
	ag.Tick()
	after := ag.LastTick()

	if !after.After(before) {
		t.Error("Expected LastTick to update after Tick")
	}
}

func TestEchoAgent_RepliesToMessage(t *testing.T) {
	b := bus.New()
	handler := &mockTelegramHandler{}
	ag := NewEchoAgent(b, handler)

	ag.Start()

	time.Sleep(50 * time.Millisecond)

	b.Publish("telegram.message", telegram.TelegramMessage{
		MessageID: 123,
		ChatID:    -1001234567890,
		Text:      "Hello from user",
		UserID:    456,
		Username:  "testuser",
	})

	time.Sleep(200 * time.Millisecond)

	messages := handler.getMessages()
	if len(messages) != 1 {
		t.Fatalf("Expected 1 message, got %d", len(messages))
	}

	if messages[0].text != "Hello from user" {
		t.Errorf("Expected 'Hello from user', got '%s'", messages[0].text)
	}
	if messages[0].replyToMessageID != 123 {
		t.Errorf("Expected reply to message 123, got %d", messages[0].replyToMessageID)
	}
	if messages[0].chatID != -1001234567890 {
		t.Errorf("Expected chat ID -1001234567890, got %d", messages[0].chatID)
	}
}

func TestEchoAgent_IgnoresEmptyText(t *testing.T) {
	b := bus.New()
	handler := &mockTelegramHandler{}
	ag := NewEchoAgent(b, handler)

	ag.Start()

	time.Sleep(50 * time.Millisecond)

	b.Publish("telegram.message", telegram.TelegramMessage{
		MessageID: 123,
		ChatID:    -1001234567890,
		Text:      "",
		UserID:    456,
	})

	time.Sleep(200 * time.Millisecond)

	messages := handler.getMessages()
	if len(messages) != 0 {
		t.Errorf("Expected 0 messages for empty text, got %d", len(messages))
	}
}

func TestEchoAgent_IgnoresInvalidPayload(t *testing.T) {
	b := bus.New()
	handler := &mockTelegramHandler{}
	ag := NewEchoAgent(b, handler)

	ag.Start()

	time.Sleep(50 * time.Millisecond)

	b.Publish("telegram.message", "invalid")

	time.Sleep(200 * time.Millisecond)

	messages := handler.getMessages()
	if len(messages) != 0 {
		t.Errorf("Expected 0 messages for invalid payload, got %d", len(messages))
	}
}
