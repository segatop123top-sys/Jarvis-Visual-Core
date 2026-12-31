package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHistoryPersistsToFile(t *testing.T) {
	dir := t.TempDir()
	a := newApp(dir)
	payload := map[string]any{"messages": []Message{{Role: "user", Content: "Привет"}, {Role: "assistant", Content: "Здравствуйте, сэр"}}}
	raw, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/history", strings.NewReader(string(raw)))
	rec := httptest.NewRecorder()
	a.historyHandler(rec, req)
	if rec.Code != 200 {
		t.Fatalf("save status=%d body=%s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "history.json")); err != nil {
		t.Fatalf("history file missing: %v", err)
	}
	req = httptest.NewRequest(http.MethodGet, "/api/history", nil)
	rec = httptest.NewRecorder()
	a.historyHandler(rec, req)
	var got struct {
		Messages []Message `json:"messages"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Messages) != 2 || got.Messages[0].Content != "Привет" || got.Messages[1].Content != "Здравствуйте, сэр" {
		t.Fatalf("unexpected history: %+v", got.Messages)
	}
	req = httptest.NewRequest(http.MethodDelete, "/api/history", nil)
	rec = httptest.NewRecorder()
	a.historyHandler(rec, req)
	if rec.Code != 200 || len(a.history().load()) != 0 {
		t.Fatalf("clear failed: %d", rec.Code)
	}
}
