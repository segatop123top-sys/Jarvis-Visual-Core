package main

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestInstallerProfile(t *testing.T) {
	a := newApp(t.TempDir())
	a.client.Transport = localTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/api/tags" || r.URL.Host != "127.0.0.1:11434" {
			t.Fatal("unexpected model host")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"models":[{"name":"qwen3.5:4b"},{"name":"qwen3.5:9b","remote_model":"remote"}]}`))}, nil
	})
	if a.prepareModel("unknown") != 1 || a.configureInstalled(localQwen9B) != 3 {
		t.Fatal("missing model incorrectly accepted")
	}
	if _, err := os.Stat(a.cfgPath); !os.IsNotExist(err) {
		t.Fatal("unexpected profile write")
	}
	if a.configureInstalled(localQwen4B) != 0 {
		t.Fatal("first installation failed")
	}
	if s := a.load(); !s.Local || s.Model != localQwen4B || s.APIKey != "" {
		t.Fatal("first run is not local")
	}
	account := defaultSettings()
	account.APIKey = "testing"
	if err := a.save(account); err != nil {
		t.Fatal(err)
	}
	if a.configureInstalled(localQwen4B) != 0 || a.load() != account {
		t.Fatal("installer changed a configured profile")
	}
}

func TestLocalTimingFrames(t *testing.T) {
	a := newApp(t.TempDir())
	if err := a.save(Settings{Local: true, Model: localQwen9B}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		status     int
		body, want string
	}{
		{200, "{\"message\":{\"content\":\"hello\"}}\n{\"done\":true,\"eval_count\":3,\"eval_duration\":1000000000}", `"eval_count":3`},
		{200, `{"message":{"content":"a"}}`, "прервала ответ"},
		{404, `{"error":"raw upstream message"}`, "не установлена"},
	} {
		a.client.Transport = localTestTransport(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() != "http://127.0.0.1:11434/api/chat" || r.Header.Get("Authorization") != "" {
				t.Error("unexpected destination")
			}
			raw, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(raw), `"think":false`) {
				t.Error("local Qwen thinking enabled")
			}
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})
		out := callJarvis(t, a.chatHandler, "POST", "/api/chat", `{"messages":[{"role":"user","content":"example"}],"stream":true,"metrics":true}`)
		if out.Code != tc.status || !strings.Contains(out.Body.String(), tc.want) {
			t.Errorf("response %d %s", out.Code, out.Body.String())
		}
	}
}
