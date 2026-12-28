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
	askProcess    = windows.NewLazySystemDLL("ntdll.dll").NewProc("NtQueryInformationProcess")
	showWindow    = user32.NewProc("ShowWindow")
	isIconic      = user32.NewProc("IsIconic")
	setForeground = user32.NewProc("SetForegroundWindow")
)

const WindowsItself = "windows"

type User struct {
	Exe  string
	Path string
	Down int64
	Up   int64
}

type Usage struct {
	last    map[uint32][2]uint64
	paths   map[uint32]string
	at      time.Time
	in, out uint64
	smooth  map[string]User
	system  string
}

func moved(pid uint32) (v [2]uint64, ok bool) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return v, false
	}
	defer windows.CloseHandle(h)
	var n uint32
	r, _, _ := askProcess.Call(uintptr(h), 114, uintptr(unsafe.Pointer(&v[0])), unsafe.Sizeof(v), uintptr(unsafe.Pointer(&n)))
	return v, r == 0
}

func CanSeeUsers() bool {
	_, ok := moved(windows.GetCurrentProcessId())
	return ok
}

func (u *Usage) Take(in, out uint64) (users []User, down, up int64, ok bool) {
	s, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, 0, 0, false
	}
	defer windows.CloseHandle(s)
	if u.system == "" {
		dir, _ := windows.GetSystemWindowsDirectory()
		u.system = strings.ToLower(dir) + `\`
	}
	now := time.Now()
	gap := now.Sub(u.at).Seconds()
	next, paths, spent := map[uint32][2]uint64{}, map[uint32]string{}, map[string]User{}
	p := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err := windows.Process32First(s, &p); err == nil; err = windows.Process32Next(s, &p) {
		v, readable := moved(p.ProcessID)
		if !readable {
			continue
		}
		next[p.ProcessID] = v
		before, known := u.last[p.ProcessID]
		if !known || v[0] < before[0] || v[1] < before[1] || v == before {
			continue
		}
		path, seen := u.paths[p.ProcessID]
		if !seen || !strings.EqualFold(filepath.Base(path), windows.UTF16ToString(p.ExeFile[:])) {
			path = processPath(p.ProcessID)
		}
		if path == "" {
			continue
		}
		paths[p.ProcessID] = path
		exe := strings.ToLower(filepath.Base(path))
		if strings.HasPrefix(strings.ToLower(path), u.system) {
			exe, path = WindowsItself, ""
		}
		x := spent[exe]
		x.Exe, x.Path = exe, path
		x.Down += int64(float64(v[0]-before[0]) / gap)
		x.Up += int64(float64(v[1]-before[1]) / gap)
		spent[exe] = x
	}
	first := u.last == nil || gap > 10 || gap < .2 || in < u.in || out < u.out
	if !first {
		down, up = int64(float64(in-u.in)/gap), int64(float64(out-u.out)/gap)
	}
	u.last, u.paths, u.at, u.in, u.out = next, paths, now, in, out
	if first {
		u.smooth = nil
		return nil, 0, 0, len(next) > 0
	}
	u.smooth = settle(u.smooth, hidden(spent, down, up))
	for _, x := range u.smooth {
		users = append(users, x)
	}
	slices.SortFunc(users, func(a, b User) int {
		if d := b.Down + b.Up - a.Down - a.Up; d != 0 {
			return int(max(-1, min(1, d)))
		}
		return strings.Compare(a.Exe, b.Exe)
	})
	return users, down, up, len(next) > 0
}

func hidden(spent map[string]User, down, up int64) map[string]User {
	var in, out int64
	for exe, x := range spent {
		if x.Down > down*5/4+50_000 {
			x.Down = 0
		}
		if x.Up > up*5/4+50_000 {
			x.Up = 0
		}
		spent[exe] = x
		in, out = in+x.Down, out+x.Up
	}
	w := spent[WindowsItself]
	w.Exe = WindowsItself
	if rest := down - in; rest >= 100_000 && rest*10 >= down*3 {
		w.Down += rest
	}
	if rest := up - out; rest >= 100_000 && rest*10 >= up*3 {
		w.Up += rest
	}
	if w.Down+w.Up > 0 {
		spent[WindowsItself] = w
	}
	return spent
}

func settle(old, now map[string]User) map[string]User {
	out := map[string]User{}
	for exe, x := range now {
		if o, ok := old[exe]; ok {
			x.Down, x.Up = (x.Down+o.Down)/2, (x.Up+o.Up)/2
		}
		out[exe] = x
	}
	for exe, o := range old {
		if _, ok := now[exe]; !ok {
			o.Down, o.Up = o.Down/2, o.Up/2
			out[exe] = o
		}
	}
	for exe, x := range out {
		if x.Down+x.Up < 3000 {
			delete(out, exe)
		}
	}
	return out
}

func NameOf(path string) string { return friendly(Window{Path: path}) }

func Bring(exe string) bool {
	for _, w := range Windows() {
		if strings.EqualFold(filepath.Base(w.Path), exe) {
			if r, _, _ := isIconic.Call(uintptr(w.Handle)); r != 0 {
				showWindow.Call(uintptr(w.Handle), 9)
			}
			setForeground.Call(uintptr(w.Handle))
			return true
		}
	}
	return false
}

func Reopens(exe string) bool { return slices.Contains(loaders, exe) }
