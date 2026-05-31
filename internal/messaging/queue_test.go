package messaging

import (
	"testing"
	"time"
)

func TestQueuePublishAndSubscribe(t *testing.T) {
	queue := NewQueue("test", 1)
	defer queue.Close()

	received := make(chan Message, 1)
	queue.Subscribe(func(msg Message) error {
		received <- msg
		return nil
	})

	if err := queue.Publish("hello"); err != nil {
		t.Fatal(err)
	}

	select {
	case msg := <-received:
		if msg.ID != "msg-1" || msg.Body != "hello" {
			t.Fatalf("message = %#v, want msg-1/hello", msg)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for message")
	}
}

func TestQueueReportsFullCapacity(t *testing.T) {
	queue := NewQueue("test", 1)
	defer queue.Close()

	if err := queue.Publish("one"); err != nil {
		t.Fatal(err)
	}
	if err := queue.Publish("two"); err == nil {
		t.Fatal("expected full queue error")
	}
}
