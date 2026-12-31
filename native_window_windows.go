//go:build windows

package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

var (
	user32Native = syscall.NewLazyDLL("user32.dll")
	dwmapiNative = syscall.NewLazyDLL("dwmapi.dll")
	kernelNative = syscall.NewLazyDLL("kernel32.dll")
)

func nativeCall(dll *syscall.LazyDLL, name string, args ...uintptr) uintptr {
	v, _, _ := dll.NewProc(name).Call(args...)
	return v
}

// runNativeWindow opens the JARVIS UI in a native Windows window using
// WebView2. Unlike the previous Edge --app launch, this is a normal desktop
// window with our title/icon and a colored DWM caption, not a browser window.
func runNativeWindow(url, dataPath string) error {
	if err := os.MkdirAll(dataPath, 0o700); err != nil {
		return err
	}
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus: true,
		DataPath:  dataPath,
		WindowOptions: webview2.WindowOptions{
			Title:  "J.A.R.V.I.S. — Агент",
			Width:  1440,
			Height: 900,
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		return fmt.Errorf("WebView2 недоступен. Установи Microsoft Edge WebView2 Runtime")
	}
	defer w.Destroy()
	tuneNativeWindow(w.Window())
	w.Navigate(url)
	w.Run()
	return nil
}

func tuneNativeWindow(window unsafe.Pointer) {
	hwnd := uintptr(window)
	if hwnd == 0 {
		return
	}
	// Try our embedded icon resource IDs; the exact ID depends on the resource
	// compiler, so pick the first one that exists.
	hinst := nativeCall(kernelNative, "GetModuleHandleW", 0)
	for id := uintptr(1); id <= 5; id++ {
		icon := nativeCall(user32Native, "LoadImageW", hinst, id, 1, 0, 0, 0x40|0x8000) // IMAGE_ICON, LR_DEFAULTSIZE|LR_SHARED
		if icon != 0 {
			nativeCall(user32Native, "SendMessageW", hwnd, 0x0080, 1, icon) // WM_SETICON, ICON_BIG
			nativeCall(user32Native, "SendMessageW", hwnd, 0x0080, 0, icon) // ICON_SMALL
			break
		}
	}
	// Dark mode + colored caption/border on Windows 11; unsupported attributes
	// simply return an error on older Windows builds.
	dark := int32(1)
	nativeCall(dwmapiNative, "DwmSetWindowAttribute", hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
	caption := uint32(0x0027160B) // #0B1627 in COLORREF (BGR)
	nativeCall(dwmapiNative, "DwmSetWindowAttribute", hwnd, 35, uintptr(unsafe.Pointer(&caption)), 4)
	textColor := uint32(0x00EAF6FF)
	nativeCall(dwmapiNative, "DwmSetWindowAttribute", hwnd, 36, uintptr(unsafe.Pointer(&textColor)), 4)
	border := uint32(0x0066A8D6)
	nativeCall(dwmapiNative, "DwmSetWindowAttribute", hwnd, 34, uintptr(unsafe.Pointer(&border)), 4)
}
