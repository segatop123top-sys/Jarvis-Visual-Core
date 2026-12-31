package main

import (
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	localOllamaBaseURL = "http://127.0.0.1:11434/v1"
	localQwen9B        = "qwen3.5:9b"
	localQwen4B        = "qwen3.5:4b"
)

var localQwenModels = []string{localQwen9B, localQwen4B}

var ollamaStartMu sync.Mutex

// isLocalOllama reports whether baseURL targets the local Ollama API.
func isLocalOllama(baseURL string) bool {
	u := strings.TrimRight(strings.ToLower(strings.TrimSpace(baseURL)), "/")
	return u == localOllamaBaseURL || u == "http://localhost:11434/v1"
}

func ollamaExecutable() string {
	if p, err := exec.LookPath("ollama"); err == nil {
		return p
	}
	candidates := []string{}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		candidates = append(candidates, filepath.Join(local, "Programs", "Ollama", "ollama.exe"))
	}
	candidates = append(candidates,
		`C:\Program Files\Ollama\ollama.exe`,
		`C:\Program Files (x86)\Ollama\ollama.exe`,
	)
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func ollamaPortOpen() bool {
	conn, err := net.DialTimeout("tcp", "127.0.0.1:11434", 600*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func ollamaRunning() bool {
	client := &http.Client{Timeout: 900 * time.Millisecond}
	resp, err := client.Get("http://127.0.0.1:11434/api/version")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

func waitForOllama(timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		if ollamaRunning() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(350 * time.Millisecond)
	}
}

// isLocalQwen reports whether the request targets one of the local Qwen 3.5
// models served by Ollama.
func isLocalQwen(baseURL, model string) bool {
	return isLocalOllama(baseURL) && strings.HasPrefix(strings.ToLower(strings.TrimSpace(model)), "qwen3.5:")
}

// modelInstalled checks the requested model against Ollama's model list.
func modelInstalled(models []string, wanted string) bool {
	wanted = strings.TrimSpace(wanted)
	if wanted == "" {
		return false
	}
	for _, model := range models {
		model = strings.TrimSpace(model)
		if model == wanted {
			return true
		}
		if !strings.Contains(wanted, ":") && model == wanted+":latest" {
			return true
		}
		if strings.HasSuffix(wanted, ":latest") && model == strings.TrimSuffix(wanted, ":latest") {
			return true
		}
	}
	return false
}

// ensureOllama keeps the local Ollama API available for local Qwen presets.
// It starts "ollama serve" only when no Ollama process is running, waits for
// the API to answer, and never downloads or deletes models.
func (a *App) ensureOllama(baseURL string) bool {
	if !isLocalOllama(baseURL) {
		return false
	}
	if ollamaRunning() {
		return true
	}
	ollamaStartMu.Lock()
	defer ollamaStartMu.Unlock()
	if ollamaRunning() {
		return true
	}
	if ollamaPortOpen() {
		return waitForOllama(25 * time.Second)
	}
	exe := ollamaExecutable()
	if exe == "" {
		return false
	}
	cmd := exec.Command(exe, "serve")
	cmd.Env = append(os.Environ(),
		"OLLAMA_HOST=127.0.0.1:11434",
		"OLLAMA_NO_CLOUD=1",
		"OLLAMA_CONTEXT_LENGTH=4096",
		"OLLAMA_NUM_PARALLEL=1",
		"OLLAMA_MAX_LOADED_MODELS=1",
	)
	// This opt-in applies only to the Ollama process launched by Jarvis.
	// Some older Windows GPU drivers work with Vulkan but reject CUDA kernels.
	if data, err := os.ReadFile(filepath.Join(a.dir, "compute.txt")); err == nil {
		switch strings.TrimSpace(string(data)) {
		case "vulkan":
			cmd.Env = append(cmd.Env, "CUDA_VISIBLE_DEVICES=-1", "OLLAMA_VULKAN=1", "OLLAMA_LLM_LIBRARY=")
		case "cpu":
			cmd.Env = append(cmd.Env, "CUDA_VISIBLE_DEVICES=-1", "OLLAMA_VULKAN=0", "OLLAMA_LLM_LIBRARY=cpu")
		}
	}
	if err := startHidden(cmd); err != nil {
		return false
	}
	go func() { _ = cmd.Wait() }()
	return waitForOllama(25 * time.Second)
}
