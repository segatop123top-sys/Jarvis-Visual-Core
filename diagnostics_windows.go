package main

import (
	"context"
	"encoding/csv"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var systemStats = struct {
	sync.Mutex
	at          time.Time
	values      map[string]any
	idle, total uint64
}{}

var kernel = syscall.NewLazyDLL("kernel32.dll")
var systemTimes = kernel.NewProc("GetSystemTimes")
var memoryStatus = kernel.NewProc("GlobalMemoryStatusEx")

func readMachine() map[string]any {
	out := map[string]any{}
	diskStats(out)
	var idle, kernelTime, user uint64
	if ok, _, _ := systemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernelTime)), uintptr(unsafe.Pointer(&user))); ok != 0 {
		total := kernelTime + user
		if systemStats.total != 0 && total > systemStats.total && idle >= systemStats.idle {
			dt := total - systemStats.total
			if idle-systemStats.idle <= dt {
				out["cpu"] = 100 * (1 - float64(idle-systemStats.idle)/float64(dt))
			}
		}
		systemStats.idle, systemStats.total = idle, total
	}
	var mem struct {
		Size, Load       uint32
		Total, Available uint64
		Other            [5]uint64
	}
	mem.Size = uint32(unsafe.Sizeof(mem))
	if ok, _, _ := memoryStatus.Call(uintptr(unsafe.Pointer(&mem))); ok != 0 {
		out["ramTotal"] = mem.Total >> 20
		out["ramUsed"] = (mem.Total - mem.Available) >> 20
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2200*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "nvidia-smi.exe", "--query-gpu=name,utilization.gpu,memory.used,memory.total,temperature.gpu", "--format=csv,noheader,nounits")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if data, err := cmd.Output(); err == nil {
		row, err := csv.NewReader(strings.NewReader(string(data))).Read()
		if err == nil && len(row) == 5 {
			out["gpuName"] = strings.TrimSpace(row[0])
			for i, k := range []string{"gpu", "vramUsed", "vramTotal", "gpuTemp"} {
				if v, err := strconv.ParseFloat(strings.TrimSpace(row[i+1]), 64); err == nil && v >= 0 {
					out[k] = v
				}
			}
		}
	}
	return out
}

func diagnosticsHandler(w http.ResponseWriter, r *http.Request) {
	systemStats.Lock()
	if time.Since(systemStats.at) > 1500*time.Millisecond {
		systemStats.values = readMachine()
		systemStats.at = time.Now()
	}
	snapshot := systemStats.values
	systemStats.Unlock()
	writeJSON(w, 200, snapshot)
}
