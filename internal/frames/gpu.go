package frames

import (
	"errors"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	pdh        = windows.NewLazySystemDLL("pdh.dll")
	pdhOpen    = pdh.NewProc("PdhOpenQueryW")
	pdhAdd     = pdh.NewProc("PdhAddEnglishCounterW")
	pdhCollect = pdh.NewProc("PdhCollectQueryData")
	pdhArray   = pdh.NewProc("PdhGetFormattedCounterArrayW")
	pdhClose   = pdh.NewProc("PdhCloseQuery")
)

type GPU struct{ query, counter uintptr }

type sample struct {
	name   *uint16
	status uint32
	value  float64
}

func OpenGPU() (*GPU, error) {
	g := &GPU{}
	if r, _, _ := pdhOpen.Call(0, 0, uintptr(unsafe.Pointer(&g.query))); r != 0 {
		return nil, errors.New("gpu")
	}
	path := windows.StringToUTF16Ptr(`\GPU Engine(*)\Utilization Percentage`)
	if r, _, _ := pdhAdd.Call(g.query, uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(&g.counter))); r != 0 {
		g.Close()
		return nil, errors.New("gpu")
	}
	pdhCollect.Call(g.query)
	return g, nil
}

func (g *GPU) Close() { pdhClose.Call(g.query) }

func (g *GPU) Load() (int, bool) {
	if r, _, _ := pdhCollect.Call(g.query); r != 0 {
		return 0, false
	}
	var size, count uint32
	pdhArray.Call(g.counter, 0x200, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), 0)
	if size == 0 || size > 16<<20 {
		return 0, false
	}
	buf := make([]uint64, size/8+1)
	if r, _, _ := pdhArray.Call(g.counter, 0x200, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&buf[0]))); r != 0 || count == 0 {
		return 0, false
	}
	engines := map[string]float64{}
	for _, s := range unsafe.Slice((*sample)(unsafe.Pointer(&buf[0])), count) {
		name := windows.UTF16PtrToString(s.name)
		if _, engine, ok := strings.Cut(name, "_luid_"); ok && s.status <= 1 {
			engines[engine] += s.value
		}
	}
	top := 0.0
	for _, v := range engines {
		top = max(top, v)
	}
	return min(int(top+.5), 100), true
}
