package alerts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

type SendResult struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// Send delivers one alert to one channel. Channel kinds and payload shapes
// match fleet-hub: discord, slack, ntfy, telegram, and a generic webhook.
func Send(ctx context.Context, channel models.AlertChannel, title, message string) SendResult {
	var cfg map[string]any
	if err := json.Unmarshal([]byte(channel.Config), &cfg); err != nil {
		return SendResult{Error: "invalid channel config"}
	}
	url, _ := cfg["url"].(string)
	if url == "" {
		return SendResult{Error: "channel has no url"}
	}

	switch channel.Kind {
	case "discord":
		return post(ctx, url, map[string]any{"content": "**" + title + "**\n" + message})
	case "ntfy":
		return post(ctx, strings.TrimSuffix(url, "/"), map[string]any{
			"title":    title,
			"message":  message,
			"priority": 4,
			"tags":     []string{"warning"},
		})
	case "slack":
		return post(ctx, url, map[string]any{"text": "*" + title + "*\n" + message})
	case "telegram":
		chatID, _ := cfg["chat_id"].(string)
		if chatID == "" {
			return SendResult{Error: "telegram channel has no chat_id"}
		}
		// Plain text: titles/messages contain emoji and newlines, no markdown
		// parsing, so nothing needs escaping...
		return post(ctx, url, map[string]any{"chat_id": chatID, "text": title + "\n" + message})
	default:
		return post(ctx, url, map[string]any{
			"title":   title,
			"message": message,
			"source":  "fleet",
			"ts":      date.Now(ctx).Unix(),
		})
	}
}

func post(ctx context.Context, url string, body any) SendResult {
	data, err := json.Marshal(body)
	if err != nil {
		return SendResult{Error: err.Error()}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return SendResult{Error: truncate(err.Error(), 300)}
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return SendResult{Error: truncate(err.Error(), 300)}
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return SendResult{Error: fmt.Sprintf("HTTP %d", resp.StatusCode)}
	}

	return SendResult{OK: true}
}

// Dispatch sends an alert to every enabled channel in parallel and records
// one alert_events row per channel. It returns the enabled channel count.
func Dispatch(ctx context.Context, title, message string, ruleID *int64) (int, error) {
	channels, err := model.Query[models.AlertChannel]().WhereEq("enabled", true).Get(ctx)
	if err != nil {
		return 0, err
	}
	if len(channels) == 0 {
		return 0, nil
	}

	results := make([]SendResult, len(channels))
	var wg sync.WaitGroup
	for i, channel := range channels {
		wg.Add(1)
		go func(slot int, ch models.AlertChannel) {
			defer wg.Done()
			results[slot] = Send(ctx, ch, title, message)
		}(i, channel)
	}
	wg.Wait()

	now := date.Now(ctx).Unix()
	for i, channel := range channels {
		event := models.AlertEvent{
			RuleID:  ruleID,
			Subject: channel.Name,
			Message: title,
			TS:      now,
			OK:      results[i].OK,
		}
		if results[i].Error != "" {
			msg := results[i].Error
			event.Error = &msg
		}
		if err := model.Create(ctx, &event); err != nil {
			return len(channels), err
		}
	}

	return len(channels), nil
}

func truncate(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}

	return string(runes[:maxRunes])
}
