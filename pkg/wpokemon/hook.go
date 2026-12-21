package wpokemon

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// EventPayload represents a decoupled productivity milestone sent to an optional wpokemon hook.
type EventPayload struct {
	Source    string  `json:"source"`
	Event     string  `json:"event"`
	StudyID   string  `json:"study_id"`
	StudyName string  `json:"study_name"`
	Value     float64 `json:"value,omitempty"`
}

// NotifyAsync dispatches a non-blocking productivity event when hookURL is configured.
func NotifyAsync(hookURL string, payload EventPayload) {
	url := strings.TrimSpace(hookURL)
	if url == "" {
		return
	}
	if payload.Source == "" {
		payload.Source = "wyoloservice2_tower"
	}
	go func() {
		raw, err := json.Marshal(payload)
		if err != nil {
			return
		}
		client := &http.Client{Timeout: 1500 * time.Millisecond}
		resp, err := client.Post(url, "application/json", bytes.NewReader(raw))
		if err == nil && resp != nil {
			_ = resp.Body.Close()
		}
	}()
}
