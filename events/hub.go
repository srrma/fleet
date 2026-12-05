package events

import (
	"encoding/json"
	"sync"
)

// Event is one broadcast to SSE subscribers: the fleet-hub event type plus
// its JSON payload, framed by the SSE handler.
type Event struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// Hub fans broadcasts out to in-memory subscribers. A subscriber whose
// buffer fills is dropped rather than blocking the broadcaster.
type Hub struct {
	mu      sync.Mutex
	clients map[int64]chan Event
	nextID  int64
}

func NewHub() *Hub {
	return &Hub{clients: map[int64]chan Event{}}
}

func (h *Hub) Subscribe() (int64, <-chan Event) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.nextID++
	id := h.nextID
	ch := make(chan Event, 64)
	h.clients[id] = ch

	return id, ch
}

func (h *Hub) Unsubscribe(id int64) {
	h.mu.Lock()
	ch := h.clients[id]
	delete(h.clients, id)
	h.mu.Unlock()

	if ch != nil {
		close(ch)
	}
}

func (h *Hub) Broadcast(eventType string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	event := Event{Type: eventType, Data: data}

	h.mu.Lock()
	targets := make(map[int64]chan Event, len(h.clients))
	for id, ch := range h.clients {
		targets[id] = ch
	}
	h.mu.Unlock()

	for id, ch := range targets {
		select {
		case ch <- event:
		default:
			h.Unsubscribe(id)
		}
	}
}

func (h *Hub) Clients() int {
	h.mu.Lock()
	defer h.mu.Unlock()

	return len(h.clients)
}

func (h *Hub) Close() {
	h.mu.Lock()
	chans := make([]chan Event, 0, len(h.clients))
	for id, ch := range h.clients {
		chans = append(chans, ch)
		delete(h.clients, id)
	}
	h.mu.Unlock()

	for _, ch := range chans {
		close(ch)
	}
}
