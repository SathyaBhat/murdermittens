package telegram

import (
	"github.com/sathyabhat/murdermittens/bus"
	"testing"
	"time"
)

type mockClient struct {
	updates []Update
	err     error
}

func (m *mockClient) GetUpdates(offset int64) ([]Update, error) {
	if m.err != nil {
		return nil, m.err
	}
	var result []Update
	for _, u := range m.updates {
		if u.UpdateID >= offset {
			result = append(result, u)
		}
	}
	return result, nil
}

func (m *mockClient) SendMessage(chatID int64, text string, replyToMessageID int64) error {
	return nil
}

func (m *mockClient) GetMe() (string, error) {
	return "testbot", nil
}

func TestPoller_IsRunning(t *testing.T) {
	client := &mockClient{}
	b := bus.New()
	poller := NewPoller(client, "testbot", -1001234567890, b)

	if poller.IsRunning() {
		t.Error("Expected poller to not be running initially")
	}

	poller.Start(1 * time.Second)
	if !poller.IsRunning() {
		t.Error("Expected poller to be running after Start")
	}

	poller.Stop()
	if poller.IsRunning() {
		t.Error("Expected poller to not be running after Stop")
	}
}

func TestPoller_StartMultiple(t *testing.T) {
	client := &mockClient{}
	b := bus.New()
	poller := NewPoller(client, "testbot", -1001234567890, b)

	poller.Start(1 * time.Second)
	poller.Start(1 * time.Second)

	if !poller.IsRunning() {
		t.Error("Expected poller to be running")
	}

	poller.Stop()
}

func TestPoller_StopMultiple(t *testing.T) {
	client := &mockClient{}
	b := bus.New()
	poller := NewPoller(client, "testbot", -1001234567890, b)

	poller.Start(1 * time.Second)
	poller.Stop()
	poller.Stop()

	if poller.IsRunning() {
		t.Error("Expected poller to not be running")
	}
}

func TestPoller_FiltersByChatID(t *testing.T) {
	client := &mockClient{
		updates: []Update{
			{
				UpdateID: 1,
				Message: &Message{
					MessageID: 1,
					Chat:      Chat{ID: -1001234567891},
					Text:      "@testbot hello",
					From:      &User{ID: 123, Username: "user1"},
				},
			},
		},
	}
	b := bus.New()
	poller := NewPoller(client, "testbot", -1001234567890, b)

	sub := b.Subscribe("telegram.message", func(msg bus.Message) {
		t.Error("Should not receive message from wrong chat")
	})

	poller.Start(1 * time.Second)
	time.Sleep(200 * time.Millisecond)
	poller.Stop()

	b.Unsubscribe(sub)
}

func TestPoller_RequiresMention(t *testing.T) {
	client := &mockClient{
		updates: []Update{
			{
				UpdateID: 1,
				Message: &Message{
					MessageID: 1,
					Chat:      Chat{ID: -1001234567890},
					Text:      "hello world",
					From:      &User{ID: 123, Username: "user1"},
				},
			},
		},
	}
	b := bus.New()
	poller := NewPoller(client, "testbot", -1001234567890, b)

	received := make(chan bool, 1)
	b.Subscribe("telegram.message", func(msg bus.Message) {
		received <- true
	})

	poller.Start(1 * time.Second)
	time.Sleep(200 * time.Millisecond)
	poller.Stop()

	select {
	case <-received:
		t.Error("Should not receive message without mention")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestPoller_ProcessesMention(t *testing.T) {
	client := &mockClient{
		updates: []Update{
			{
				UpdateID: 1,
				Message: &Message{
					MessageID: 1,
					Chat:      Chat{ID: -1001234567890},
					Text:      "@testbot hello from user",
					From:      &User{ID: 123, Username: "user1"},
				},
			},
		},
	}
	b := bus.New()
	poller := NewPoller(client, "testbot", -1001234567890, b)

	received := make(chan bus.Message, 1)
	b.Subscribe("telegram.message", func(msg bus.Message) {
		received <- msg
	})

	poller.Start(100 * time.Millisecond)
	time.Sleep(600 * time.Millisecond)
	poller.Stop()

	select {
	case msg := <-received:
		telegramMsg := msg.Payload.(TelegramMessage)
		if telegramMsg.Text != " hello from user" {
			t.Errorf("Expected stripped text, got '%s'", telegramMsg.Text)
		}
		if telegramMsg.Username != "user1" {
			t.Errorf("Expected username 'user1', got '%s'", telegramMsg.Username)
		}
	case <-time.After(time.Second):
		t.Error("Timed out waiting for message")
	}
}

func TestPoller_ExtractsTopicName(t *testing.T) {
	client := &mockClient{
		updates: []Update{
			{
				UpdateID: 1,
				Message: &Message{
					MessageID:       1,
					Chat:            Chat{ID: -1001234567890},
					Text:            "@testbot hello",
					From:            &User{ID: 123, Username: "user1"},
					MessageThreadID: 5,
					ForumTopicCreated: &ForumTopicCreated{
						Name:      "New Topic",
						IconColor: 16749490,
					},
				},
			},
		},
	}
	b := bus.New()
	poller := NewPoller(client, "testbot", -1001234567890, b)

	received := make(chan bus.Message, 1)
	b.Subscribe("telegram.message", func(msg bus.Message) {
		received <- msg
	})

	poller.Start(100 * time.Millisecond)
	time.Sleep(600 * time.Millisecond)
	poller.Stop()

	select {
	case msg := <-received:
		telegramMsg := msg.Payload.(TelegramMessage)
		if telegramMsg.TopicID != 5 {
			t.Errorf("Expected topic ID 5, got %d", telegramMsg.TopicID)
		}
		if telegramMsg.TopicName != "New Topic" {
			t.Errorf("Expected topic name 'New Topic', got '%s'", telegramMsg.TopicName)
		}
	case <-time.After(time.Second):
		t.Error("Timed out waiting for message")
	}
}
