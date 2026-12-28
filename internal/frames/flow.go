package frames

import (
	"encoding/binary"
	"net/netip"
	"slices"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	sent     = 1169
	received = 1170
	segment  = 1332
	fresh    = 6 * second
	recent   = 12
	delay    = second * 3 / 2
)

var quiet = []int{53, 80, 123, 443, 1900, 5353}

var packets = []source{{windows.GUID{Data1: 0x2F07E2EE, Data2: 0x15DB, Data3: 0x40F1, Data4: [8]byte{0x90, 0xEF, 0x9D, 0x7B, 0xA2, 0x82, 0x18, 0x8A}}, sent, 0x300000000, received, segment}}

type stream struct {
	in, out []arrival
	first   int64
}

type arrival struct {
	at    int64
	count int
}

type Flow struct {
	mu    sync.Mutex
	run   *session
	pid   uint32
	peers map[netip.Addr]*stream
	near  netip.Addr
	trip  int
	known int64
}

type Talk struct {
	Server netip.Addr
	In     int
	Out    int
	Gap    int
	Quiet  int
	Steady bool
}

var (
	flowing   *Flow
	flowingMu sync.Mutex
	arrive    = windows.NewCallback(func(r *record) uintptr {
		flowingMu.Lock()
		f := flowing
		flowingMu.Unlock()
		if f != nil && r.data != nil && r.event == segment {
			if r.version >= 5 {
				if peer, trip, ok := timed(unsafe.Slice((*byte)(r.data), int(r.length))); ok {
					f.time(peer, trip, r.stamp)
				}
			}
			return 0
		}
		if f != nil && r.data != nil && r.length >= 24 {
			if pid, peer, n, ok := parse(unsafe.Slice((*byte)(r.data), int(r.length))); ok {
				f.take(pid, peer, r.event == received, n, r.stamp)
			}
		}
		return 0
	})
)

func Listen() (*Flow, error) {
	f := &Flow{peers: map[netip.Addr]*stream{}}
	flowingMu.Lock()
	flowing = f
	flowingMu.Unlock()
	run, err := listen("LagGoFlow", packets, arrive, 200)
	if err != nil {
		f.forget()
		return nil, err
	}
	f.run = run
	return f, nil
}

func (f *Flow) Close() {
	f.run.close()
	f.forget()
}

func (f *Flow) forget() {
	flowingMu.Lock()
	if flowing == f {
		flowing = nil
	}
	flowingMu.Unlock()
}

func parse(b []byte) (pid uint32, peer netip.Addr, count int, ok bool) {
	word := func(at int) int {
		if at < 0 || at+4 > len(b) {
			return -1
		}
		return int(uint32(b[at]) | uint32(b[at+1])<<8 | uint32(b[at+2])<<16 | uint32(b[at+3])<<24)
	}
	local := word(16)
	if local < 0 || local > 128 {
		return 0, peer, 0, false
	}
	at := 20 + local
	size := word(at)
	at += 4
	if size < 16 || size > 128 || at+size+4 > len(b) || b[at+1] != 0 {
		return 0, peer, 0, false
	}
	switch b[at] {
	case windows.AF_INET:
		peer = netip.AddrFrom4([4]byte(b[at+4 : at+8]))
	case windows.AF_INET6:
		if size < 28 {
			return 0, peer, 0, false
		}
		peer = netip.AddrFrom16([16]byte(b[at+8 : at+24])).Unmap()
	}
	if port := int(b[at+2])<<8 | int(b[at+3]); !peer.Is4() || slices.Contains(quiet, port) {
		return 0, peer, 0, false
	}
	return uint32(word(at + size)), peer, min(max(1, word(8)), 1000), true
}

func timed(b []byte) (peer netip.Addr, trip int, ok bool) {
	if len(b) < 76 {
		return peer, 0, false
	}
	at := 76 + int(binary.LittleEndian.Uint32(b[72:]))
	if at < 76 || at+4 > len(b) {
		return peer, 0, false
	}
	size := int(binary.LittleEndian.Uint32(b[at:]))
	at += 4
	if size < 16 || at+size > len(b) || b[at+1] != 0 {
		return peer, 0, false
	}
	switch b[at] {
	case windows.AF_INET:
		peer = netip.AddrFrom4([4]byte(b[at+4 : at+8]))
	case windows.AF_INET6:
		if size < 28 {
			return peer, 0, false
		}
		peer = netip.AddrFrom16([16]byte(b[at+8 : at+24])).Unmap()
	}
	trip = int(binary.LittleEndian.Uint32(b[24:]))
	return peer, trip, peer.Is4() && trip > 0
}

func (f *Flow) time(peer netip.Addr, trip int, stamp int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if peer == f.near && stamp >= f.known {
		f.trip, f.known = trip, stamp
	}
}

func (f *Flow) Trip(peer netip.Addr) (int, bool) {
	return f.tripAt(peer, clock())
}

func (f *Flow) tripAt(peer netip.Addr, now int64) (int, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if peer != f.near {
		f.near, f.trip, f.known = peer, 0, 0
	}
	return max(1, (f.trip+500)/1000), f.trip > 0 && now-f.known <= fresh
}

func (f *Flow) take(pid uint32, peer netip.Addr, in bool, count int, stamp int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if pid != f.pid || f.pid == 0 {
		return
	}
	s := f.peers[peer]
	if s == nil {
		if len(f.peers) >= 100 {
			return
		}
		s = &stream{first: stamp}
		f.peers[peer] = s
	}
	list := &s.out
	if in {
		list = &s.in
	}
	*list = append(*list, arrival{stamp, count})
	if n := len(*list); n > 256 && (*list)[n/2].at < stamp-recent*second || n > 8192 {
		*list = slices.Delete(*list, 0, n/2)
	}
}

func (f *Flow) Talk(pid uint32, want netip.Addr) (Talk, bool) {
	return f.talk(pid, want, clock())
}

func within(list []arrival, from, to int64) (n int) {
	for i := len(list) - 1; i >= 0 && list[i].at >= from-second; i-- {
		if list[i].at >= from && list[i].at < to {
			n += list[i].count
		}
	}
	return n
}

func (f *Flow) talk(pid uint32, want netip.Addr, now int64) (Talk, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if pid != f.pid {
		f.pid, f.peers = pid, map[netip.Addr]*stream{}
		return Talk{}, false
	}
	best, most := netip.Addr{}, 0
	for a, s := range f.peers {
		n := within(s.in, now-6*second, now)
		if n == 0 && within(s.out, now-20*second, now) == 0 {
			if a != want {
				delete(f.peers, a)
			}
			continue
		}
		if n > most && within(s.in, now-3*second, now-second*3/2) > 0 {
			best, most = a, n
		}
	}
	if want.IsValid() {
		best = want
	}
	s := f.peers[best]
	if s == nil || len(s.in) == 0 {
		return Talk{}, false
	}
	last := s.in[0].at
	for _, x := range s.in {
		last = max(last, x.at)
	}
	t := Talk{Server: best, In: within(s.in, now-delay-second, now-delay), Out: within(s.out, now-delay-second, now-delay), Quiet: int((now - last) / 10_000)}
	at := slices.Clone(s.in[max(0, len(s.in)-400):])
	slices.SortFunc(at, func(a, b arrival) int { return int(a.at - b.at) })
	for i := 1; i < len(at); i++ {
		if at[i].at > now-delay-second && at[i].at <= now-delay {
			t.Gap = max(t.Gap, int((at[i].at-at[i-1].at)/10_000))
		}
	}
	end, busy := last, 0
	if t.Gap >= 800 {
		end = now - delay - second - int64(t.Gap)*10_000
	}
	for i := range int64(5) {
		if within(s.in, end-(i+1)*second, end-i*second+1) >= 10 {
			busy++
		}
	}
	t.Steady = busy >= 3 && last-s.first > 5*second
	return t, true
}

func clock() int64 {
	now := windows.Filetime{}
	windows.GetSystemTimeAsFileTime(&now)
	return int64(now.HighDateTime)<<32 | int64(now.LowDateTime)
}
