package sse

import "sync"

type Subscriber chan []byte

type Hub struct {
	subscribers map[string]map[Subscriber]struct{}
	mu          sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{subscribers: make(map[string]map[Subscriber]struct{})}
}

func (h *Hub) Subscribe(topic string) Subscriber {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subscribers[topic] == nil {
		h.subscribers[topic] = make(map[Subscriber]struct{})
	}
	ch := make(Subscriber, 16)
	h.subscribers[topic][ch] = struct{}{}
	return ch
}

func (h *Hub) Unsubscribe(topic string, ch Subscriber) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if subs, ok := h.subscribers[topic]; ok {
		delete(subs, ch)
	}
	close(ch)
}

func (h *Hub) Publish(topic string, data []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.subscribers[topic] {
		select {
		case ch <- data:
		default:
		}
	}
}
