package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

type localTestTransport func(*http.Request) (*http.Response, error)

func (fn localTestTransport) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func TestLocalModeIsolation(t *testing.T) {
	a := newApp(t.TempDir())
	req := Settings{Local: true, BaseURL: "https://example.invalid/v1", APIKey: "fake-previous-key", Model: localQwen4B}
	requireJSON(t, callJarvis(t, a.settingsHandler, "POST", "/api/settings", req), 200)
	raw, err := os.ReadFile(a.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "apiKey") || strings.Contains(string(raw), "example.invalid") || strings.Contains(string(raw), "fake-previous-key") {
		t.Fatal("cloud settings persisted for local model")
	}
	legacy := Settings{BaseURL: "http://localhost:11434/v1/", APIKey: "fake-old-key", Model: localQwen4B}
	raw, _ = json.Marshal(legacy)
	if err = os.WriteFile(a.cfgPath, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if got := a.load(); got.BaseURL != localOllamaBaseURL || got.APIKey != "" || !got.Local {
		t.Fatal("legacy credentials remained active")
	}
	a.client.Transport = localTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "" || r.URL.Host != "127.0.0.1:11434" {
			t.Error("local request left host or used credentials")
		}
		body := `{"data":[{"id":"qwen3.5:4b"}]}`
		if r.Method == "POST" {
			payload := map[string]any{}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Error(err)
			}
			if payload["model"] != localQwen4B || payload["reasoning_effort"] != "none" {
				t.Error("incorrect model or reasoning mode")
			}
			body = `{"choices":[{"message":{"content":"ok"}}]}`
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	for _, m := range []string{localQwen4B, "llama3.1", localQwen9B} {
		req.Model = m
		result := requireJSON(t, callJarvis(t, a.testHandler, "POST", "/api/test", req), 200)
		if result["ok"] != (m == localQwen4B) || len(result["models"].([]any)) != 1 {
			t.Error("wrong installed model status", m)
		}
	}
	requireJSON(t, callJarvis(t, a.chatHandler, "POST", "/api/chat", chatRequest), 200)
	cloud, err := normalize(Settings{BaseURL: "https://example.invalid/v1", APIKey: "cloud", Model: "regular"})
	if err != nil || cloud.APIKey != "cloud" || cloud.Local {
		t.Error("cloud settings changed")
	}
}
