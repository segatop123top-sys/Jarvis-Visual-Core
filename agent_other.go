//go:build !windows

package main

import (
	"errors"
	"os/exec"
)

func hideProcessWindow(*exec.Cmd) {}

func captureScreenJPEG() (string, error)        { return "", errors.New("только Windows") }
func agentListWindows() (string, string, error) { return "", "", errors.New("только Windows") }
func agentFocusWindow(string) (string, string, error) {
	return "", "", errors.New("только Windows")
}
func agentMoveMouse(int, int) error          { return errors.New("только Windows") }
func agentClick(int, int, string, int) error { return errors.New("только Windows") }
func agentDrag(int, int, int, int) error     { return errors.New("только Windows") }
func agentScroll(int, int, int) error        { return errors.New("только Windows") }
func agentTypeText(string) error             { return errors.New("только Windows") }
func agentPressKey(string) error             { return errors.New("только Windows") }
func agentHotkey([]string) error             { return errors.New("только Windows") }
