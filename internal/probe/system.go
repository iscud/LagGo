package probe

import (
	"errors"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32             = windows.NewLazySystemDLL("kernel32.dll")
	getSystemTimes       = kernel32.NewProc("GetSystemTimes")
	globalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
)

type memoryStatus struct {
	length, load                                       uint32
	total, free, pageTotal, pageFree, virtual, vf, ext uint64
}

func Memory() int {
	m := memoryStatus{}
	m.length = uint32(unsafe.Sizeof(m))
	if r, _, _ := globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&m))); r == 0 {
		return 0
	}
	return int(m.load)
}

type CPU struct {
	idle, total uint64
	apps        map[uint32]uint64
	buf         []uint64
	Roblox      bool
}

func ticks(f windows.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }

func (c *CPU) Load() int {
	var idle, kernel, user windows.Filetime
	if r, _, _ := getSystemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user))); r == 0 {
		return 0
	}
	i, t := ticks(idle), ticks(kernel)+ticks(user)
	di, dt := i-c.idle, t-c.total
	first := c.total == 0
	c.idle, c.total = i, t
	if first || dt == 0 || di > dt {
		return 0
	}
	return int((dt - di) * 100 / dt)
}

func (c *CPU) Busiest() string {
	if c.buf == nil {
		c.buf = make([]uint64, 64<<10)
	}
	for {
		var need uint32
		err := windows.NtQuerySystemInformation(windows.SystemProcessInformation, unsafe.Pointer(&c.buf[0]), uint32(len(c.buf)*8), &need)
		if err == nil {
			break
		}
		if !errors.Is(err, windows.STATUS_INFO_LENGTH_MISMATCH) || len(c.buf) > 4<<20 {
			return ""
		}
		c.buf = make([]uint64, len(c.buf)*2)
	}
	next := make(map[uint32]uint64, len(c.apps)+16)
	var name string
	var most uint64
	c.Roblox = false
	p := unsafe.Pointer(&c.buf[0])
	for {
		s := (*windows.SYSTEM_PROCESS_INFORMATION)(p)
		id := uint32(s.UniqueProcessID)
		used := uint64(s.KernelTime + s.UserTime)
		if id != 0 {
			next[id] = used
			image := s.ImageName.String()
			c.Roblox = c.Roblox || image == "RobloxPlayerBeta.exe"
			if before, ok := c.apps[id]; ok && used > before && used-before > most {
				most, name = used-before, image
			}
		}
		if s.NextEntryOffset == 0 {
			break
		}
		p = unsafe.Add(p, s.NextEntryOffset)
	}
	c.apps = next
	return name
}

type Stall struct{ worst atomic.Int64 }

func (s *Stall) Run(done <-chan struct{}) {
	t := time.NewTicker(25 * time.Millisecond)
	defer t.Stop()
	last := time.Now()
	for {
		select {
		case <-done:
			return
		case <-t.C:
			now := time.Now()
			if gap := now.Sub(last).Milliseconds(); gap > s.worst.Load() {
				s.worst.Store(gap)
			}
			last = now
		}
	}
}

func (s *Stall) Take() int { return int(s.worst.Swap(0)) }
