package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// No real account, application directory or provider is used in these tests.
func callJarvis(t *testing.T, h http.HandlerFunc, method, path string, payload any) *httptest.ResponseRecorder {
	t.Helper()
	var body string
	if raw, ok := payload.(string); ok {
		body = raw
	} else if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		body = string(b)
	}
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if method == "POST" {
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h(w, r)
	return w
}

func requireJSON(t *testing.T, w *httptest.ResponseRecorder, status int) map[string]any {
	t.Helper()
	if w.Code != status || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("expected JSON %d, got %d (%s)", status, w.Code, w.Header().Get("Content-Type"))
	}
	var result map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestJarvisSettings(t *testing.T) {
	dir := t.TempDir()
	a := newApp(dir)
	w := callJarvis(t, a.settingsHandler, "GET", "/api/settings", nil)
	initial := requireJSON(t, w, 200)
	if initial["model"] != defaultSettings().Model || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing defaults or cache protection")
	}
	for _, tc := range []struct {
		base, normalized string
		temp, want       float64
	}{
		{"  https://example.test/v1///  ", "https://example.test/v1", -1, 0},
		{"example.test/v1/", "https://example.test/v1", 3, 2},
		{" http://127.0.0.1:11434/v1/ ", "http://127.0.0.1:11434/v1", 0.4, 0.4},
	} {
		cfg := Settings{BaseURL: tc.base, Model: "  local-model  ", Temperature: tc.temp, DisplayName: "  Тест  ", SystemPrompt: " Система ", AutoSpeak: true}
		requireJSON(t, callJarvis(t, a.settingsHandler, "POST", "/api/settings", cfg), 200)
		saved := requireJSON(t, callJarvis(t, newApp(dir).settingsHandler, "GET", "/api/settings", nil), 200)
		if saved["baseUrl"] != tc.normalized || saved["model"] != "local-model" || saved["temperature"] != tc.want || saved["displayName"] != "Тест" || saved["systemPrompt"] != "Система" || saved["autoSpeak"] != true {
			t.Error("normalization or persistence failed for", tc.base)
		}
	}
	for _, body := range []string{"{", "{}", "{\"baseUrl\":\" \"}"} {
		requireJSON(t, callJarvis(t, a.settingsHandler, "POST", "/api/settings", body), 400)
	}
	if a.load().Model != "local-model" {
		t.Error("invalid settings overwrote a saved profile")
	}
}

func TestJarvisAPIMethods(t *testing.T) {
	a := newApp(t.TempDir())
	for path, h := range map[string]http.HandlerFunc{"/api/settings": a.settingsHandler, "/api/test": a.testHandler, "/api/chat": a.chatHandler} {
		requireJSON(t, callJarvis(t, h, "DELETE", path, nil), 405)
		requireJSON(t, callJarvis(t, h, "POST", path, "{"), 400)
	}
}

func TestJarvisModelProbe(t *testing.T) {
	for _, tc := range []struct {
		name     string
		status   int
		response string
		ok       bool
	}{
		{"list", 200, "{\"data\":[{\"id\":\"alpha\"},{\"id\":\"\"},{\"id\":\"beta\"}]}", true},
		{"unauthorized", 401, "{\"error\":{\"message\":\"Нет доступа\"}}", false},
		{"html", 200, "<html>Not a model list</html>", false},
		{"wrong shape", 200, "{\"status\":\"ok\"}", false},
		{"error in JSON", 200, "{\"error\":{\"message\":\"Ошибка\"}}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/v1/models" || r.Header.Get("Authorization") != "" {
					t.Error("unexpected models request")
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.response)
			}))
			defer mock.Close()
			a := newApp(t.TempDir())
			res := requireJSON(t, callJarvis(t, a.testHandler, "POST", "/api/test", Settings{BaseURL: mock.URL + "/v1/"}), 200)
			if res["ok"] != tc.ok {
				t.Fatalf("probe reported ok=%v, expected %v", res["ok"], tc.ok)
			}
			if tc.ok && fmt.Sprint(res["models"]) != "[alpha beta]" {
				t.Error("expected two model IDs in order")
			}
			if tc.status == 401 && !strings.Contains(fmt.Sprint(res["message"]), "Нет доступа") {
				t.Error("lost provider message")
			}
			if a.load().BaseURL == mock.URL+"/v1" {
				t.Error("probe must not save settings")
			}
		})
	}
}

func mockChat(t *testing.T, respond http.HandlerFunc) *App {
	t.Helper()
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected chat request")
		}
		var payload struct {
			Model       string
			Temperature float64
			Messages    []Message
			Stream      bool
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		if payload.Model != "local-model" || payload.Temperature != 0.25 || len(payload.Messages) != 2 || payload.Messages[0].Role != "system" || payload.Messages[0].Content != "Тест" || payload.Messages[1].Role != "user" || payload.Messages[1].Content != "Привет" {
			t.Error("unexpected model, temperature or messages")
		}
		respond(w, r)
	}))
	t.Cleanup(mock.Close)
	a := newApp(t.TempDir())
	if err := a.save(Settings{BaseURL: mock.URL + "/v1", Model: "local-model", SystemPrompt: "Тест", Temperature: 0.25}); err != nil {
		t.Fatal(err)
	}
	return a
}

const chatRequest = "{\"messages\":[{\"role\":\"user\",\"content\":\"Привет\"}],\"stream\":true}"

func TestJarvisChatJSONAndErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		data   string
	}{
		{200, "{\"choices\":[{\"message\":{\"content\":\"Привет\"}}]}"},
		{429, "{\"error\":{\"message\":\"Лимит\"}}"},
		{503, "Лимит"},
	} {
		t.Run(fmt.Sprint(tc.status), func(t *testing.T) {
			a := mockChat(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.data)
			})
			res := requireJSON(t, callJarvis(t, a.chatHandler, "POST", "/api/chat", chatRequest), tc.status)
			if tc.status == 200 && !strings.Contains(fmt.Sprint(res["choices"]), "Привет") {
				t.Error("lost non-streamed reply")
			}
			if tc.status >= 400 && res["error"] != "Лимит" {
				t.Error("lost provider error")
			}
		})
	}
}

// Do not release the final frame until a real HTTP client has seen the first.
func TestJarvisChatSSE(t *testing.T) {
	first := "data: {\"choices\":[{\"delta\":{\"content\":\"Привет\"}}]}\n\n"
	last := "data: [DONE]\n\n"
	next := make(chan struct{})
	a := mockChat(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		io.WriteString(w, first)
		w.(http.Flusher).Flush()
		select {
		case <-next:
			io.WriteString(w, last)
		case <-r.Context().Done():
		case <-time.After(6 * time.Second):
			t.Error("stream stalled")
		}
	})
	relay := httptest.NewServer(http.HandlerFunc(a.chatHandler))
	defer relay.Close()
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(relay.URL+"/api/chat", "application/json", strings.NewReader(chatRequest))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatal("missing SSE content type")
	}
	prefix := make([]byte, len(first))
	if _, err := io.ReadFull(resp.Body, prefix); err != nil || string(prefix) != first {
		t.Fatalf("first frame was buffered or changed: %v", err)
	}
	close(next)
	rest, err := io.ReadAll(resp.Body)
	if err != nil || string(rest) != last {
		t.Fatal("missing final SSE marker")
	}
}

// Re-enter the actual main function in an isolated child: the health route
// is registered inside main, so no test-specific copy of that router is needed.
func TestJarvisHealthAndEmbeddedUI(t *testing.T) {
	if os.Getenv("JARVIS_QA_CHILD") == "1" {
		flag.CommandLine = flag.NewFlagSet("jarvis-qa", flag.ExitOnError)
		os.Args = []string{os.Args[0], "-no-browser", "-port=0"}
		main()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestJarvisHealthAndEmbeddedUI$")
	cmd.Env = append(os.Environ(), "JARVIS_QA_CHILD=1", "JARVIS_HOME="+t.TempDir())
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); _ = cmd.Wait() }()
	scan := bufio.NewScanner(out)
	var base string
	for scan.Scan() {
		if strings.HasPrefix(scan.Text(), "http://127.0.0.1:") {
			base = scan.Text()
			break
		}
	}
	if base == "" {
		t.Fatal("server did not report a loopback address")
	}
	client := &http.Client{Timeout: 4 * time.Second}
	for _, path := range []string{"/api/health", "/"} {
		resp, err := client.Get(base + path)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("%s returned %d", path, resp.StatusCode)
		}
		if path == "/api/health" {
			var health struct {
				OK            bool
				Name, Version string
			}
			if json.Unmarshal(body, &health) != nil || !health.OK || health.Name == "" || health.Version == "" {
				t.Error("invalid health response")
			}
		} else if !strings.Contains(string(body), "<html") {
			t.Error("missing embedded interface")
		}
	}
}
