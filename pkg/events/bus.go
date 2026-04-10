package events

import (
	"sync"
)

const historySize = 1000

type EventBus struct {
	subscribers map[string]chan Event
	mu          sync.RWMutex
	history     []Event
	historyMu   sync.RWMutex
}

func NewEventBus() *EventBus {
	return &EventBus{
		subscribers: make(map[string]chan Event),
		history:     make([]Event, 0, historySize),
	}
}

func (eb *EventBus) Subscribe(id string) chan Event {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	ch := make(chan Event, 256)
	eb.subscribers[id] = ch
	return ch
}

func (eb *EventBus) Unsubscribe(id string) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	if ch, ok := eb.subscribers[id]; ok {
		close(ch)
		delete(eb.subscribers, id)
	}
}

func (eb *EventBus) Publish(event Event) {
	eb.historyMu.Lock()
	if len(eb.history) >= historySize {
		eb.history = eb.history[1:]
	}
	eb.history = append(eb.history, event)
	eb.historyMu.Unlock()

	eb.mu.RLock()
	defer eb.mu.RUnlock()
	for _, ch := range eb.subscribers {
		select {
		case ch <- event:
		default:
		}
	}
}

func (eb *EventBus) History(n int) []Event {
	eb.historyMu.RLock()
	defer eb.historyMu.RUnlock()
	if n > len(eb.history) {
		n = len(eb.history)
	}
	result := make([]Event, n)
	copy(result, eb.history[len(eb.history)-n:])
	return result
}
