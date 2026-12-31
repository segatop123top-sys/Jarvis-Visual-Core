package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAgentParseAction(t *testing.T) {
	for _, raw := range []string{
		`{"tool":"click","args":{"x":100,"y":200}}`,
		"```json\n{\"tool\":\"click\",\"args\":{\"x\":100,\"y\":200}}\n```",
		`Вот действие: {"action":"click","arguments":{"x":100,"y":200}}`,
	} {
		action, err := parseAgentAction(raw)
		if err != nil {
			t.Fatal(err)
		}
		if action.Tool != "click" || argInt(action.Args, "x", 0) != 100 || argInt(action.Args, "y", 0) != 200 {
			t.Fatalf("unexpected action from %q: %+v", raw, action)
		}
	}
	action, err := parseAgentAction(`{"answer":"Готово"}`)
	if err != nil || action.Answer != "Готово" {
		t.Fatalf("answer not parsed: %+v %v", action, err)
	}
	if _, err := parseAgentAction("not json"); err == nil {
		t.Fatal("invalid JSON accepted")
	}
}

func TestAgentPermissionsAndProtectedPaths(t *testing.T) {
	if !agentToolAllowed("read_file", false) || agentToolAllowed("write_file", false) || !agentToolAllowed("write_file", true) {
		t.Fatal("tool permission mismatch")
	}
	for _, path := range []string{
		`C:\RMRP\Game\readme.txt`,
		`C:\Program Files (x86)\Steam\steamapps\common\Grand Theft Auto V\gta5.exe`,
		`C:\Users\user\AppData\Roaming\.minecraft\options.txt`,
		`C:\Users\user\Desktop\моды\mod.jar`,
	} {
		if !isProtectedAgentPath(path) {
			t.Errorf("protected path not detected: %s", path)
		}
	}
	for _, path := range []string{`C:\Temp\agent-test.txt`, `C:\Users\user\Documents\report.md`} {
		if isProtectedAgentPath(path) {
			t.Errorf("ordinary path marked protected: %s", path)
		}
	}
}

func TestAgentTaskNeedsTools(t *testing.T) {
	if !agentTaskNeedsTools("Прочитай файл и запиши результат в файл") || !agentTaskNeedsTools("открой Блокнот") {
		t.Fatal("action task not detected")
	}
	if agentTaskNeedsTools("Кто ты, Джарвис?") {
		t.Fatal("plain question marked as action task")
	}
}

func TestAgentLoopReadsFileAndFinishes(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(file, []byte("agent-file-content"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := newApp(t.TempDir())
	calls := 0
	a.client.Transport = localTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/api/chat" || r.URL.Host != "127.0.0.1:11434" {
			t.Fatalf("unexpected model request: %s", r.URL)
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload["model"] != localQwen9B {
			t.Fatalf("unexpected model: %v", payload["model"])
		}
		calls++
		content := `{"answer":"Готово"}`
		if calls == 1 {
			action, _ := json.Marshal(map[string]any{"tool": "read_file", "args": map[string]any{"path": file}})
			content = string(action)
		}
		reply, _ := json.Marshal(map[string]any{"message": map[string]any{"content": content}})
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(reply)))}, nil
	})
	var events []agentEvent
	a.runAgent(context.Background(), Settings{Local: true, Model: localQwen9B}, agentRequest{Task: "прочитай заметку", MaxSteps: 4}, func(e agentEvent) {
		events = append(events, e)
	})
	if calls != 2 {
		t.Fatalf("expected two model calls, got %d", calls)
	}
	var sawTool, sawFinal bool
	for _, ev := range events {
		if ev.Type == "tool" && ev.Tool == "read_file" && strings.Contains(ev.Result, "agent-file-content") {
			sawTool = true
		}
		if ev.Type == "final" && ev.Answer == "Готово" {
			sawFinal = true
		}
	}
	if !sawTool || !sawFinal {
		t.Fatalf("missing events: %+v", events)
	}
}
