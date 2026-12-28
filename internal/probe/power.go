package probe

import (
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	setScheme    = powrprof.NewProc("PowerSetActiveScheme")
	postMessage  = user32.NewProc("PostMessageW")
	fastScheme   = windows.GUID{Data1: 0x8c5e7fda, Data2: 0xe8bf, Data3: 0x4a96, Data4: [8]byte{0x9a, 0x85, 0xa6, 0xe2, 0x3a, 0x8c, 0x63, 0x5c}}
	bestScheme   = windows.GUID{Data1: 0xe9a42b02, Data2: 0xd5df, Data3: 0x448d, Data4: [8]byte{0xaa, 0x00, 0x03, 0xf1, 0x47, 0x49, 0xeb, 0x61}}
	loaders      = []string{"steam.exe", "epicgameslauncher.exe", "qbittorrent.exe", "utorrent.exe", "bittorrent.exe", "idman.exe", "eadesktop.exe", "battle.net.exe", "galaxyclient.exe", "ubisoftconnect.exe", "onedrive.exe", "fdm.exe", "jdownloader2.exe", "transmission-qt.exe"}
	untouchables = []string{"explorer.exe", "laggo.exe", "taskmgr.exe", "applicationframehost.exe", "systemsettings.exe", "textinputhost.exe"}
)

func ActivePlan() (windows.GUID, bool) {
	var id *windows.GUID
	if r, _, _ := powerScheme.Call(0, uintptr(unsafe.Pointer(&id))); r != 0 || id == nil {
		return windows.GUID{}, false
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(id)))
	return *id, true
}

func SetPlan(id windows.GUID) bool {
	r, _, _ := setScheme.Call(0, uintptr(unsafe.Pointer(&id)))
	return r == 0
}

func FastPlan() (old windows.GUID, changed, ok bool) {
	old, ok = ActivePlan()
	if !ok || old == fastScheme || old == bestScheme {
		return old, false, ok
	}
	ok = SetPlan(fastScheme)
	return old, ok, ok
}

func IsFast(id windows.GUID) bool { return id == fastScheme }

type Running struct {
	Exe   string
	Name  string
	Path  string
	CPU   int
	MB    int
	Loads bool
}

func Closable(gap time.Duration, cores int, skip string) []Running {
	before, start := programs(), time.Now()
	time.Sleep(gap)
	after := programs()
	total := float64(time.Since(start).Nanoseconds()/100) * float64(cores)
	system, _ := windows.GetSystemWindowsDirectory()
	usage := map[string]Running{}
	for name, u := range after {
		low := strings.ToLower(name)
		x := usage[low]
		x.MB += int(u.memory >> 20)
		if b, ok := before[name]; ok && u.time > b.time {
			x.CPU += int(float64(u.time-b.time) * 100 / total)
		}
		usage[low] = x
	}
	out, seen := []Running{}, map[string]bool{}
	for _, w := range Windows() {
		exe := strings.ToLower(filepath.Base(w.Path))
		if w.Path == "" || seen[exe] || exe == strings.ToLower(skip) || slices.Contains(untouchables, exe) || strings.HasPrefix(strings.ToLower(w.Path), strings.ToLower(system)+`\`) {
			continue
		}
		seen[exe] = true
		x := usage[exe]
		x.Exe, x.Path, x.Name, x.Loads = exe, w.Path, friendly(w), slices.Contains(loaders, exe)
		if x.Loads || x.CPU >= 2 || x.MB >= 150 {
			out = append(out, x)
		}
	}
	slices.SortFunc(out, func(a, b Running) int { return (b.CPU*100 + b.MB) - (a.CPU*100 + a.MB) })
	return out[:min(len(out), 12)]
}

func friendly(w Window) string {
	if name := description(w.Path); name != "" {
		return name
	}
	return strings.TrimSuffix(filepath.Base(w.Path), filepath.Ext(w.Path))
}

func description(path string) string {
	size, err := windows.GetFileVersionInfoSize(path, nil)
	if err != nil || size == 0 || size > 1<<20 {
		return ""
	}
	data := make([]byte, size)
	if windows.GetFileVersionInfo(path, 0, size, unsafe.Pointer(&data[0])) != nil {
		return ""
	}
	var codes *[2]uint16
	var n uint32
	if windows.VerQueryValue(unsafe.Pointer(&data[0]), `\VarFileInfo\Translation`, unsafe.Pointer(&codes), &n) != nil || n < 4 {
		return ""
	}
	hex := func(v uint16) string {
		const digits = "0123456789abcdef"
		return string([]byte{digits[v>>12], digits[v>>8&15], digits[v>>4&15], digits[v&15]})
	}
	var text *uint16
	if windows.VerQueryValue(unsafe.Pointer(&data[0]), `\StringFileInfo\`+hex(codes[0])+hex(codes[1])+`\FileDescription`, unsafe.Pointer(&text), &n) != nil || n == 0 {
		return ""
	}
	name := []rune(strings.TrimSpace(windows.UTF16ToString(unsafe.Slice(text, n))))
	return string(name[:min(len(name), 40)])
}

func windowsOf(list []string) []windows.HWND {
	var out []windows.HWND
	for _, w := range Windows() {
		exe := strings.ToLower(filepath.Base(w.Path))
		if slices.Contains(list, exe) && !slices.Contains(untouchables, exe) {
			out = append(out, w.Handle)
		}
	}
	return out
}

func AskToClose(list []string, wait time.Duration) (stayed []string) {
	for _, w := range windowsOf(list) {
		postMessage.Call(uintptr(w), 0x10, 0, 0)
	}
	end := time.Now().Add(wait)
	for time.Now().Before(end) && len(windowsOf(list)) > 0 {
		time.Sleep(150 * time.Millisecond)
	}
	for _, w := range Windows() {
		if exe := strings.ToLower(filepath.Base(w.Path)); slices.Contains(list, exe) && !slices.Contains(stayed, exe) {
			stayed = append(stayed, exe)
		}
	}
	return stayed
}
