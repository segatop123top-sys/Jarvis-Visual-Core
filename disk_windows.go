package main

import (
	"math"
	"syscall"
	"unsafe"
)

// English counter paths work on localized Windows. PDH needs a previous sample.
// readMachine holds the diagnostics lock for the lifetime of each collection.
var pdh = syscall.NewLazyDLL("pdh.dll")
var pdhOpen = pdh.NewProc("PdhOpenQueryW")
var pdhAdd = pdh.NewProc("PdhAddEnglishCounterW")
var pdhCollect = pdh.NewProc("PdhCollectQueryData")
var pdhValue = pdh.NewProc("PdhGetFormattedCounterValue")
var diskQuery, diskIdle, diskBytes uintptr

func diskStats(out map[string]any) {
	if diskQuery == 0 {
		if rc, _, _ := pdhOpen.Call(0, 0, uintptr(unsafe.Pointer(&diskQuery))); rc != 0 {
			return
		}
		for path, dst := range map[string]*uintptr{
			`\PhysicalDisk(_Total)\% Idle Time`:    &diskIdle,
			`\PhysicalDisk(_Total)\Disk Bytes/sec`: &diskBytes,
		} {
			pathW, _ := syscall.UTF16PtrFromString(path)
			pdhAdd.Call(diskQuery, uintptr(unsafe.Pointer(pathW)), 0, uintptr(unsafe.Pointer(dst)))
		}
	}
	if rc, _, _ := pdhCollect.Call(diskQuery); rc != 0 {
		return
	}
	for key, handle := range map[string]uintptr{"disk": diskIdle, "diskBytes": diskBytes} {
		if handle == 0 {
			continue
		}
		var sample struct {
			Status, Padding uint32
			Value           float64
		}
		if rc, _, _ := pdhValue.Call(handle, 0x200, 0, uintptr(unsafe.Pointer(&sample))); rc == 0 && sample.Status <= 1 && !math.IsNaN(sample.Value) && !math.IsInf(sample.Value, 0) {
			if key == "disk" {
				sample.Value = 100 - math.Min(100, math.Max(0, sample.Value))
			}
			out[key] = sample.Value
		}
	}
}
