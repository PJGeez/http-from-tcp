package pubsub

import (
	"encoding/json"
	"sync"
	"time"
)

// video ingestion job event
type VideoUploadEvent struct {
	ID         string    `json:"id"`
	Filename   string    `json:"filename"`
	RawPath    string    `json:"raw_path"`
	SizeBytes  int64     `json:"size_bytes"`
	UploadedAt time.Time `json:"uploaded_at"`
	Status     string    `json:"status"`
}

type HandlerFunc func(event VideoUploadEvent) error

type EventBus struct {
	subscribers map[string][]HandlerFunc
	mu          sync.RWMutex
}

func NewEventBus() *EventBus {
	return &EventBus{
		subscribers: make(map[string][]HandlerFunc),
	}
}

var defaultBus = NewEventBus()

func Default() *EventBus {
	return defaultBus
}

func (eb *EventBus) Subscribe(topic string, handler HandlerFunc) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.subscribers[topic] = append(eb.subscribers[topic], handler)
}


func (eb *EventBus) Publish(topic string, event VideoUploadEvent) {
	eb.mu.RLock()
	handlers, exists := eb.subscribers[topic]
	eb.mu.RUnlock()

	if !exists {
		return
	}

	for _, handler := range handlers {
		go func(h HandlerFunc) {
			_ = h(event)
		}(handler)
	}
}

func (e VideoUploadEvent) ToJSON() []byte {
	b, _ := json.Marshal(e)
	return b
}
