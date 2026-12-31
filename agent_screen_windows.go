//go:build windows

package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"syscall"
	"unsafe"
)

var gdi32 = syscall.NewLazyDLL("gdi32.dll")

func gdiCall(name string, args ...uintptr) uintptr {
	v, _, _ := gdi32.NewProc(name).Call(args...)
	return v
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

// captureScreenJPEG captures the primary monitor using GDI and returns a
// base64 JPEG. It is the "eyes" primitive for the autonomous agent; it does
// not use the browser share picker.
func captureScreenJPEG() (string, error) {
	screenDC := winCall("GetDC", 0)
	if screenDC == 0 {
		return "", fmt.Errorf("не удалось получить контекст экрана")
	}
	defer winCall("ReleaseDC", 0, screenDC)
	sw := int(winCall("GetSystemMetrics", 0))
	sh := int(winCall("GetSystemMetrics", 1))
	if sw <= 0 || sh <= 0 {
		return "", fmt.Errorf("не удалось определить размер экрана")
	}
	w, h := sw, sh
	if w > 1280 {
		h = h * 1280 / w
		w = 1280
	}
	if h > 960 {
		w = w * 960 / h
		h = 960
	}
	memDC := gdiCall("CreateCompatibleDC", screenDC)
	if memDC == 0 {
		return "", fmt.Errorf("не удалось создать контекст памяти")
	}
	defer gdiCall("DeleteDC", memDC)
	hbmp := gdiCall("CreateCompatibleBitmap", screenDC, uintptr(w), uintptr(h))
	if hbmp == 0 {
		return "", fmt.Errorf("не удалось создать буфер снимка")
	}
	defer gdiCall("DeleteObject", hbmp)
	old := gdiCall("SelectObject", memDC, hbmp)
	defer gdiCall("SelectObject", memDC, old)
	gdiCall("SetStretchBltMode", memDC, 4) // HALFTONE
	if gdiCall("StretchBlt", memDC, 0, 0, uintptr(w), uintptr(h), screenDC, 0, 0, uintptr(sw), uintptr(sh), 0x00CC0020|0x40000000) == 0 {
		return "", fmt.Errorf("не удалось скопировать экран")
	}
	bi := bitmapInfoHeader{
		Size:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		Width:       int32(w),
		Height:      -int32(h),
		Planes:      1,
		BitCount:    32,
		Compression: 0,
	}
	pixels := make([]byte, w*h*4)
	if gdiCall("GetDIBits", memDC, hbmp, 0, uintptr(h), uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&bi)), 0) == 0 {
		return "", fmt.Errorf("не удалось прочитать пиксели экрана")
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			src := (y*w + x) * 4
			dst := (y*w + x) * 4
			img.Pix[dst] = pixels[src+2]
			img.Pix[dst+1] = pixels[src+1]
			img.Pix[dst+2] = pixels[src]
			img.Pix[dst+3] = 255
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 78}); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
