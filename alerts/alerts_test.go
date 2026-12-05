package alerts

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"app/models"
)

type recorder struct {
	mu     sync.Mutex
	bodies []map[string]any
	status int
}

func (r *recorder) server() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		data, _ := io.ReadAll(req.Body)
		var body map[string]any
		_ = json.Unmarshal(data, &body)

		r.mu.Lock()
		r.bodies = append(r.bodies, body)
		r.mu.Unlock()

		if r.status != 0 {
			w.WriteHeader(r.status)
		}
	}))
}

func channel(kind, url string) models.AlertChannel {
	cfg, _ := json.Marshal(map[string]any{"url": url})
	return models.AlertChannel{Name: "test", Kind: kind, Config: string(cfg), Enabled: true}
}

func TestSendDiscord(t *testing.T) {
	rec := &recorder{}
	server := rec.server()
	defer server.Close()

	result := Send(context.Background(), channel("discord", server.URL), "🔴 down", "details")
	if !result.OK {
		t.Fatalf("result = %+v", result)
	}
	if got := rec.bodies[0]["content"]; got != "**🔴 down**\ndetails" {
		t.Errorf("content = %q", got)
	}
}

func TestSendSlack(t *testing.T) {
	rec := &recorder{}
	server := rec.server()
	defer server.Close()

	result := Send(context.Background(), channel("slack", server.URL), "Title", "Body")
	if !result.OK {
		t.Fatalf("result = %+v", result)
	}
	if got := rec.bodies[0]["text"]; got != "*Title*\nBody" {
		t.Errorf("text = %q", got)
	}
}

func TestSendNtfy(t *testing.T) {
	rec := &recorder{}
	server := rec.server()
	defer server.Close()

	result := Send(context.Background(), channel("ntfy", server.URL+"/alerts/"), "Title", "Body")
	if !result.OK {
		t.Fatalf("result = %+v", result)
	}
	body := rec.bodies[0]
	if body["title"] != "Title" || body["message"] != "Body" || body["priority"] != float64(4) {
		t.Errorf("body = %v", body)
	}
	if tags, _ := body["tags"].([]any); len(tags) != 1 || tags[0] != "warning" {
		t.Errorf("tags = %v", body["tags"])
	}
}

func TestSendTelegram(t *testing.T) {
	rec := &recorder{}
	server := rec.server()
	defer server.Close()

	cfg, _ := json.Marshal(map[string]any{"url": server.URL, "chat_id": "-100123"})
	ch := models.AlertChannel{Name: "tg", Kind: "telegram", Config: string(cfg), Enabled: true}

	result := Send(context.Background(), ch, "Title", "Body")
	if !result.OK {
		t.Fatalf("result = %+v", result)
	}
	if rec.bodies[0]["chat_id"] != "-100123" || rec.bodies[0]["text"] != "Title\nBody" {
		t.Errorf("body = %v", rec.bodies[0])
	}
}

func TestSendTelegramNeedsChatID(t *testing.T) {
	result := Send(context.Background(), channel("telegram", "https://example.invalid"), "t", "m")
	if result.OK || result.Error != "telegram channel has no chat_id" {
		t.Errorf("result = %+v", result)
	}
}

func TestSendErrors(t *testing.T) {
	rec := &recorder{status: http.StatusInternalServerError}
	server := rec.server()
	defer server.Close()

	result := Send(context.Background(), channel("discord", server.URL), "t", "m")
	if result.OK || result.Error != "HTTP 500" {
		t.Errorf("500 result = %+v", result)
	}

	bad := models.AlertChannel{Name: "bad", Kind: "discord", Config: "not-json"}
	if result := Send(context.Background(), bad, "t", "m"); result.OK || result.Error != "invalid channel config" {
		t.Errorf("bad config = %+v", result)
	}

	noURL := models.AlertChannel{Name: "empty", Kind: "discord", Config: "{}"}
	if result := Send(context.Background(), noURL, "t", "m"); result.OK || result.Error != "channel has no url" {
		t.Errorf("no url = %+v", result)
	}
}
