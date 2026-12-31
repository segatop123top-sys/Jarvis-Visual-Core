//go:build windows

package main

import (
	"bytes"
	"encoding/base64"
	"image/jpeg"
	"testing"
)

func TestAgentScreenCapture(t *testing.T) {
	raw, err := captureScreenJPEG()
	if err != nil {
		t.Skipf("screen capture unavailable in this session: %v", err)
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width < 320 || cfg.Height < 240 || cfg.Width > 1280 || cfg.Height > 960 {
		t.Fatalf("unexpected screenshot size: %dx%d", cfg.Width, cfg.Height)
	}
	t.Logf("screenshot %dx%d, %d bytes", cfg.Width, cfg.Height, len(data))
}
