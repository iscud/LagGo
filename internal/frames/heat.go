package frames

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	gdi32        = windows.NewLazySystemDLL("gdi32.dll")
	listAdapters = gdi32.NewProc("D3DKMTEnumAdapters2")
	askAdapter   = gdi32.NewProc("D3DKMTQueryAdapterInfo")
	shutAdapter  = gdi32.NewProc("D3DKMTCloseAdapter")
)

type adapter struct {
	handle  uint32
	low     uint32
	high    int32
	sources uint32
	precise int32
}

type adapters struct {
	count uint32
	list  *adapter
}

type question struct {
	handle, kind uint32
	data         unsafe.Pointer
	size         uint32
}

type state struct {
	index                                       uint32
	memory, maxMemory, maxOver, bandwidth, pcie uint64
	fan, power, heat                            uint32
	override                                    uint8
}

type limits struct {
	index                  uint32
	bandwidth, pcie        uint64
	fan, maxHeat, warnHeat uint32
}

type Heat struct {
	Now  int
	Warn int
	Max  int
}

func (h Heat) Hot() bool {
	limit := 84
	if h.Warn >= 70 && h.Warn <= 110 {
		limit = h.Warn - 2
	}
	return h.Now >= limit
}

func ReadHeat() (Heat, bool) {
	all := adapters{}
	if r, _, _ := listAdapters.Call(uintptr(unsafe.Pointer(&all))); r != 0 || all.count == 0 || all.count > 64 {
		return Heat{}, false
	}
	list := make([]adapter, all.count)
	all.list = &list[0]
	if r, _, _ := listAdapters.Call(uintptr(unsafe.Pointer(&all))); r != 0 {
		return Heat{}, false
	}
	best := Heat{}
	for i := range list[:min(int(all.count), len(list))] {
		h := list[i].handle
		s, l := state{}, limits{}
		q := question{h, 62, unsafe.Pointer(&s), uint32(unsafe.Sizeof(s))}
		if r, _, _ := askAdapter.Call(uintptr(unsafe.Pointer(&q))); r == 0 && s.heat >= 100 && s.heat <= 1300 && int(s.heat/10) > best.Now {
			best = Heat{Now: int(s.heat+5) / 10}
			q = question{h, 63, unsafe.Pointer(&l), uint32(unsafe.Sizeof(l))}
			if r, _, _ := askAdapter.Call(uintptr(unsafe.Pointer(&q))); r == 0 {
				best.Warn, best.Max = int(l.warnHeat/10), int(l.maxHeat/10)
			}
		}
		shutAdapter.Call(uintptr(unsafe.Pointer(&h)))
	}
	return best, best.Now > 0
}
