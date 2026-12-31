package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPCPlanAndGuards(t *testing.T) {
	a := newApp(t.TempDir())
	mux := http.NewServeMux()
	a.registerPC(mux)
	invoke := func(route, data string, trusted bool) int {
		req := httptest.NewRequest("POST", "http://127.0.0.1:12345/api/pc/"+route, strings.NewReader(data))
		if trusted {
			req.Header.Set("Origin", "http://127.0.0.1:12345")
			req.Header.Set("X-Jarvis-PC", "interactive")
			req.Header.Set("Sec-Fetch-Site", "same-origin")
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code == 200 && !strings.Contains(w.Body.String(), "notepad") {
			t.Fatal("unexpected plan", w.Body.String())
		}
		return w.Code
	}
	if invoke("apply", "{}", false) != 403 || invoke("plan", "{}", true) != 409 {
		t.Fatal("expected access checks")
	}
	if err := a.save(Settings{Local: true, Model: localQwen9B}); err != nil {
		t.Fatal(err)
	}
	if invoke("apply", `{"action":"type","value":"test"}`, true) != 403 {
		t.Fatal("non-interactive process accepted input")
	}
	for _, invalid := range []string{`{"action":"open","value":"unknown"}`, `{"action":"key","value":"no"}`, `{"action":"click","x":-1}`, `{"action":"type","value":"a\nb"}`, `{}`} {
		if invoke("apply", invalid, true) != 400 {
			t.Error("accepted invalid step", invalid)
		}
	}
	if invoke("plan", `{"task":"test","image":"bad"}`, false) != 403 {
		t.Error("non-UI plan accepted")
	}
	a.client.Transport = localTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "127.0.0.1:11434" || r.Header.Get("Authorization") != "" {
			t.Fatal("nonlocal vision request")
		}
		reply := `{"models":[{"name":"qwen3.5:9b"}]}`
		if r.URL.Path == "/api/chat" {
			reply = `{"message":{"content":"{\"action\":\"open\",\"value\":\"notepad\"}"}}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(reply))}, nil
	})
	if invoke("plan", `{"task":"test","image":"bad"}`, true) != 400 {
		t.Error("bad image accepted")
	}
	if invoke("plan", `{"task":"test"}`, true) != 200 {
		t.Error("valid plan refused")
	}
}
