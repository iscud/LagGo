package main

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

type running struct {
	PID     uint32 `json:"pid"`
	Version string `json:"version"`
}

var leaveEvent = windows.StringToUTF16Ptr(`Local\LagGoLeave`)

func replaceRunning(dir, version string) {
	data, err := os.ReadFile(filepath.Join(dir, "running.json"))
	if err != nil {
		return
	}
	var r running
	if json.Unmarshal(data, &r) != nil || r.Version == version || r.PID == 0 {
		return
	}
	event, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, leaveEvent)
	if err != nil {
		return
	}
	defer windows.CloseHandle(event)
	p, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, r.PID)
	if err != nil {
		return
	}
	defer windows.CloseHandle(p)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(p, 0, &buf[0], &n) != nil || !strings.HasPrefix(strings.ToLower(filepath.Base(windows.UTF16ToString(buf[:n]))), "laggo") {
		return
	}
	if windows.SetEvent(event) == nil {
		_, _ = windows.WaitForSingleObject(p, uint32((10 * time.Second).Milliseconds()))
	}
}

func (d *desktop) watchReplace(dir, version string) {
	data, _ := json.Marshal(running{uint32(os.Getpid()), version})
	if err := os.WriteFile(filepath.Join(dir, "running.json"), data, 0o600); err != nil {
		slog.Warn("running", "error", err)
	}
	event, err := windows.CreateEvent(nil, 0, 0, leaveEvent)
	if err != nil {
		slog.Warn("event", "error", err)
		return
	}
	go func() {
		if r, err := windows.WaitForSingleObject(event, windows.INFINITE); err == nil && r == windows.WAIT_OBJECT_0 {
			d.Quit()
		}
	}()
}
