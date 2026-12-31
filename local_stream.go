package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type ollamaTimings struct {
	Tokens       int64 `json:"eval_count"`
	Generation   int64 `json:"eval_duration"`
	PromptTokens int64 `json:"prompt_eval_count"`
	PromptTime   int64 `json:"prompt_eval_duration"`
	LoadTime     int64 `json:"load_duration"`
	TotalTime    int64 `json:"total_duration"`
}

// The native final frame carries actual token counts and nanosecond timings.
// Preserve the existing SSE contract for the UI, including cancellation.
func (a *App) streamOllama(w http.ResponseWriter, r *http.Request, s Settings, messages []Message) {
	payload := map[string]any{"model": s.Model, "messages": messages, "stream": true, "keep_alive": "15m", "options": map[string]any{"temperature": s.Temperature}}
	if isLocalQwen(s.BaseURL, s.Model) {
		payload["think"] = false
	}
	data, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, "http://127.0.0.1:11434/api/chat", bytes.NewReader(data))
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Не удалось подготовить запрос"})
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		writeJSON(w, 502, map[string]string{"error": "Ollama недоступна. Проверь установку и обнови список моделей."})
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		msg := "Не удалось загрузить модель. Проверь свободную память или выбери модель поменьше."
		if resp.StatusCode == 404 {
			msg = "Модель не установлена. Выбери доступную модель в настройках."
		}
		writeJSON(w, resp.StatusCode, map[string]string{"error": msg})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	emit := func(obj any) bool {
		raw, _ := json.Marshal(obj)
		_, err := fmt.Fprintf(w, "data: %s\n\n", raw)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		return err == nil
	}
	dec := json.NewDecoder(resp.Body)
	for {
		var frame struct {
			ollamaTimings
			Message Message `json:"message"`
			Done    bool    `json:"done"`
			Error   string  `json:"error"`
		}
		if err := dec.Decode(&frame); err != nil || frame.Error != "" {
			if r.Context().Err() == nil {
				emit(map[string]string{"error": "Ollama прервала ответ. Повтори запрос или выбери другую модель."})
			}
			return
		}
		if frame.Message.Content != "" && !emit(map[string]any{"choices": []any{map[string]any{"delta": frame.Message}}}) {
			return
		}
		if frame.Done {
			emit(map[string]any{"timings": frame.ollamaTimings})
			io.WriteString(w, "data: [DONE]\n\n")
			return
		}
	}
}

func (a *App) warmLocal(interactive bool) {
	s := a.load()
	if !s.Local || !a.ensureOllama(s.BaseURL) || !interactive || (s.Model != localQwen9B && s.Model != localQwen4B) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	if !a.onDevice(ctx, s.Model) {
		return
	}
	data, _ := json.Marshal(map[string]any{"model": s.Model, "stream": false, "keep_alive": "15m"})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://127.0.0.1:11434/api/generate", bytes.NewReader(data))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if resp, err := a.client.Do(req); err == nil {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
	}
}
