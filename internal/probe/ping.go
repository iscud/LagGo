package probe

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	iphlpapi         = windows.NewLazySystemDLL("iphlpapi.dll")
	icmpCreateFile   = iphlpapi.NewProc("IcmpCreateFile")
	icmpCloseHandle  = iphlpapi.NewProc("IcmpCloseHandle")
	icmpSendEcho     = iphlpapi.NewProc("IcmpSendEcho")
	getBestInterface = iphlpapi.NewProc("GetBestInterface")
)

const (
	echoOK      = 0
	echoExpired = 11013
)

type echoOptions struct {
	ttl, tos, flags, size uint8
	data                  uintptr
}

type echoReply struct {
	address uint32
	status  uint32
	rtt     uint32
	size    uint16
	_       uint16
	data    uintptr
	options echoOptions
}

type Pinger struct {
	mu     sync.Mutex
	h      uintptr
	missed int
}

func NewPinger() (*Pinger, error) {
	h, _, err := icmpCreateFile.Call()
	if windows.Handle(h) == windows.InvalidHandle {
		return nil, err
	}
	return &Pinger{h: h}, nil
}

func (p *Pinger) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.h != 0 {
		icmpCloseHandle.Call(p.h)
		p.h = 0
	}
}

func raw(a netip.Addr) uint32 {
	b := a.As4()
	return binary.LittleEndian.Uint32(b[:])
}

func (p *Pinger) echo(to netip.Addr, ttl uint8, timeout uint32) (from netip.Addr, ms int, status uint32, ok bool) {
	if !to.Is4() {
		return from, 0, 0, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.h == 0 {
		return from, 0, 0, false
	}
	payload := [32]byte{'L', 'a', 'g', 'G', 'o'}
	options := echoOptions{ttl: ttl}
	reply := make([]uint64, 32)
	n, _, _ := icmpSendEcho.Call(p.h, uintptr(raw(to)), uintptr(unsafe.Pointer(&payload[0])), uintptr(len(payload)),
		uintptr(unsafe.Pointer(&options)), uintptr(unsafe.Pointer(&reply[0])), uintptr(len(reply)*8), uintptr(timeout))
	if n == 0 {
		return from, 0, 0, false
	}
	r := (*echoReply)(unsafe.Pointer(&reply[0]))
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], r.address)
	return netip.AddrFrom4(b), int(r.rtt), r.status, true
}

func (p *Pinger) renew() {
	p.mu.Lock()
	defer p.mu.Unlock()
	h, _, _ := icmpCreateFile.Call()
	if p.h == 0 || windows.Handle(h) == windows.InvalidHandle {
		return
	}
	icmpCloseHandle.Call(p.h)
	p.h = h
}

func (p *Pinger) Confirm(to netip.Addr, timeout uint32) (int, bool) {
	ms, ok := p.Ping(to, timeout)
	if ok {
		p.missed = 0
		return ms, true
	}
	p.missed++
	if p.missed%5 == 0 {
		p.renew()
	}
	return Knock(to, time.Duration(timeout)*time.Millisecond)
}

func Knock(to netip.Addr, timeout time.Duration) (int, bool) {
	start := time.Now()
	c, err := net.DialTimeout("tcp4", netip.AddrPortFrom(to, 443).String(), timeout)
	if err != nil {
		return 0, false
	}
	ms := int(time.Since(start).Milliseconds())
	c.Close()
	return ms, true
}

func (p *Pinger) Ping(to netip.Addr, timeout uint32) (int, bool) {
	_, ms, status, ok := p.echo(to, 128, timeout)
	return ms, ok && status == echoOK
}

func (p *Pinger) Reach(to netip.Addr, ttl uint8, timeout uint32) (int, bool) {
	_, ms, status, ok := p.echo(to, ttl, timeout)
	return ms, ok && (status == echoOK || status == echoExpired)
}

func (p *Pinger) Hops(ctx context.Context, to netip.Addr, limit int) []netip.Addr {
	var hops []netip.Addr
	for ttl := 1; ttl <= limit && ctx.Err() == nil; ttl++ {
		var hop netip.Addr
		reached := false
		for try := 0; try < 2 && !hop.IsValid(); try++ {
			from, _, status, ok := p.echo(to, uint8(ttl), 700)
			if ok && (status == echoOK || status == echoExpired) {
				hop, reached = from, status == echoOK
			}
		}
		hops = append(hops, hop)
		if reached {
			break
		}
	}
	return hops
}

type Link struct {
	Index   uint32
	Kind    string
	Gateway netip.Addr
	Speed   uint64
}

var ErrOffline = errors.New("offline")

func Route(to netip.Addr) (Link, error) {
	var index uint32
	if r, _, _ := getBestInterface.Call(uintptr(raw(to)), uintptr(unsafe.Pointer(&index))); r != 0 {
		return Link{}, ErrOffline
	}
	size := uint32(16 << 10)
	for range 4 {
		buf := make([]uint64, size/8+1)
		first := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		err := windows.GetAdaptersAddresses(windows.AF_INET, windows.GAA_FLAG_INCLUDE_GATEWAYS|windows.GAA_FLAG_SKIP_ANYCAST|windows.GAA_FLAG_SKIP_MULTICAST|windows.GAA_FLAG_SKIP_DNS_SERVER, 0, first, &size)
		if errors.Is(err, windows.ERROR_BUFFER_OVERFLOW) {
			continue
		}
		if err != nil {
			return Link{}, err
		}
		for a := first; a != nil; a = a.Next {
			if a.IfIndex != index {
				continue
			}
			if a.OperStatus != windows.IfOperStatusUp {
				return Link{}, ErrOffline
			}
			l := Link{Index: index, Kind: kind(a.IfType), Speed: a.TransmitLinkSpeed}
			for g := a.FirstGatewayAddress; g != nil; g = g.Next {
				if ip, ok := address(g.Address); ok {
					l.Gateway = ip
					break
				}
			}
			return l, nil
		}
		return Link{}, ErrOffline
	}
	return Link{}, windows.ERROR_BUFFER_OVERFLOW
}

func kind(t uint32) string {
	switch t {
	case windows.IF_TYPE_IEEE80211:
		return "wifi"
	case windows.IF_TYPE_ETHERNET_CSMACD:
		return "cable"
	}
	return "other"
}

func address(s windows.SocketAddress) (netip.Addr, bool) {
	sa, err := s.Sockaddr.Sockaddr()
	if err != nil {
		return netip.Addr{}, false
	}
	if v, ok := sa.(*syscall.SockaddrInet4); ok && v.Addr != [4]byte{} {
		return netip.AddrFrom4(v.Addr), true
	}
	return netip.Addr{}, false
}

func Traffic(index uint32) (in, out uint64, err error) {
	row := windows.MibIfRow2{InterfaceIndex: index}
	if err := windows.GetIfEntry2Ex(windows.MibIfEntryNormal, &row); err != nil {
		return 0, 0, err
	}
	return row.InOctets, row.OutOctets, nil
}
