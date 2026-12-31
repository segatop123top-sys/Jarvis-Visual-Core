package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"time"
)

// The installer uses exit 3 to request a pull. Never replace a user's
// existing profile during an upgrade, including a configured cloud account.
func (a *App) prepareModel(model string) int {
	if model != localQwen9B && model != localQwen4B {
		return 1
	}
	if !a.ensureOllama(localOllamaBaseURL) {
		return 2
	}
	status := a.configureInstalled(model)
	if status != 0 {
		return status
	}
	return a.configureAgent()
}

// configureAgent writes factory agent settings before the installer launches
// the app. It preserves the selected model/provider and chat history.
func (a *App) configureAgent() int {
	s := a.load()
	s.AgentFullAccess = true
	s.AgentDirect = true
	s.AgentEnabled = true
	if err := a.save(s); err != nil {
		return 4
	}
	return 0
}

func (a *App) configureInstalled(model string) int {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if status := a.modelStatus(ctx, model); status != 0 {
		return status
	}
	if _, err := os.Stat(a.cfgPath); err == nil {
		return 0
	} else if !os.IsNotExist(err) {
		return 4
	}
	s := defaultSettings()
	s.Local = true
	s.Model = model
	s.Temperature = 0.3
	if err := a.save(s); err != nil {
		return 4
	}
	return 0
}

func (a *App) onDevice(ctx context.Context, model string) bool {
	return (model == localQwen4B || model == localQwen9B) && a.modelStatus(ctx, model) == 0
}

func (a *App) modelStatus(ctx context.Context, model string) int {
	req, err := http.NewRequestWithContext(ctx, "GET", "http://127.0.0.1:11434/api/tags", nil)
	if err != nil {
		return 2
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return 2
	}
	defer resp.Body.Close()
	var data struct {
		Models []struct {
			Name   string `json:"name"`
			Remote string `json:"remote_model"`
			Host   string `json:"remote_host"`
		} `json:"models"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&data) != nil {
		return 2
	}
	for _, m := range data.Models {
		if m.Name != model || m.Remote != "" || m.Host != "" {
			continue
		}
		return 0
	}
	return 3
}
