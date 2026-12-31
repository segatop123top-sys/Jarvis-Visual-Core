//go:build windows

package main

import (
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

func hideProcessWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

var agentKeyMap = map[string]uint16{
	"enter": 13, "tab": 9, "esc": 27, "escape": 27, "backspace": 8, "space": 32,
	"up": 38, "down": 40, "left": 37, "right": 39, "pageup": 33, "pagedown": 34,
	"home": 36, "end": 35, "insert": 45, "delete": 46,
	"ctrl": 17, "control": 17, "shift": 16, "alt": 18, "win": 91,
	"f1": 112, "f2": 113, "f3": 114, "f4": 115, "f5": 116, "f6": 117,
	"f7": 118, "f8": 119, "f9": 120, "f10": 121, "f11": 122, "f12": 123,
}

func agentKeyCode(name string) (uint16, error) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return 0, fmt.Errorf("пустая клавиша")
	}
	if vk, ok := agentKeyMap[key]; ok {
		return vk, nil
	}
	if len([]rune(key)) == 1 {
		r := []rune(key)[0]
		if r >= 'a' && r <= 'z' {
			return uint16(r - 'a' + 'A'), nil
		}
		if r >= '0' && r <= '9' {
			return uint16(r), nil
		}
		vk := winCall("VkKeyScanW", uintptr(r))
		if vk != 0 && vk != ^uintptr(0) {
			return uint16(vk & 0xff), nil
		}
	}
	return 0, fmt.Errorf("неизвестная клавиша: %s", name)
}

func agentKeyEvent(vk uint16, up bool) winInput {
	var item winInput
	item.Kind = 1
	flags := uint32(0)
	if up {
		flags = 2
	}
	*(*keyboardInput)(unsafe.Pointer(&item.Data)) = keyboardInput{VK: vk, Flags: flags}
	return item
}

func agentSend(batch []winInput) error {
	if len(batch) == 0 {
		return nil
	}
	if winCall("SendInput", uintptr(len(batch)), uintptr(unsafe.Pointer(&batch[0])), unsafe.Sizeof(batch[0])) != uintptr(len(batch)) {
		return fmt.Errorf("Windows не выполнила ввод полностью")
	}
	return nil
}

func agentTypeText(text string) error {
	var batch []winInput
	for _, r := range text {
		switch r {
		case '\n':
			batch = append(batch, keyPair(13, 0)...)
		case '\r':
			continue
		case '\t':
			batch = append(batch, keyPair(9, 0)...)
		default:
			for _, c := range utf16.Encode([]rune{r}) {
				batch = append(batch, keyPair(0, c)...)
			}
		}
	}
	return agentSend(batch)
}

func agentPressKey(name string) error {
	vk, err := agentKeyCode(name)
	if err != nil {
		return err
	}
	return agentSend(keyPair(vk, 0))
}

func agentHotkey(keys []string) error {
	if len(keys) == 0 {
		return fmt.Errorf("пустое сочетание клавиш")
	}
	vks := make([]uint16, 0, len(keys))
	for _, k := range keys {
		vk, err := agentKeyCode(k)
		if err != nil {
			return err
		}
		vks = append(vks, vk)
	}
	modifiers := map[uint16]bool{16: true, 17: true, 18: true, 91: true, 92: true}
	var batch []winInput
	var mods []uint16
	for _, vk := range vks[:len(vks)-1] {
		if modifiers[vk] {
			batch = append(batch, agentKeyEvent(vk, false))
			mods = append(mods, vk)
		}
	}
	last := vks[len(vks)-1]
	batch = append(batch, agentKeyEvent(last, false), agentKeyEvent(last, true))
	for i := len(mods) - 1; i >= 0; i-- {
		batch = append(batch, agentKeyEvent(mods[i], true))
	}
	return agentSend(batch)
}

func agentMouseMoveInput(x, y int) winInput {
	var item winInput
	*(*mouseInput)(unsafe.Pointer(&item.Data)) = mouseInput{
		X:     uint32(x * 65535 / 1000),
		Y:     uint32(y * 65535 / 1000),
		Flags: 0x8001, // MOVE | ABSOLUTE
	}
	return item
}

func agentMouseButton(button string, down bool) (winInput, error) {
	var item winInput
	var flag uint32
	switch strings.ToLower(button) {
	case "left", "":
		if down {
			flag = 2
		} else {
			flag = 4
		}
	case "right":
		if down {
			flag = 8
		} else {
			flag = 16
		}
	case "middle":
		if down {
			flag = 32
		} else {
			flag = 64
		}
	default:
		return item, fmt.Errorf("неизвестная кнопка мыши: %s", button)
	}
	*(*mouseInput)(unsafe.Pointer(&item.Data)) = mouseInput{Flags: flag}
	return item, nil
}

func agentMoveMouse(x, y int) error {
	return agentSend([]winInput{agentMouseMoveInput(x, y)})
}

func agentClick(x, y int, button string, count int) error {
	if count < 1 {
		count = 1
	}
	if count > 3 {
		count = 3
	}
	batch := []winInput{agentMouseMoveInput(x, y)}
	for i := 0; i < count; i++ {
		down, err := agentMouseButton(button, true)
		if err != nil {
			return err
		}
		up, _ := agentMouseButton(button, false)
		batch = append(batch, down, up)
	}
	return agentSend(batch)
}

func agentDrag(x1, y1, x2, y2 int) error {
	down, _ := agentMouseButton("left", true)
	up, _ := agentMouseButton("left", false)
	return agentSend([]winInput{
		agentMouseMoveInput(x1, y1),
		down,
		agentMouseMoveInput(x2, y2),
		up,
	})
}

func agentScroll(x, y, delta int) error {
	if delta > 120 {
		delta = 120
	}
	if delta < -120 {
		delta = -120
	}
	var item winInput
	*(*mouseInput)(unsafe.Pointer(&item.Data)) = mouseInput{
		Data:  uint32(int32(delta * 120)),
		Flags: 0x0800, // WHEEL
	}
	return agentSend([]winInput{agentMouseMoveInput(x, y), item})
}

var agentWindowsMu sync.Mutex

type agentWindow struct {
	Handle uintptr
	PID    uint32
	Title  string
}

func agentEnumerateWindows() []agentWindow {
	agentWindowsMu.Lock()
	defer agentWindowsMu.Unlock()
	var windows []agentWindow
	cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		if winCall("IsWindowVisible", hwnd) == 0 {
			return 1
		}
		n := winCall("GetWindowTextLengthW", hwnd)
		if n == 0 || n > 512 {
			return 1
		}
		buf := make([]uint16, n+1)
		winCall("GetWindowTextW", hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		title := strings.TrimSpace(syscall.UTF16ToString(buf))
		if title == "" {
			return 1
		}
		var pid uint32
		winCall("GetWindowThreadProcessId", hwnd, uintptr(unsafe.Pointer(&pid)))
		windows = append(windows, agentWindow{Handle: hwnd, PID: pid, Title: title})
		return 1
	})
	winCall("EnumWindows", cb, 0)
	return windows
}

func agentListWindows() (string, string, error) {
	windows := agentEnumerateWindows()
	if len(windows) == 0 {
		return "Видимых окон нет.", "", nil
	}
	var b strings.Builder
	for i, w := range windows {
		if i >= 100 {
			b.WriteString("…список ограничен 100 окнами\n")
			break
		}
		fmt.Fprintf(&b, "pid=%d hwnd=%d title=%s\n", w.PID, w.Handle, w.Title)
	}
	return b.String(), "", nil
}

func agentFocusWindow(title string) (string, string, error) {
	want := strings.ToLower(strings.TrimSpace(title))
	if want == "" {
		return "", "", fmt.Errorf("нужен title")
	}
	for _, w := range agentEnumerateWindows() {
		if strings.Contains(strings.ToLower(w.Title), want) {
			winCall("ShowWindow", w.Handle, 9)
			winCall("BringWindowToTop", w.Handle)
			ok := winCall("SetForegroundWindow", w.Handle)
			if ok == 0 {
				return "", "", fmt.Errorf("не удалось активировать окно «%s»", w.Title)
			}
			return "Активировано окно: " + w.Title, "", nil
		}
	}
	return "", "", fmt.Errorf("окно «%s» не найдено", title)
}
