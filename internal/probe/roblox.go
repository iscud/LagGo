package probe

import (
	"bytes"
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var serverLine = regexp.MustCompile(`UDMUX Address = (\d{1,3}(?:\.\d{1,3}){3})|(Client:Disconnect)|universeid:(\d{1,18})|Joining game '([0-9a-fA-F-]{36})' place (\d{1,18})`)

type Roblox struct {
	Dir      string
	name     string
	read     int64
	tail     []byte
	addr     netip.Addr
	join     string
	Universe string
	Job      string
	Place    string
	next     [2]string
}

func (r *Roblox) Server(now time.Time) netip.Addr {
	list, err := os.ReadDir(r.Dir)
	if err != nil {
		return netip.Addr{}
	}
	var name string
	var newest time.Time
	for _, e := range list {
		n := e.Name()
		if !strings.Contains(n, "_Player_") || !strings.HasSuffix(n, "_last.log") || strings.Contains(n, "CrashHandler") {
			continue
		}
		if i, err := e.Info(); err == nil && i.Mode().IsRegular() && i.ModTime().After(newest) {
			name, newest = n, i.ModTime()
		}
	}
	if name == "" {
		return netip.Addr{}
	}
	if name != r.name {
		r.name, r.read, r.tail, r.addr, r.join, r.Universe = name, 0, nil, netip.Addr{}, "", ""
		r.Job, r.Place, r.next = "", "", [2]string{}
	}
	f, err := os.Open(filepath.Join(r.Dir, name))
	if err != nil {
		return netip.Addr{}
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return netip.Addr{}
	}
	if info.Size() < r.read {
		r.read, r.tail, r.addr = 0, nil, netip.Addr{}
	}
	if info.Size()-r.read > 32<<20 {
		r.read, r.tail = info.Size()-32<<20, nil
	}
	if info.Size() > r.read {
		if _, err := f.Seek(r.read, io.SeekStart); err != nil {
			return netip.Addr{}
		}
		data, _ := io.ReadAll(io.LimitReader(f, 32<<20))
		r.read += int64(len(data))
		data = append(r.tail, data...)
		cut := bytes.LastIndexByte(data, '\n') + 1
		for _, m := range serverLine.FindAllSubmatch(data[:cut], -1) {
			if len(m[4]) > 0 {
				r.next = [2]string{string(m[4]), string(m[5])}
				continue
			}
			if len(m[3]) > 0 {
				r.join = string(m[3])
				if r.addr.IsValid() {
					r.Universe = r.join
				}
				continue
			}
			r.addr, r.Universe, r.Job, r.Place = netip.Addr{}, "", "", ""
			if len(m[1]) > 0 {
				if a, err := netip.ParseAddr(string(m[1])); err == nil && Public(a) {
					r.addr, r.Universe, r.Job, r.Place = a, r.join, r.next[0], r.next[1]
				}
			}
		}
		r.tail = nil
		if rest := data[cut:]; len(rest) < 64<<10 {
			r.tail = bytes.Clone(rest)
		}
	}
	return r.addr
}

var shared = netip.MustParsePrefix("100.64.0.0/10")

func Public(a netip.Addr) bool {
	return a.Is4() && a.IsGlobalUnicast() && !a.IsPrivate() && !shared.Contains(a)
}

func Provider(hops []netip.Addr, gateway netip.Addr) netip.Addr {
	home := netip.MustParsePrefix("192.168.0.0/16")
	for i, h := range hops {
		if !h.IsValid() || h == gateway || home.Contains(h) || i == 0 {
			continue
		}
		return h
	}
	return netip.Addr{}
}
