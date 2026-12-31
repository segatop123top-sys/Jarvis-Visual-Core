//go:build !windows

package main

import "errors"

func runNativeWindow(string, string) error {
	return errors.New("нативное окно доступно только в Windows")
}
