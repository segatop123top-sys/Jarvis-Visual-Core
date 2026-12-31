package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestJarvisLocalQwenPresets(t *testing.T) {
	for _, raw := range []string{
		"http://127.0.0.1:11434/v1",
		"http://localhost:11434/v1",
		"HTTP://127.0.0.1:11434/v1/",
	} {
		if !isLocalOllama(raw) {
			t.Errorf("expected local Ollama URL: %s", raw)
		}
	}
	for _, raw := range []string{
		"https://dashscope-intl.aliyuncs.com/compatible-mode/v1",
		"http://127.0.0.1:9/v1",
		"",
	} {
		if isLocalOllama(raw) {
			t.Errorf("unexpected local Ollama URL: %s", raw)
		}
	}
	if len(localQwenModels) != 2 || localQwenModels[0] != "qwen3.5:9b" || localQwenModels[1] != "qwen3.5:4b" {
		t.Fatalf("unexpected local Qwen presets: %v", localQwenModels)
	}
	a := newApp(t.TempDir())
	req := httptest.NewRequest(http.MethodGet, "/api/presets", nil)
	rec := httptest.NewRecorder()
	a.presetsHandler(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("presets status = %d", rec.Code)
	}
	var got struct {
		Base   string   `json:"localOllamaBaseUrl"`
		Models []string `json:"localModels"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Base != localOllamaBaseURL || len(got.Models) != 2 || got.Models[0] != localQwen9B || got.Models[1] != localQwen4B {
		t.Fatalf("unexpected presets response: %+v", got)
	}
	if !isLocalQwen(localOllamaBaseURL, "qwen3.5:9b") || !isLocalQwen("http://localhost:11434/v1", "Qwen3.5:4b") {
		t.Fatal("local Qwen model detection failed")
	}
	if isLocalQwen("https://dashscope-intl.aliyuncs.com/compatible-mode/v1", "qwen3-max") {
		t.Fatal("cloud Qwen must not be treated as local Qwen")
	}
	if !modelInstalled([]string{"qwen3.5:4b"}, "qwen3.5:4b") {
		t.Fatal("installed 4B model not detected")
	}
	if modelInstalled([]string{"qwen3.5:4b"}, "qwen3.5:9b") {
		t.Fatal("missing 9B model must not be reported as installed")
	}
	if !modelInstalled([]string{"qwen3.5:latest"}, "qwen3.5") || !modelInstalled([]string{"qwen3.5"}, "qwen3.5:latest") {
		t.Fatal("latest tag normalization failed")
	}
}
