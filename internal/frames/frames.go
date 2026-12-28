package frames

import (
	"errors"
	"slices"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	advapi32     = windows.NewLazySystemDLL("advapi32.dll")
	startTrace   = advapi32.NewProc("StartTraceW")
	controlTrace = advapi32.NewProc("ControlTraceW")
	enableTrace  = advapi32.NewProc("EnableTraceEx2")
	openTrace    = advapi32.NewProc("OpenTraceW")
	processTrace = advapi32.NewProc("ProcessTrace")
	closeTrace   = advapi32.NewProc("CloseTrace")

	sources = []source{
		{windows.GUID{Data1: 0xCA11C036, Data2: 0x0102, Data3: 0x4A2D, Data4: [8]byte{0xA6, 0xAD, 0xF0, 0x3C, 0xFE, 0xD5, 0xD3, 0xC9}}, 42, 0, 0, 0},
		{windows.GUID{Data1: 0x783ACA0A, Data2: 0x790E, Data3: 0x4D7F, Data4: [8]byte{0x84, 0x51, 0xAA, 0x85, 0x05, 0x11, 0xC6, 0xB9}}, 1, 0, 0, 0},
		{windows.GUID{Data1: 0x802EC45A, Data2: 0x1E99, Data3: 0x4B83, Data4: [8]byte{0x99, 0x20, 0x87, 0xC9, 0x82, 0x77, 0xBA, 0x9D}}, 184, 0x8000000, 0, 0},
	}

	ErrDenied = errors.New("denied")
)

const (
	sessionName = "LagGoFrames"
	keep        = 10 * time.Second
	stopTrace   = 1
	badHandle   = ^uint64(0)
)

type source struct {
	provider windows.GUID
	event    uint16
	keyword  uint64
	also     uint16
	third    uint16
}

type properties struct {
	size, provider                             uint32
	history                                    uint64
	stamp                                      int64
	id                                         windows.GUID
	clock, flags                               uint32
	bufferSize, minimum, maximum, fileSize     uint32
	mode, flush, enable                        uint32
	age                                        int32
	buffers, free, lost, written, logLost, rtl uint32
	thread                                     uintptr
	fileOffset, nameOffset                     uint32
	name                                       [64]uint16
}

type filter struct {
	in, reserved uint8
	count        uint16
	id           [3]uint16
}

type descriptor struct {
	data       uint64
	size, kind uint32
}

type parameters struct {
	version, property, control uint32
	source                     windows.GUID
	filters                    *descriptor
	count                      uint32
}

type logFile struct {
	file, session        *uint16
	now                  int64
	read, mode           uint32
	event                [88]byte
	header               [280]byte
	buffer               uintptr
	size, filled, missed uint32
	record               uintptr
	kernel               uint32
	context              uintptr
}

type record struct {
	size, kind, flags, property uint16
	thread, process             uint32
	stamp                       int64
	provider                    windows.GUID
	event                       uint16
	version                     uint8
	_                           [43]byte
	length                      uint16
	_                           [8]byte
	data                        unsafe.Pointer
}

type session struct {
	id, trace uint64
	ended     chan struct{}
}

type Counter struct {
	mu    sync.Mutex
	run   *session
	pid   uint32
	times [3][]int64
}

type Rate struct {
	FPS   int
	Low   int
	Worst int
}

var (
	active   *Counter
	activeMu sync.Mutex
	receive  = windows.NewCallback(func(r *record) uintptr {
		activeMu.Lock()
		c := active
		activeMu.Unlock()
		if c != nil {
			c.take(r)
		}
		return 0
	})
)

func blank() *properties {
	p := &properties{flags: 0x20000, clock: 1, bufferSize: 64, minimum: 4, maximum: 16, mode: 0x100, flush: 1}
	p.size = uint32(unsafe.Sizeof(*p))
	p.nameOffset = uint32(unsafe.Offsetof(p.name))
	return p
}

func Start() (*Counter, error) {
	c := &Counter{}
	activeMu.Lock()
	active = c
	activeMu.Unlock()
	run, err := listen(sessionName, sources, receive, 0)
	if err != nil {
		c.forget()
		return nil, err
	}
	c.run = run
	return c, nil
}

func listen(title string, wanted []source, each uintptr, quick uint32) (*session, error) {
	name := windows.StringToUTF16Ptr(title)
	controlTrace.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(blank())), stopTrace)
	c, setup := &session{ended: make(chan struct{})}, blank()
	if quick > 0 {
		setup.mode, setup.flush = setup.mode|0x10, quick
	}
	if r, _, _ := startTrace.Call(uintptr(unsafe.Pointer(&c.id)), uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(setup))); r != 0 {
		if windows.Errno(r) == windows.ERROR_ACCESS_DENIED {
			return nil, ErrDenied
		}
		return nil, windows.Errno(r)
	}
	on := 0
	var last error
	for _, s := range wanted {
		f := &filter{in: 1, count: 1, id: [3]uint16{s.event, s.also, s.third}}
		for _, id := range f.id[1:] {
			if id != 0 {
				f.count++
			}
		}
		d := &descriptor{data: uint64(uintptr(unsafe.Pointer(f))), size: uint32(4 + f.count*2), kind: 0x80000200}
		p := &parameters{version: 2, filters: d, count: 1}
		r, _, _ := enableTrace.Call(uintptr(c.id), uintptr(unsafe.Pointer(&s.provider)), 1, 5, uintptr(s.keyword), 0, 0, uintptr(unsafe.Pointer(p)))
		keepAlive(f, d, p)
		if r == 0 {
			on++
		} else {
			last = windows.Errno(r)
		}
	}
	if on == 0 {
		c.stop()
		if last == windows.ERROR_ACCESS_DENIED {
			return nil, ErrDenied
		}
		return nil, last
	}
	l := &logFile{session: name, mode: 0x100 | 0x10000000, record: each}
	h, _, err := openTrace.Call(uintptr(unsafe.Pointer(l)))
	if uint64(h) == badHandle {
		c.stop()
		return nil, err
	}
	c.trace = uint64(h)
	go func() {
		defer close(c.ended)
		processTrace.Call(uintptr(unsafe.Pointer(&c.trace)), 1, 0, 0)
	}()
	return c, nil
}

func (c *session) stop() {
	controlTrace.Call(uintptr(c.id), 0, uintptr(unsafe.Pointer(blank())), stopTrace)
}

func (c *session) close() {
	c.stop()
	closeTrace.Call(uintptr(c.trace))
	select {
	case <-c.ended:
	case <-time.After(3 * time.Second):
	}
}

func (c *Counter) Close() {
	c.run.close()
	c.forget()
}

func (c *Counter) forget() {
	activeMu.Lock()
	if active == c {
		active = nil
	}
	activeMu.Unlock()
}

func (c *Counter) take(r *record) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if r.process != c.pid || c.pid == 0 {
		return
	}
	for i := range sources {
		if r.event == sources[i].event && r.provider == sources[i].provider {
			list := append(c.times[i], r.stamp)
			if first := r.stamp - int64(keep/100); len(list) > 64 && list[0] < first {
				n, _ := slices.BinarySearch(list, first)
				list = slices.Delete(list, 0, n)
			}
			c.times[i] = list
			return
		}
	}
}

func (c *Counter) Rate(pid uint32) (Rate, bool) {
	at := clock()
	c.mu.Lock()
	defer c.mu.Unlock()
	if pid != c.pid {
		c.pid, c.times = pid, [3][]int64{}
		return Rate{}, false
	}
	for _, list := range c.times {
		if len(list) >= 3 && at-list[len(list)-1] < int64(4*time.Second/100) {
			return measure(list, at), true
		}
	}
	return Rate{}, false
}

const second = int64(time.Second / 100)

func measure(list []int64, now int64) Rate {
	list = slices.Sorted(slices.Values(list))
	end := list[len(list)-1]
	if now-end > 2*second {
		end = now - second
	}
	i, _ := slices.BinarySearch(list, end-second)
	recent := list[i:]
	r := Rate{}
	if len(recent) >= 2 {
		if d := recent[len(recent)-1] - recent[0]; d > 0 {
			r.FPS = int((int64(len(recent)-1)*second + d/2) / d)
		}
	}
	gaps := make([]int64, 0, len(list))
	for k := 1; k < len(list); k++ {
		gaps = append(gaps, list[k]-list[k-1])
	}
	for k := 1; k < len(recent); k++ {
		r.Worst = max(r.Worst, int((recent[k]-recent[k-1])/10_000))
	}
	slices.Sort(gaps)
	n := max(1, len(gaps)/100)
	sum := int64(0)
	for _, g := range gaps[len(gaps)-n:] {
		sum += g
	}
	if sum > 0 {
		r.Low = min(int(int64(n)*second/sum), max(r.FPS, 1))
	}
	return r
}
