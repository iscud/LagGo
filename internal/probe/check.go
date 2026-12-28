package probe

import (
	"slices"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	wlanapi          = windows.NewLazySystemDLL("wlanapi.dll")
	powrprof         = windows.NewLazySystemDLL("powrprof.dll")
	wlanOpen         = wlanapi.NewProc("WlanOpenHandle")
	wlanClose        = wlanapi.NewProc("WlanCloseHandle")
	wlanInterfaces   = wlanapi.NewProc("WlanEnumInterfaces")
	wlanQuery        = wlanapi.NewProc("WlanQueryInterface")
	wlanFree         = wlanapi.NewProc("WlanFreeMemory")
	powerScheme      = powrprof.NewProc("PowerGetActiveScheme")
	systemPower      = kernel32.NewProc("GetSystemPowerStatus")
	tickCount        = kernel32.NewProc("GetTickCount64")
	saverScheme      = windows.GUID{Data1: 0xa1841308, Data2: 0x3541, Data3: 0x4fab, Data4: [8]byte{0xbc, 0x81, 0xf7, 0x15, 0x56, 0xf2, 0x0b, 0x4a}}
	systemPrograms   = []string{"", "System", "Registry", "Memory Compression", "Secure System", "dwm.exe", "csrss.exe", "explorer.exe", "LagGo.exe", "vmmem", "MsMpEng.exe", "svchost.exe"}
	interfaceEntry   = uintptr(532)
	signalOffset     = uintptr(576)
	currentWiFi      = uintptr(7)
	connectionLength = uint32(588)
)

func WiFiSignal() (int, bool) {
	if wlanapi.Load() != nil {
		return 0, false
	}
	var version uint32
	var h windows.Handle
	if r, _, _ := wlanOpen.Call(2, 0, uintptr(unsafe.Pointer(&version)), uintptr(unsafe.Pointer(&h))); r != 0 {
		return 0, false
	}
	defer wlanClose.Call(uintptr(h), 0)
	var list unsafe.Pointer
	if r, _, _ := wlanInterfaces.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&list))); r != 0 || list == nil {
		return 0, false
	}
	defer wlanFree.Call(uintptr(list))
	for i := range uintptr(*(*uint32)(list)) {
		id := unsafe.Add(list, 8+i*interfaceEntry)
		var size, kind uint32
		var data unsafe.Pointer
		if r, _, _ := wlanQuery.Call(uintptr(h), uintptr(id), currentWiFi, 0, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&kind))); r != 0 || data == nil {
			continue
		}
		signal := 0
		if size >= connectionLength {
			signal = int(*(*uint32)(unsafe.Add(data, signalOffset)))
		}
		wlanFree.Call(uintptr(data))
		if signal > 0 {
			return min(signal, 100), true
		}
	}
	return 0, false
}

func PowerSaving() bool {
	var s struct {
		line, flag, percent, saver byte
		life, full                 uint32
	}
	if r, _, _ := systemPower.Call(uintptr(unsafe.Pointer(&s))); r != 0 && s.saver == 1 {
		return true
	}
	var id *windows.GUID
	if r, _, _ := powerScheme.Call(0, uintptr(unsafe.Pointer(&id))); r != 0 || id == nil {
		return false
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(id)))
	return *id == saverScheme
}

func GameMode() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\GameBar`, registry.QUERY_VALUE)
	if err != nil {
		return true
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("AutoGameModeEnabled")
	return err != nil || v != 0
}

func Uptime() time.Duration {
	r, _, _ := tickCount.Call()
	return time.Duration(r) * time.Millisecond
}

func SystemDiskFree() (gb int, ok bool) {
	dir, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		return 0, false
	}
	p, _ := windows.UTF16PtrFromString(dir[:3])
	var free uint64
	if windows.GetDiskFreeSpaceEx(p, &free, nil, nil) != nil {
		return 0, false
	}
	return int(free >> 30), true
}

type Program struct {
	Name string `json:"name"`
	CPU  int    `json:"cpu"`
	MB   int    `json:"mb"`
}

type usage struct {
	time   uint64
	memory uint64
}

func programs() map[string]usage {
	buf := make([]uint64, 64<<10)
	for {
		var need uint32
		if windows.NtQuerySystemInformation(windows.SystemProcessInformation, unsafe.Pointer(&buf[0]), uint32(len(buf)*8), &need) == nil {
			break
		}
		if len(buf) > 4<<20 {
			return nil
		}
		buf = make([]uint64, len(buf)*2)
	}
	out := map[string]usage{}
	p := unsafe.Pointer(&buf[0])
	for {
		s := (*windows.SYSTEM_PROCESS_INFORMATION)(p)
		if s.UniqueProcessID != 0 {
			n := s.ImageName.String()
			u := out[n]
			u.time += uint64(s.KernelTime + s.UserTime)
			u.memory += uint64(s.WorkingSetSize)
			out[n] = u
		}
		if s.NextEntryOffset == 0 {
			return out
		}
		p = unsafe.Add(p, s.NextEntryOffset)
	}
}

func Heavy(gap time.Duration, cores int, skip string) []Program {
	before := programs()
	start := time.Now()
	time.Sleep(gap)
	after := programs()
	total := float64(time.Since(start).Nanoseconds()/100) * float64(cores)
	out := []Program{}
	for name, u := range after {
		if slices.Contains(systemPrograms, name) || strings.EqualFold(name, skip) {
			continue
		}
		one := Program{Name: name, MB: int(u.memory >> 20)}
		if b, ok := before[name]; ok && u.time > b.time {
			one.CPU = int(float64(u.time-b.time) * 100 / total)
		}
		if one.CPU >= 8 || one.MB >= 1500 {
			out = append(out, one)
		}
	}
	slices.SortFunc(out, func(a, b Program) int { return (b.CPU*100 + b.MB) - (a.CPU*100 + a.MB) })
	return out[:min(len(out), 4)]
}
