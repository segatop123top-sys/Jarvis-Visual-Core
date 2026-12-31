package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

// historyStore keeps the conversation in a file in the app profile, not only
// in browser localStorage. It survives browser-profile changes and random
// ports and can be cleared from the UI.
type historyStore struct {
	mu   sync.Mutex
	path string
}

func (a *App) history() *historyStore {
	if a.hist == nil {
		a.hist = &historyStore{path: filepath.Join(a.dir, "history.json")}
	}
	return a.hist
}

func (h *historyStore) load() []Message {
	h.mu.Lock()
	defer h.mu.Unlock()
	data, err := os.ReadFile(h.path)
	if err != nil {
		return []Message{}
	}
	var payload struct {
		Messages []Message `json:"messages"`
	}
	if json.Unmarshal(data, &payload) != nil {
		return []Message{}
	}
	if len(payload.Messages) > 500 {
		payload.Messages = payload.Messages[len(payload.Messages)-500:]
	}
	return payload.Messages
}

func (h *historyStore) save(messages []Message) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(messages) > 500 {
		messages = messages[len(messages)-500:]
	}
	payload := map[string]any{"messages": messages}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(h.path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(h.path, data, 0o600)
}

func (a *App) historyHandler(w http.ResponseWriter, r *http.Request) {
	h := a.history()
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"messages": h.load()})
	case http.MethodPost:
		var payload struct {
			Messages []Message `json:"messages"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "некорректная история"})
			return
		}
		if err := h.save(payload.Messages); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "не удалось сохранить историю"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	case http.MethodDelete:
		if err := h.save([]Message{}); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "не удалось очистить историю"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "только GET/POST/DELETE"})
	}
}
