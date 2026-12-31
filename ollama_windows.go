//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// startHidden launches Ollama without opening a console window.
func startHidden(cmd *exec.Cmd) error {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	return cmd.Start()
}
