package events

import (
	"encoding/json"
	"testing"
)

func TestBroadcastDeliversToSubscribers(t *testing.T) {
	hub := NewHub()
	_, ch := hub.Subscribe()

	hub.Broadcast("host", map[string]any{"hostId": 3})

	select {
	case event := <-ch:
		if event.Type != "host" {
			t.Errorf("Type = %q, want host", event.Type)
		}
		var payload map[string]any
		if err := json.Unmarshal(event.Data, &payload); err != nil {
			t.Fatal(err)
		}
		if payload["hostId"] != float64(3) {
			t.Errorf("payload = %v, want hostId 3", payload)
		}
	default:
		t.Fatal("expected a broadcast event")
	}
}

func TestUnsubscribeClosesChannel(t *testing.T) {
	hub := NewHub()
	id, ch := hub.Subscribe()

	hub.Unsubscribe(id)

	if _, ok := <-ch; ok {
		t.Error("expected closed channel after unsubscribe")
	}
	if hub.Clients() != 0 {
		t.Errorf("Clients() = %d, want 0", hub.Clients())
	}
}

func TestSlowSubscriberIsDropped(t *testing.T) {
	hub := NewHub()
	hub.Subscribe()

	for range 100 {
		hub.Broadcast("host", map[string]any{"hostId": 1})
	}

	if hub.Clients() != 0 {
		t.Errorf("Clients() = %d, want slow subscriber dropped", hub.Clients())
	}
}

func TestCloseClosesAllSubscribers(t *testing.T) {
	hub := NewHub()
	_, ch1 := hub.Subscribe()
	_, ch2 := hub.Subscribe()

	hub.Close()

	for i, ch := range []<-chan Event{ch1, ch2} {
		if _, ok := <-ch; ok {
			t.Errorf("subscriber %d channel still open after Close", i)
		}
	}
}
