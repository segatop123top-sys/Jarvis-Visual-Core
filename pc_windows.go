package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var desktopAPI = syscall.NewLazyDLL("user32.dll")

func winCall(name string, args ...uintptr) uintptr {
	v, _, _ := desktopAPI.NewProc(name).Call(args...)
	return v
}

type winInput struct {
	Kind uint32
	Pad  uint32
	Data [32]byte
}
type keyboardInput struct {
	VK, Scan uint16
	Flags    uint32
}
type mouseInput struct{ X, Y, Data, Flags uint32 }

func keyPair(vk, scan uint16) []winInput {
	var flags uint32
	if scan != 0 {
		flags = 4
	}
	pair := []winInput{{Kind: 1}, {Kind: 1}}
	for i := range pair {
		*(*keyboardInput)(unsafe.Pointer(&pair[i].Data)) = keyboardInput{vk, scan, flags | uint32(i*2)}
	}
	return pair
}

func pcInputs(s pcStep) []winInput {
	var batch []winInput
	switch s.Action {
	case "type":
		for _, c := range utf16.Encode([]rune(s.Value)) {
			batch = append(batch, keyPair(0, c)...)
		}
	case "key":
		batch = keyPair(pcKeys[s.Value], 0)
	case "click", "double":
		for _, flags := range []uint32{0x8001, 2, 4} {
			var item winInput
			*(*mouseInput)(unsafe.Pointer(&item.Data)) = mouseInput{uint32(s.X * 65535 / 1000), uint32(s.Y * 65535 / 1000), 0, flags}
			batch = append(batch, item)
		}
		if s.Action == "double" {
			batch = append(batch, batch[1], batch[2])
		}
	}
	return batch
}

func confirmPCStep(ctx context.Context, s pcStep) error {
	if !s.valid() {
		return errors.New("Некорректное действие.")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	target := winCall("GetForegroundWindow")
	var title [250]uint16
	winCall("GetWindowTextW", target, uintptr(unsafe.Pointer(&title[0])), uintptr(len(title)))
	verb := map[string]string{"open": "Открыть программу", "type": "Напечатать текст", "key": "Нажать клавишу", "click": "Щелчок", "double": "Двойной щелчок"}[s.Action]
	details := fmt.Sprintf("%s\n%q", verb, s.Value)
	if s.Action == "click" || s.Action == "double" {
		details = fmt.Sprintf("%s на основном мониторе\nX %.1f%%, Y %.1f%%", verb, float64(s.X)/10, float64(s.Y)/10)
	}
	if s.Action != "open" {
		details = fmt.Sprintf("Окно «%s»\n%s", syscall.UTF16ToString(title[:]), details)
	}
	body, _ := syscall.UTF16PtrFromString(details + "\n\nВыполнить это действие один раз?")
	caption, _ := syscall.UTF16PtrFromString("JARVIS · Подтверждение действия")
	// A native, default-No dialog is required even for requests from the local app.
	approved := winCall("MessageBoxW", 0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(caption)), 0x40000|0x10000|0x100|0x24)
	if approved != 6 || ctx.Err() != nil {
		return errors.New("Действие отменено.")
	}
	if s.Action == "open" {
		dir := os.Getenv("SystemRoot")
		if !filepath.IsAbs(dir) {
			return errors.New("Не найдена папка Windows.")
		}
		if s.Value != "explorer" {
			dir = filepath.Join(dir, "System32")
		}
		cmd := exec.Command(filepath.Join(dir, pcPrograms[s.Value]))
		if err := cmd.Start(); err != nil {
			return errors.New("Приложение недоступно.")
		}
		go func() { _ = cmd.Wait() }()
		return nil
	}
	if target == 0 || winCall("GetForegroundWindow") != target {
		return errors.New("Активное окно изменилось. Повтори действие.")
	}
	if s.Action == "click" || s.Action == "double" {
		w, h := winCall("GetSystemMetrics", 0), winCall("GetSystemMetrics", 1)
		if w == 0 || h == 0 {
			return errors.New("Монитор недоступен.")
		}
		x, y := uintptr(s.X)*(w-1)/1000, uintptr(s.Y)*(h-1)/1000
		under := winCall("WindowFromPoint", x|(y<<32))
		if under == 0 || winCall("GetAncestor", under, 2) != target {
			return errors.New("В выбранной точке другое окно. Сделай новый снимок.")
		}
	}
	batch := pcInputs(s)
	if len(batch) == 0 || ctx.Err() != nil || winCall("SendInput", uintptr(len(batch)), uintptr(unsafe.Pointer(&batch[0])), unsafe.Sizeof(batch[0])) != uintptr(len(batch)) {
		return errors.New("Windows не смогла выполнить действие полностью. Проверь окно.")
	}
	return nil
}
