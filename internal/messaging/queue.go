package messaging

import (
	"fmt"
	"log"
	"sync/atomic"
	"time"
)
type Message struct {
	ID        string
	Body      interface{}
	CreatedAt time.Time
}
type Queue struct {
	name     string
	messages chan Message
	msgCount int64
}

func NewQueue(name string, capacity int) *Queue {
	return &Queue{
		name:     name,
		messages: make(chan Message, capacity),
	}
}

func (q *Queue) Publish(body interface{}) error {
	msg := Message{
		ID:        fmt.Sprintf("msg-%d", atomic.AddInt64(&q.msgCount, 1)),
		Body:      body,
		CreatedAt: time.Now(),
	}

	select {
	case q.messages <- msg:
		log.Printf("[Queue:%s] Published %s", q.name, msg.ID)
		return nil
	default:
		return fmt.Errorf("[Queue:%s] is full (capacity exceeded)", q.name)
	}
}

func (q *Queue) Subscribe(handler func(Message) error) {
	go func() {
		log.Printf("[Queue:%s] consumer started", q.name)
		for msg := range q.messages {
			start := time.Now()
			if err := handler(msg); err != nil {
				log.Printf("[Queue:%s] error processing %s: %v", q.name, msg.ID, err)
			} else {
				log.Printf("[Queue:%s] processed %s in %v", q.name, msg.ID, time.Since(start))
			}
		}
	}()
}

func (q *Queue) Pending() int { return len(q.messages) }
func (q *Queue) Name() string { return q.name }
func (q *Queue) Close()       { close(q.messages) }
