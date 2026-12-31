package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJarvisQwenChatProbeFallback(t *testing.T) {
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		var payload struct {
			Model     string `json:"model"`
			MaxTokens int    `json:"max_tokens"`
			Stream    bool   `json:"stream"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if payload.Model != "qwen3-max" || payload.MaxTokens != 1 || payload.Stream {
			t.Errorf("unexpected probe payload: %+v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"message":{"content":"pong"}}]}`)
	}))
	defer mock.Close()

	a := newApp(t.TempDir())
	res := requireJSON(t, callJarvis(t, a.testHandler, "POST", "/api/test", Settings{
		BaseURL: mock.URL + "/v1",
		Model:   "qwen3-max",
	}), http.StatusOK)
	if res["ok"] != true {
		t.Fatalf("qwen chat probe fallback failed: %v", res)
	}
	if msg := strings.ToLower(strings.TrimSpace(toString(res["message"]))); !strings.Contains(msg, "соединение установлено") {
		t.Fatalf("unexpected message: %v", res["message"])
	}
}

func toString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
