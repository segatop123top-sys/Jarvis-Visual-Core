//go:build !windows

package main

import "net/http"

func diagnosticsHandler(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]any{}) }
