package app

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"laggo/internal/probe"
)

type Check struct {
	ID       string          `json:"id"`
	State    string          `json:"state"`
	Value    int             `json:"value"`
	Programs []probe.Program `json:"programs,omitempty"`
	Fix      string          `json:"fix"`
}

type Region struct {
	ID string `json:"id"`
	MS int    `json:"ms"`
}

type Load struct {
	Stage string `json:"stage"`
	Idle  int    `json:"idle"`
	Down  int    `json:"down"`
	Up    int    `json:"up"`
	DownK int    `json:"downK"`
	UpK   int    `json:"upK"`
	Grade string `json:"grade"`
}

var regions = map[string]string{
	"frankfurt": "eu-central-1", "london": "eu-west-2", "paris": "eu-west-3", "stockholm": "eu-north-1", "milan": "eu-south-1",
	"bahrain": "me-south-1", "uae": "me-central-1", "mumbai": "ap-south-1", "singapore": "ap-southeast-1", "tokyo": "ap-northeast-1",
	"virginia": "us-east-1", "oregon": "us-west-2",
}

var fixes = []string{"ms-settings:network-wifi", "ms-settings:network-ethernet", "ms-settings:network-vpn", "ms-settings:powersleep", "ms-settings:storagesense", "ms-settings:gaming-gamemode", "ms-settings:startupapps", "ms-settings:windowsupdate"}

func grade(bad, warn bool) string {
	if bad {
		return "bad"
	}
	if warn {
		return "warn"
	}
	return "good"
}

func (a *App) Checkup() ([]Check, error) {
	if !a.busy.CompareAndSwap(false, true) {
		return nil, errors.New("busy")
	}
	defer a.busy.Store(false)
	a.mu.Lock()
	live, game := a.live, ""
	if live.Playing != nil {
		game = live.Playing.Exe
	}
	down := int64(0)
	if n := min(len(a.recent), 10); n > 0 {
		for _, t := range a.recent[len(a.recent)-n:] {
			down += t.Down / int64(n)
		}
	}
	a.mu.Unlock()
	out := []Check{}
	link, err := probe.Route(anchors[0])
	if err != nil {
		out = append(out, Check{ID: "offline", State: "bad", Fix: "ms-settings:network-ethernet"})
	} else {
		switch link.Kind {
		case "cable":
			mbps := int(link.Speed / 1_000_000)
			out = append(out, Check{ID: "cable", State: grade(mbps <= 10, mbps < 100), Value: mbps, Fix: "ms-settings:network-ethernet"})
		case "wifi":
			if s, ok := probe.WiFiSignal(); ok {
				out = append(out, Check{ID: "wifi", State: grade(s < 45, s < 70), Value: s, Fix: "ms-settings:network-wifi"})
			}
		default:
			out = append(out, Check{ID: "vpn", State: "warn", Fix: "ms-settings:network-vpn"})
		}
		if c, ok := routerCheck(link.Gateway); ok {
			out = append(out, c)
		}
	}
	out = append(out, Check{ID: "traffic", State: grade(down > 3_000_000, down > 300_000), Value: int(down / 1000), Fix: "ms-settings:windowsupdate"})
	heavy := probe.Heavy(1500*time.Millisecond, runtime.NumCPU(), game)
	busy := slices.ContainsFunc(heavy, func(p probe.Program) bool { return p.CPU >= 25 })
	out = append(out, Check{ID: "programs", State: grade(busy, len(heavy) > 0), Value: len(heavy), Programs: heavy, Fix: "ms-settings:startupapps"})
	memory := probe.Memory()
	out = append(out, Check{ID: "memory", State: grade(memory >= 90, memory >= 78), Value: memory})
	if gb, ok := probe.SystemDiskFree(); ok {
		out = append(out, Check{ID: "disk", State: grade(gb < 3, gb < 10), Value: gb, Fix: "ms-settings:storagesense"})
	}
	mode, saving, days := probe.GameMode(), probe.PowerSaving(), int(probe.Uptime().Hours()/24)
	out = append(out, Check{ID: "mode", State: grade(false, !mode), Fix: "ms-settings:gaming-gamemode"},
		Check{ID: "power", State: grade(saving, false), Fix: "ms-settings:powersleep"},
		Check{ID: "uptime", State: grade(false, days >= 7), Value: days})
	return out, nil
}

func routerCheck(gateway netip.Addr) (Check, bool) {
	p, err := probe.NewPinger()
	if err != nil {
		return Check{}, false
	}
	defer p.Close()
	worst, lost := 0, 0
	const tries = 20
	for range tries {
		if ms, ok := p.Ping(gateway, 400); ok {
			worst = max(worst, ms)
		} else {
			lost++
			if lost == 5 && worst == 0 {
				return Check{}, false
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	return Check{ID: "router", State: grade(lost > 1 || worst > 60, lost > 0 || worst > 20), Value: worst}, true
}

func (a *App) Regions() ([]Region, error) {
	if !a.busy.CompareAndSwap(false, true) {
		return nil, errors.New("busy")
	}
	defer a.busy.Store(false)
	var mu sync.Mutex
	var jobs sync.WaitGroup
	out := []Region{}
	for id, code := range regions {
		jobs.Go(func() {
			ctx, cancel := context.WithTimeout(a.ctx, 9*time.Second)
			defer cancel()
			best := -1
			list, err := net.DefaultResolver.LookupNetIP(ctx, "ip4", "dynamodb."+code+".amazonaws.com")
			if err == nil && len(list) > 0 {
				d := net.Dialer{Timeout: 1500 * time.Millisecond}
				for range 4 {
					start := time.Now()
					c, err := d.DialContext(ctx, "tcp4", netip.AddrPortFrom(list[0].Unmap(), 443).String())
					if err != nil {
						continue
					}
					ms := int(time.Since(start).Milliseconds())
					c.Close()
					if best < 0 || ms < best {
						best = ms
					}
				}
			}
			mu.Lock()
			out = append(out, Region{id, best})
			mu.Unlock()
		})
	}
	jobs.Wait()
	slices.SortFunc(out, func(x, y Region) int {
		if (x.MS < 0) != (y.MS < 0) {
			return y.MS - x.MS
		}
		return x.MS - y.MS
	})
	if out[0].MS < 0 {
		return nil, errors.New("offline")
	}
	return out, nil
}

const mostData = 120 << 20

func median(list []int) int {
	if len(list) == 0 {
		return 0
	}
	slices.Sort(list)
	return list[len(list)/2]
}

func (a *App) LoadTest() (Load, error) {
	r := Load{}
	if !a.busy.CompareAndSwap(false, true) {
		return r, errors.New("busy")
	}
	defer a.busy.Store(false)
	a.testing.Store(true)
	defer func() {
		a.rest.Store(a.now().Add(4 * time.Second).UnixMilli())
		a.testing.Store(false)
	}()
	p, err := probe.NewPinger()
	if err != nil {
		return r, errors.New("failed")
	}
	defer p.Close()
	step := func(stage string) { r.Stage = stage; a.host.Emit("load", r) }
	watch := func(d time.Duration, skip int) (int, bool) {
		end, list, heard := time.Now().Add(d), []int{}, false
		for i := 0; time.Now().Before(end) && a.ctx.Err() == nil; i++ {
			ms, ok := p.Ping(anchors[1], 1000)
			if !ok {
				ms = 1000
			}
			heard = heard || ok
			if i >= skip {
				list = append(list, ms)
			}
			time.Sleep(120 * time.Millisecond)
		}
		return median(list), heard
	}
	step("idle")
	idle, ok := watch(3*time.Second, 0)
	if !ok {
		return r, errors.New("offline")
	}
	r.Idle = idle
	var used atomic.Int64
	push := func(work func(context.Context, *http.Client, *atomic.Int64) error) (int, int, error) {
		ctx, cancel := context.WithCancel(a.ctx)
		client := &http.Client{Transport: &http.Transport{DisableKeepAlives: false, MaxIdleConnsPerHost: 6}}
		defer client.CloseIdleConnections()
		var moved atomic.Int64
		var jobs sync.WaitGroup
		for range 5 {
			jobs.Go(func() {
				for ctx.Err() == nil && used.Load() < mostData {
					if work(ctx, client, &moved) != nil {
						select {
						case <-ctx.Done():
						case <-time.After(300 * time.Millisecond):
						}
					}
				}
			})
		}
		start := time.Now()
		ms, _ := watch(7*time.Second, 5)
		took := time.Since(start).Seconds()
		cancel()
		jobs.Wait()
		if moved.Load() < 50_000 {
			return 0, 0, errors.New("no_test")
		}
		return ms, int(float64(moved.Load()) * 8 / 1000 / took), nil
	}
	step("down")
	r.Down, r.DownK, err = push(func(ctx context.Context, c *http.Client, moved *atomic.Int64) error {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://speed.cloudflare.com/__down?bytes="+strconv.Itoa(10_000_000), nil)
		res, err := c.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return errors.New(res.Status)
		}
		buf := make([]byte, 64<<10)
		for used.Load() < mostData {
			n, err := res.Body.Read(buf)
			moved.Add(int64(n))
			used.Add(int64(n))
			if err == io.EOF {
				return nil
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return r, err
	}
	used.Store(0)
	step("up")
	r.Up, r.UpK, err = push(func(ctx context.Context, c *http.Client, moved *atomic.Int64) error {
		body := &zeros{left: 4_000_000, moved: moved, used: &used}
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://speed.cloudflare.com/__up", body)
		req.ContentLength = 4_000_000
		res, err := c.Do(req)
		if err != nil {
			return err
		}
		res.Body.Close()
		return nil
	})
	if err != nil {
		return r, err
	}
	switch extra := max(r.Down, r.Up) - r.Idle; {
	case extra < 30:
		r.Grade = "A"
	case extra < 70:
		r.Grade = "B"
	case extra < 200:
		r.Grade = "C"
	default:
		r.Grade = "D"
	}
	step("done")
	return r, nil
}

type zeros struct {
	left        int
	moved, used *atomic.Int64
}

func (z *zeros) Read(b []byte) (int, error) {
	if z.left == 0 {
		return 0, io.EOF
	}
	n := min(len(b), z.left)
	clear(b[:n])
	z.left -= n
	z.moved.Add(int64(n))
	z.used.Add(int64(n))
	return n, nil
}

func (a *App) OpenFix(id string) error {
	if !slices.Contains(fixes, id) {
		return errors.New("failed")
	}
	return a.host.Open(id)
}

type Open struct {
	Exe  string `json:"exe"`
	Name string `json:"name"`
	Icon string `json:"icon"`
}
