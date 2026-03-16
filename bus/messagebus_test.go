package bus

import (
	"sync"
	"testing"
	"time"
)

func TestSubscribe(t *testing.T) {
	bus := New()

	ch := make(chan Message, 1)
	sub := bus.Subscribe("test.topic", func(msg Message) {
		ch <- msg
	})

	if sub == nil {
		t.Error("Subscribe should return a subscriber")
	}

	bus.Unsubscribe(sub)
}

func TestPublish(t *testing.T) {
	bus := New()

	received := make(chan Message, 1)
	bus.Subscribe("test.topic", func(msg Message) {
		received <- msg
	})

	bus.Publish("test.topic", "test payload")

	select {
	case msg := <-received:
		if msg.Topic != "test.topic" {
			t.Errorf("Expected topic 'test.topic', got '%s'", msg.Topic)
		}
		if msg.Payload != "test payload" {
			t.Errorf("Expected payload 'test payload', got '%v'", msg.Payload)
		}
	case <-time.After(time.Second):
		t.Error("Timed out waiting for message")
	}
}

func TestUnsubscribe(t *testing.T) {
	bus := New()

	ch := make(chan Message, 1)
	sub := bus.Subscribe("test.topic", func(msg Message) {
		ch <- msg
	})

	bus.Unsubscribe(sub)

	bus.Publish("test.topic", "test payload")

	select {
	case <-ch:
		t.Error("Should not receive message after unsubscribe")
	case <-time.After(500 * time.Millisecond):
	}
}

func TestMultipleSubscribers(t *testing.T) {
	bus := New()

	count1 := make(chan int, 1)
	count2 := make(chan int, 1)

	bus.Subscribe("test.topic", func(msg Message) {
		count1 <- 1
	})
	bus.Subscribe("test.topic", func(msg Message) {
		count2 <- 1
	})

	bus.Publish("test.topic", "test")

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		select {
		case <-count1:
		case <-time.After(time.Second):
			t.Error("Subscriber 1 timed out")
		}
	}()

	go func() {
		defer wg.Done()
		select {
		case <-count2:
		case <-time.After(time.Second):
			t.Error("Subscriber 2 timed out")
		}
	}()

	wg.Wait()
}

func TestPublishToAll(t *testing.T) {
	bus := New()

	received := make(chan Message, 1)
	bus.Subscribe("topic1", func(msg Message) {
		received <- msg
	})
	bus.Subscribe("topic2", func(msg Message) {
		received <- msg
	})

	bus.PublishToAll("broadcast")

	timeout := time.After(time.Second)
	count := 0
	for i := 0; i < 2; i++ {
		select {
		case <-received:
			count++
		case <-timeout:
			break
		}
	}

	if count != 2 {
		t.Errorf("Expected 2 messages, got %d", count)
	}
}
