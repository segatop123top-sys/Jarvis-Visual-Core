package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed web/*
var webFS embed.FS

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Settings struct {
	Local        bool    `json:"local,omitempty"`
	BaseURL      string  `json:"baseUrl"`
	APIKey       string  `json:"apiKey,omitempty"`
	Model        string  `json:"model"`
	Temperature  float64 `json:"temperature"`
	SystemPrompt string  `json:"systemPrompt"`
	DisplayName  string  `json:"displayName"`
	AutoSpeak    bool    `json:"autoSpeak"`
}

func defaultSettings() Settings {
	return Settings{
		BaseURL:     "https://api.deepseek.com/v1",
		Model:       "deepseek-chat",
		Temperature: 0.7,
		DisplayName: "сэр",
		SystemPrompt: "Ты — J.A.R.V.I.S., персональный визуальный ассистент пользователя. " +
			"Отвечай по-русски, кратко и по делу, обращайся к пользователю «сэр». " +
			"Если тебя просят о коде, давай рабочие примеры и честно говори о рисках.",
		AutoSpeak: false,
	}
}

type App struct {
	dir         string
	cfgPath     string
	client      *http.Client
	autoOllama  bool
	desktopStep func(context.Context, pcStep) error
}

func newApp(dir string) *App {
	a := &App{dir: dir, cfgPath: filepath.Join(dir, "config.json"), client: &http.Client{Timeout: 10 * time.Minute}}
	return a
}

func (a *App) load() Settings {
	s := defaultSettings()
	data, err := os.ReadFile(a.cfgPath)
	if err != nil {
		return s
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return defaultSettings()
	}
	s.applyLocalMode()
	if strings.TrimSpace(s.BaseURL) == "" {
		s.BaseURL = defaultSettings().BaseURL
	}
	if strings.TrimSpace(s.Model) == "" {
		s.Model = defaultSettings().Model
	}
	if strings.TrimSpace(s.SystemPrompt) == "" {
		s.SystemPrompt = defaultSettings().SystemPrompt
	}
	if strings.TrimSpace(s.DisplayName) == "" {
		s.DisplayName = defaultSettings().DisplayName
	}
	if s.Temperature < 0 {
		s.Temperature = 0
	}
	if s.Temperature > 2 {
		s.Temperature = 2
	}
	return s
}

func (a *App) save(s Settings) error {
	s.applyLocalMode()
	if err := os.MkdirAll(a.dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(a.cfgPath, data, 0o600)
}

// Keep the canonical loopback URL for older clients. Never forward a previous
// provider's credentials when using the local presets.
func (s *Settings) applyLocalMode() {
	if s.Local || isLocalOllama(s.BaseURL) {
		s.Local = true
		s.BaseURL = localOllamaBaseURL
		s.APIKey = ""
	}
}

func normalize(s Settings) (Settings, error) {
	s.applyLocalMode()
	s.BaseURL = strings.TrimRight(strings.TrimSpace(s.BaseURL), "/")
	if s.BaseURL == "" {
		return s, errors.New("укажи Base URL API")
	}
	if !strings.HasPrefix(s.BaseURL, "http://") && !strings.HasPrefix(s.BaseURL, "https://") {
		s.BaseURL = "https://" + s.BaseURL
	}
	s.APIKey = strings.TrimSpace(s.APIKey)
	s.Model = strings.TrimSpace(s.Model)
	if s.Local && (s.Model == "" || strings.HasSuffix(strings.ToLower(s.Model), ":cloud") || strings.HasSuffix(strings.ToLower(s.Model), "-cloud")) {
		return s, errors.New("выбери установленную локальную модель")
	}
	if s.Model == "" {
		s.Model = "deepseek-chat"
	}
	s.SystemPrompt = strings.TrimSpace(s.SystemPrompt)
	if s.SystemPrompt == "" {
		s.SystemPrompt = defaultSettings().SystemPrompt
	}
	s.DisplayName = strings.TrimSpace(s.DisplayName)
	if s.DisplayName == "" {
		s.DisplayName = "сэр"
	}
	if s.Temperature < 0 {
		s.Temperature = 0
	}
	if s.Temperature > 2 {
		s.Temperature = 2
	}
	return s, nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func upstreamError(body []byte) string {
	var parsed struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &parsed) == nil {
		if parsed.Error.Message != "" {
			return parsed.Error.Message
		}
		if parsed.Message != "" {
			return parsed.Message
		}
	}
	text := strings.TrimSpace(string(body))
	if len(text) > 500 {
		text = text[:500]
	}
	if text == "" {
		text = "API вернул ошибку"
	}
	return text
}

func (a *App) settingsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.load())
	case http.MethodPost:
		var s Settings
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&s); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "некорректные настройки"})
			return
		}
		s, err := normalize(s)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if err := a.save(s); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "не удалось сохранить настройки: " + err.Error()})
			return
		}
		if a.autoOllama {
			go a.ensureOllama(s.BaseURL)
		}
		writeJSON(w, http.StatusOK, s)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "только GET/POST"})
	}
}

func (a *App) presetsHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"localOllamaBaseUrl": localOllamaBaseURL,
		"localModels":        localQwenModels,
	})
}

func (a *App) testHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "только POST"})
		return
	}
	var s Settings
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&s); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "некорректные настройки"})
		return
	}
	s, err := normalize(s)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": err.Error()})
		return
	}
	if a.autoOllama && isLocalOllama(s.BaseURL) {
		a.ensureOllama(s.BaseURL)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.BaseURL+"/models", nil)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": err.Error()})
		return
	}
	if s.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+s.APIKey)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": "Нет связи с API: " + err.Error()})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode >= 400 {
		if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusNotImplemented {
			a.chatProbe(w, s)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": fmt.Sprintf("HTTP %d: %s", resp.StatusCode, upstreamError(body))})
		return
	}
	qwen := strings.Contains(s.BaseURL, "dashscope")
	var raw struct {
		Data  json.RawMessage `json:"data"`
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		if qwen {
			a.chatProbe(w, s)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": "API вернул не JSON: " + upstreamError(body)})
		return
	}
	if len(raw.Error) > 0 && string(raw.Error) != "null" {
		if qwen {
			a.chatProbe(w, s)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": "API вернул ошибку: " + upstreamError(body)})
		return
	}
	if len(raw.Data) == 0 || string(raw.Data) == "null" {
		if qwen {
			a.chatProbe(w, s)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": "Ответ API не содержит списка моделей"})
		return
	}
	var parsed []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw.Data, &parsed); err != nil {
		if qwen {
			a.chatProbe(w, s)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": "Неожиданный формат списка моделей от API"})
		return
	}
	models := []string{}
	allModels := make([]string, 0, len(parsed))
	for _, m := range parsed {
		if m.ID == "" {
			continue
		}
		allModels = append(allModels, m.ID)
		if s.Local || len(models) < 40 {
			models = append(models, m.ID)
		}
	}
	if isLocalOllama(s.BaseURL) && !modelInstalled(allModels, s.Model) {
		available := strings.Join(allModels, ", ")
		if available == "" {
			available = "список пуст"
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      false,
			"message": fmt.Sprintf("Модель %q не установлена в Ollama. Доступны: %s", s.Model, available),
			"models":  models,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "Соединение установлено", "models": models})
}

// chatProbe проверяет соединение минимальным запросом, если провайдер не отдаёт /models.
func (a *App) chatProbe(w http.ResponseWriter, s Settings) {
	payload := map[string]any{
		"model":       s.Model,
		"messages":    []Message{{Role: "user", Content: "ping"}},
		"max_tokens":  1,
		"temperature": 0,
		"stream":      false,
	}
	if isLocalQwen(s.BaseURL, s.Model) {
		payload["reasoning_effort"] = "none"
	}
	encoded, _ := json.Marshal(payload)
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.BaseURL+"/chat/completions", strings.NewReader(string(encoded)))
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": err.Error()})
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if s.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+s.APIKey)
	}
	resp, err := a.client.Do(req)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": "Нет связи с API: " + err.Error()})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 400 {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": fmt.Sprintf("HTTP %d: %s", resp.StatusCode, upstreamError(body))})
		return
	}
	var parsed struct {
		Choices []json.RawMessage `json:"choices"`
		Error   json.RawMessage   `json:"error"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil || len(parsed.Choices) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": "API ответил, но без корректного ответа чата"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "Соединение установлено (тест через чат)"})
}

func (a *App) chatHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "только POST"})
		return
	}
	var body struct {
		Messages []Message `json:"messages"`
		Stream   bool      `json:"stream"`
		Metrics  bool      `json:"metrics"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "некорректный запрос"})
		return
	}
	s := a.load()
	if a.autoOllama && isLocalOllama(s.BaseURL) {
		a.ensureOllama(s.BaseURL)
	}
	messages := make([]Message, 0, len(body.Messages)+1)
	if s.SystemPrompt != "" {
		messages = append(messages, Message{Role: "system", Content: s.SystemPrompt})
	}
	messages = append(messages, body.Messages...)
	if s.Local && body.Stream && body.Metrics {
		a.streamOllama(w, r, s, messages)
		return
	}
	payload := map[string]any{
		"model":       s.Model,
		"messages":    messages,
		"temperature": s.Temperature,
		"stream":      body.Stream,
	}
	if isLocalQwen(s.BaseURL, s.Model) {
		payload["reasoning_effort"] = "none"
	}
	encoded, _ := json.Marshal(payload)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.BaseURL+"/chat/completions", strings.NewReader(string(encoded)))
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream, application/json")
	if s.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+s.APIKey)
	}
	if strings.Contains(s.BaseURL, "openrouter.ai") {
		req.Header.Set("HTTP-Referer", "http://127.0.0.1")
		req.Header.Set("X-Title", "JARVIS Visual Core")
	}
	resp, err := a.client.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Нет связи с API: " + err.Error()})
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		if s.Local && resp.StatusCode == http.StatusNotFound {
			writeJSON(w, resp.StatusCode, map[string]string{"error": "Модель не установлена. Выбери другую в настройках модели."})
			return
		}
		writeJSON(w, resp.StatusCode, map[string]string{"error": upstreamError(errBody)})
		return
	}
	contentType := resp.Header.Get("Content-Type")
	if body.Stream && strings.Contains(contentType, "text/event-stream") {
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Accel-Buffering", "no")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)
		buf := make([]byte, 4096)
		for {
			n, readErr := resp.Body.Read(buf)
			if n > 0 {
				if _, err := w.Write(buf[:n]); err != nil {
					return
				}
				if flusher != nil {
					flusher.Flush()
				}
			}
			if readErr != nil {
				break
			}
		}
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, resp.Body)
}

func browserCommand(url, profileDir string) (*exec.Cmd, error) {
	candidates := []string{
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err != nil {
			continue
		}
		args := []string{
			"--app=" + url,
			"--user-data-dir=" + profileDir,
			"--window-size=1440,900",
			"--no-first-run",
			"--disable-features=Translate,msEdgeTranslate",
			"--disable-sync",
		}
		cmd := exec.Command(path, args...)
		if err := cmd.Start(); err != nil {
			continue
		}
		return cmd, nil
	}
	return nil, errors.New("не найден Edge или Chrome")
}

func main() {
	noBrowser := flag.Bool("no-browser", false, "не открывать окно браузера")
	prepare := flag.String("prepare-model", "", "проверить установленную локальную модель и настроить первый запуск")
	const defaultPort = 17892
	port := flag.Int("port", defaultPort, "порт локального сервера (0 — выбрать свободный)")
	flag.Parse()

	dir := os.Getenv("JARVIS_HOME")
	if dir == "" {
		if base, err := os.UserConfigDir(); err == nil {
			dir = filepath.Join(base, "JarvisAgent")
		} else {
			dir = filepath.Join(os.TempDir(), "JarvisAgent")
		}
	}
	app := newApp(dir)
	if *prepare != "" {
		os.Exit(app.prepareModel(*prepare))
	}
	app.autoOllama = true
	if !*noBrowser {
		app.desktopStep = confirmPCStep
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/settings", app.settingsHandler)
	mux.HandleFunc("/api/test", app.testHandler)
	mux.HandleFunc("/api/chat", app.chatHandler)
	mux.HandleFunc("/api/presets", app.presetsHandler)
	mux.HandleFunc("GET /api/diagnostics", diagnosticsHandler)
	app.registerPC(mux)
	app.registerAgent(mux)
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": "JARVIS Agent (Beta)", "version": "1.2.0-beta"})
	})
	static, err := fs.Sub(webFS, "web")
	if err != nil {
		panic(err)
	}
	mux.Handle("/", http.FileServer(http.FS(static)))

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	listener, err := net.Listen("tcp", addr)
	if err != nil && *port == defaultPort {
		// Keep the usual origin stable for localStorage (chat history, agent options).
		// If another process owns the fixed port, fall back to an ephemeral port.
		fmt.Fprintln(os.Stderr, "Порт 17892 занят, выбираю свободный:", err)
		listener, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Не удалось занять порт:", err)
		os.Exit(1)
	}
	url := "http://" + listener.Addr().String()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != listener.Addr().String() || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != url) {
			http.Error(w, "Запрос отклонён", http.StatusForbidden)
			return
		}
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; connect-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'")
		mux.ServeHTTP(w, r)
	})
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, "Сервер остановлен:", err)
		}
	}()
	// Load only an installed model. Do not block the window or auto-download.
	go app.warmLocal(!*noBrowser)
	if *noBrowser {
		fmt.Println(url)
		select {}
	}
	profileDir := filepath.Join(dir, "browser")
	_ = os.MkdirAll(profileDir, 0o700)
	cmd, err := browserCommand(url, profileDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err, "\nОткрой вручную:", url)
		select {}
	}
	_ = cmd.Wait()
	// Edge/Chrome may hand the app window to another process and return early.
	// Keep the local API alive while this profile's browser lock exists.
	lock := filepath.Join(profileDir, "lockfile")
	seen := false
	for i := 0; i < 60; i++ {
		if _, statErr := os.Stat(lock); statErr == nil {
			seen = true
			break
		}
		time.Sleep(300 * time.Millisecond)
	}
	if seen {
		for {
			if _, err := os.Stat(lock); os.IsNotExist(err) {
				break
			}
			time.Sleep(800 * time.Millisecond)
		}
	} else {
		// If the browser did not expose a lock file, keep the core alive;
		// the user can close it together with the app window.
		select {}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)
}
