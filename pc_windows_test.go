package main

import (
	"testing"
	"unsafe"
)

func TestWinInputLayout(t *testing.T) {
	if unsafe.Sizeof(winInput{}) != 40 {
		t.Error("unexpected Windows x64 INPUT layout")
	}
	for _, tc := range []struct {
		s pcStep
		n int
	}{
		{pcStep{Action: "type", Value: "Я!"}, 4},
		{pcStep{Action: "type", Value: "🖥"}, 4},
		{pcStep{Action: "key", Value: "Tab"}, 2},
		{pcStep{Action: "click", X: 500, Y: 100}, 3},
		{pcStep{Action: "double", X: 600, Y: 555}, 5},
	} {
		if !tc.s.valid() || len(pcInputs(tc.s)) != tc.n {
			t.Error("unexpected input sequence", tc.s.Action)
		}
	}
}
