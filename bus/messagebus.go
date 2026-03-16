package bus

import (
	"sync"
)

type Message struct {
	Topic   string
	Payload interface{}
}

type Subscriber struct {
	Topic    string
	Handler  func(Message)
	Messages chan Message
}

type MessageBus struct {
	mu          sync.RWMutex
	subscribers map[string][]*Subscriber
}

func New() *MessageBus {
	return &MessageBus{
		subscribers: make(map[string][]*Subscriber),
	}
}

func (b *MessageBus) Subscribe(topic string, handler func(Message)) *Subscriber {
	b.mu.Lock()
	defer b.mu.Unlock()

	sub := &Subscriber{
		Topic:    topic,
		Handler:  handler,
		Messages: make(chan Message, 100),
	}

	b.subscribers[topic] = append(b.subscribers[topic], sub)
	go func() {
		for msg := range sub.Messages {
			sub.Handler(msg)
		}
	}()

	return sub
}

func (b *MessageBus) Unsubscribe(sub *Subscriber) {
	b.mu.Lock()
	defer b.mu.Unlock()

	subs := b.subscribers[sub.Topic]
	for i, s := range subs {
		if s == sub {
			subs = append(subs[:i], subs[i+1:]...)
			break
		}
	}
	b.subscribers[sub.Topic] = subs
	close(sub.Messages)
}

func (b *MessageBus) Publish(topic string, payload interface{}) {
	msg := Message{Topic: topic, Payload: payload}

	b.mu.RLock()
	subs := make([]*Subscriber, 0)
	if s, ok := b.subscribers[topic]; ok {
		subs = make([]*Subscriber, len(s))
		copy(subs, s)
	}
	b.mu.RUnlock()

	for _, sub := range subs {
		select {
		case sub.Messages <- msg:
		default:
		}
	}
}

func (b *MessageBus) PublishToAll(payload interface{}) {
	b.mu.RLock()
	allSubs := make([]*Subscriber, 0)
	for _, subs := range b.subscribers {
		allSubs = append(allSubs, subs...)
	}
	b.mu.RUnlock()

	msg := Message{Payload: payload}
	for _, sub := range allSubs {
		msg.Topic = sub.Topic
		select {
		case sub.Messages <- msg:
		default:
		}
	}
}
