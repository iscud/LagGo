package app

import (
	"context"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"laggo/internal/frames"
	"laggo/internal/judge"
	"laggo/internal/probe"
)

var anchors = [2]netip.Addr{netip.AddrFrom4([4]byte{1, 1, 1, 1}), netip.AddrFrom4([4]byte{8, 8, 8, 8})}

const wait = 900

type target struct {
	name string
	addr netip.Addr
	ttl  uint8
	via  string
	at   time.Time
}

type network struct {
	ctx    context.Context
	cancel context.CancelFunc
	pings  [5]*probe.Pinger
	cpu    probe.CPU
	stall  probe.Stall
	roblox probe.Roblox
	games  probe.Finder
	icons  map[string]string
	jobs   sync.WaitGroup

	link     probe.Link
	counted  uint32
	in, out  uint64
	at       time.Time
	finder   chan struct{}
	searched time.Time
	world    string
	left     time.Time
	joined   netip.Addr
	pid      uint32
	began    time.Time
	counter  *frames.Counter
	refused  string
	retry    time.Time
	gpu      *frames.GPU

	flow      *frames.Flow
	again     time.Time
	peer      netip.Addr
	guess     netip.Addr
	guessed   time.Time
	tracer    chan struct{}
	settled   bool
	calm      int
	down      int64
	lastAt    netip.Addr
	missing   int
	direct    netip.Addr
	pauses    []int
	usage     probe.Usage
	spentAt   time.Time
	users     []NetUser
	faces     map[string]Title
	seesUsers bool
	heat      frames.Heat
	heatAt    time.Time
	packets   int

	mu       sync.Mutex
	provider netip.Addr
	game     target
	moved    []string
	titles   map[string]Title
	asked    map[string]time.Time
}

func newNetwork() (*network, error) {
	n := &network{finder: make(chan struct{}, 1), tracer: make(chan struct{}, 1), icons: map[string]string{}, faces: map[string]Title{}, users: []NetUser{}, titles: map[string]Title{}, asked: map[string]time.Time{}}
	n.ctx, n.cancel = context.WithCancel(context.Background())
	for i := range n.pings {
		p, err := probe.NewPinger()
		if err != nil {
			n.Close()
			return nil, err
		}
		n.pings[i] = p
	}
	if base, err := os.UserCacheDir(); err == nil {
		n.roblox.Dir = filepath.Join(base, "Roblox", "logs")
	}
	n.cpu.Load()
	n.cpu.Busiest()
	n.jobs.Go(func() { n.stall.Run(n.ctx.Done()) })
	return n, nil
}

func (n *network) Close() {
	n.cancel()
	n.jobs.Wait()
	n.games.Close()
	if n.counter != nil {
		n.counter.Close()
	}
	if n.flow != nil {
		n.flow.Close()
	}
	if n.gpu != nil {
		n.gpu.Close()
	}
	for _, p := range n.pings {
		if p != nil {
			p.Close()
		}
	}
}

func (n *network) search(run func(*probe.Pinger)) bool {
	select {
	case n.finder <- struct{}{}:
	default:
		return false
	}
	n.jobs.Go(func() {
		defer func() { <-n.finder }()
		p, err := probe.NewPinger()
		if err != nil {
			return
		}
		defer p.Close()
		run(p)
	})
	return true
}

func (n *network) findProvider(link probe.Link) {
	now := time.Now()
	n.mu.Lock()
	known := n.provider.IsValid()
	n.mu.Unlock()
	pause := 20 * time.Second
	if known {
		pause = 15 * time.Minute
	}
	if now.Sub(n.searched) < pause {
		return
	}
	if n.search(func(p *probe.Pinger) {
		hop := probe.Provider(p.Hops(n.ctx, anchors[0], 8), link.Gateway)
		if !hop.IsValid() {
			return
		}
		n.mu.Lock()
		defer n.mu.Unlock()
		if hop != n.provider {
			n.provider = hop
			n.moved = append(n.moved, "isp")
		}
	}) {
		n.searched = now
	}
}

func (n *network) findGame(name string, addr netip.Addr) {
	n.mu.Lock()
	g := n.game
	n.mu.Unlock()
	if name == "" {
		if g.name != "" {
			n.setGame(target{})
		}
		return
	}
	same, age := g.name == name && (!addr.IsValid() || g.addr == addr), time.Since(g.at)
	if same && (g.via == "finding" && age < 45*time.Second || g.via == "missing" && age < time.Minute || g.via != "finding" && g.via != "missing" && age < 15*time.Minute) {
		return
	}
	select {
	case n.tracer <- struct{}{}:
	default:
		if !same {
			n.setGame(target{name: name, addr: addr, via: "finding"})
		}
		return
	}
	if !same {
		g = target{name: name, addr: addr, via: "finding", at: time.Now()}
		n.setGame(g)
	}
	n.jobs.Go(func() {
		defer func() { <-n.tracer }()
		t := n.locate(name, addr)
		n.mu.Lock()
		still := n.game.name == g.name && n.game.addr == g.addr
		n.mu.Unlock()
		if still {
			n.setGame(t)
		}
	})
}

func (n *network) locate(name string, addr netip.Addr) target {
	t := target{name: name, addr: addr, at: time.Now(), via: "missing"}
	p, err := probe.NewPinger()
	if err != nil {
		return t
	}
	defer p.Close()
	if !t.addr.IsValid() {
		ctx, cancel := context.WithTimeout(n.ctx, 5*time.Second)
		defer cancel()
		list, err := net.DefaultResolver.LookupNetIP(ctx, "ip4", name)
		if err != nil || len(list) == 0 {
			return t
		}
		t.addr = list[0].Unmap()
	}
	for range 3 {
		if _, ok := p.Ping(t.addr, 1000); ok {
			t.via = "server"
			return t
		}
	}
	t.via = "silent"
	last := netip.Addr{}
	for i, h := range p.Hops(n.ctx, t.addr, 20) {
		if h.IsValid() {
			t.ttl, last = uint8(i+1), h
		}
	}
	if last.IsValid() && probe.Public(last) {
		t.via = "route"
	}
	return t
}

func (n *network) setGame(t target) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if t.addr != n.game.addr || t.ttl != n.game.ttl {
		n.moved = append(n.moved, "game")
	}
	n.game = t
}

func (n *network) hear(p *Playing, pid uint32, want netip.Addr) (frames.Talk, bool) {
	if p == nil {
		if n.flow != nil {
			n.flow.Close()
			n.flow = nil
		}
		return frames.Talk{}, false
	}
	if n.flow == nil {
		if time.Now().Before(n.again) {
			return frames.Talk{}, false
		}
		f, err := frames.Listen()
		if err != nil {
			n.again = time.Now().Add(time.Minute)
			return frames.Talk{}, false
		}
		n.flow = f
	}
	return n.flow.Talk(pid, want)
}

func (n *network) server(p *Playing, pid uint32, roblox netip.Addr) (netip.Addr, frames.Talk, bool) {
	want, now := roblox, time.Now()
	if pid != n.pid {
		n.peer = netip.Addr{}
	}
	if !want.IsValid() {
		want = n.peer
	}
	talk, heard := n.hear(p, pid, want)
	if roblox.IsValid() || p == nil {
		n.peer = netip.Addr{}
		return roblox, talk, heard
	}
	if n.peer.IsValid() {
		if heard && talk.Quiet < 8000 {
			return n.peer, talk, true
		}
		n.peer = netip.Addr{}
		return n.peer, frames.Talk{}, false
	}
	if heard && talk.Steady && probe.Public(talk.Server) {
		n.peer = talk.Server
		return n.peer, talk, true
	}
	if p.Exe == robloxExe {
		return netip.Addr{}, frames.Talk{}, false
	}
	a := probe.ServerOf(pid)
	if a != n.guess {
		n.guess, n.guessed = a, now
	}
	if a.IsValid() && now.Sub(n.guessed) >= 5*time.Second {
		return a, frames.Talk{}, false
	}
	return netip.Addr{}, frames.Talk{}, false
}

func (n *network) settle(p *Playing, inside, heard bool, talk frames.Talk) {
	age := time.Since(n.began)
	if !n.settled {
		if heard && talk.Steady && n.down < 400_000 {
			n.calm++
		} else {
			n.calm = 0
		}
		roblox := p.Exe == robloxExe
		switch {
		case age >= 6*time.Second && n.calm >= 4, age >= 45*time.Second, roblox && !inside && age >= 15*time.Second:
			n.settled = true
		}
	}
	p.Loading = !n.settled
	switch {
	case heard && talk.Quiet < 2500, inside && n.flow == nil, inside && p.Exe != robloxExe && !heard:
		p.Reach = "linked"
	case inside && p.Loading:
		p.Reach = "joining"
	case inside:
		p.Reach = "quiet"
	case p.Exe == robloxExe:
		p.Reach = "menu"
	}
}

func (n *network) pulse(p *Playing, heard bool, talk frames.Talk) {
	if p == nil || p.Loading || !heard || !talk.Steady {
		n.pauses, n.packets = nil, 0
		return
	}
	n.pauses = append(n.pauses, max(talk.Gap, talk.Quiet-2500))
	if len(n.pauses) > 10 {
		n.pauses = n.pauses[len(n.pauses)-10:]
	}
	if talk.Quiet < 1500 || talk.Quiet >= 2800 {
		n.packets = talk.In
	}
	p.Packets, p.Pause = n.packets, slices.Max(n.pauses)
}

func (n *network) own(at, chosen netip.Addr, t *judge.Tick, extra *Extra) {
	if n.flow == nil || !at.IsValid() || at != chosen || at != n.guess || n.peer.IsValid() || extra.Via == "server" {
		n.direct = netip.Addr{}
		return
	}
	ms, ok := n.flow.Trip(at)
	if ok && n.direct != at {
		n.direct = at
		extra.Moved = append(extra.Moved, "game")
	}
	if n.direct != at {
		return
	}
	extra.Via, t.Game = "own", judge.Reading{State: judge.Off}
	if ok {
		t.Game = judge.Reading{State: judge.OK, MS: ms}
	}
}

const robloxExe = "robloxplayerbeta.exe"

func (n *network) playing(set Settings, now time.Time) (*Playing, uint32) {
	g := n.games.Find(now, set.Added, set.Ignored)
	if g == nil {
		return nil, 0
	}
	icon, ok := n.icons[g.Path]
	if !ok {
		icon = probe.Icon(g.Path)
		n.icons[g.Path] = icon
	}
	exe := strings.ToLower(g.Exe)
	p := &Playing{ID: strings.TrimSuffix(exe, ".exe"), Exe: exe, Name: g.Name, Icon: icon, Since: g.Since.UnixMilli(), Front: g.Front, Window: uint64(g.Window), Image: probe.SteamImage(g.Path)}
	if exe != robloxExe {
		return p, g.PID
	}
	p.Name, p.Bar = "Roblox", 52
	if n.roblox.Universe != "" {
		n.world, n.left = n.roblox.Universe, now
	} else if now.Sub(n.left) > 45*time.Second || g.PID != n.pid {
		n.world = ""
	}
	id := n.world
	if !set.Names || id == "" {
		return p, g.PID
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if t, ok := n.titles[id]; ok {
		p.ID, p.Name, p.Place, p.Image = "roblox:"+id, t.Name, t.Name, t.image
		if t.Icon != "" {
			p.Icon = t.Icon
		}
	} else if now.Sub(n.asked[id]) > time.Minute {
		n.asked[id] = now
		n.jobs.Go(func() {
			t, err := experience(n.ctx, id)
			if err != nil {
				return
			}
			n.mu.Lock()
			n.titles[id] = t
			n.mu.Unlock()
		})
	}
	return p, g.PID
}

func (n *network) Take(set Settings) (judge.Tick, Extra) {
	t := judge.Tick{}
	link, err := probe.Route(anchors[0])
	if err == nil {
		n.missing = 0
	} else if n.missing++; n.missing < 2 && n.link.Index != 0 {
		link, err = n.link, nil
	}
	t.Connected, t.Link = err == nil, link.Kind
	if err == nil && (link.Index != n.link.Index || link.Gateway != n.link.Gateway) {
		n.mu.Lock()
		n.provider = netip.Addr{}
		n.moved = append(n.moved, "router", "isp", "net", "game")
		n.mu.Unlock()
		n.link, n.searched = link, time.Time{}
	}
	if err == nil {
		n.findProvider(link)
	}
	name, addr := set.Server, netip.Addr{}
	var robloxAddr netip.Addr
	if n.cpu.Roblox {
		robloxAddr = n.roblox.Server(time.Now())
	}
	playing, pid := n.playing(set, time.Now())
	at, talk, heard := n.server(playing, pid, robloxAddr)
	if playing != nil {
		if pid != n.pid || robloxAddr.IsValid() && robloxAddr != n.joined {
			n.began, n.settled, n.calm = time.Now(), false, 0
			if pid != n.pid && robloxAddr == n.joined && time.Since(time.UnixMilli(playing.Since)) > 2*time.Minute {
				n.settled = true
			}
		}
		if robloxAddr.IsValid() {
			n.joined = robloxAddr
		}
		n.settle(playing, at.IsValid(), heard, talk)
	} else {
		n.joined = netip.Addr{}
	}
	n.pid = pid
	left := n.lastAt.IsValid() && at != n.lastAt
	n.lastAt = at
	if robloxAddr.IsValid() {
		name, addr = "Roblox", robloxAddr
	} else if name == "" && at.IsValid() {
		name, addr = playing.Name, at
	}
	n.findGame(name, addr)
	n.pulse(playing, heard, talk)

	n.mu.Lock()
	provider, game := n.provider, n.game
	extra := Extra{Server: game.name, Via: game.via, Slow: err == nil && link.Kind == "cable" && link.Speed > 0 && link.Speed <= 10_000_000, Moved: n.moved, Playing: playing, Left: left, Link: link.Kind, Speed: int(link.Speed / 1_000_000)}
	if robloxAddr.IsValid() {
		extra.Job, extra.Place, extra.Address = n.roblox.Job, n.roblox.Place, robloxAddr.String()
	}
	n.moved = nil
	n.mu.Unlock()

	var jobs sync.WaitGroup
	ask := func(i int, to netip.Addr, ttl uint8, sure bool, into *judge.Reading) {
		into.State = judge.Off
		if err != nil || !to.IsValid() {
			return
		}
		jobs.Go(func() {
			ms, ok := 0, false
			if sure {
				ms, ok = n.pings[i].Confirm(to, wait)
			} else if ttl > 0 {
				ms, ok = n.pings[i].Reach(to, ttl, wait)
			} else {
				ms, ok = n.pings[i].Ping(to, wait)
			}
			if ok {
				*into = judge.Reading{State: judge.OK, MS: ms}
			} else if ttl == 0 {
				into.State = judge.Lost
			}
		})
	}
	ask(0, link.Gateway, 0, false, &t.Router)
	ask(1, provider, 0, false, &t.ISP)
	ask(2, anchors[0], 0, true, &t.NetA)
	ask(3, anchors[1], 0, true, &t.NetB)
	if game.via == "server" || game.via == "route" {
		ask(4, game.addr, game.ttl, false, &t.Game)
	} else {
		t.Game.State = judge.Off
	}
	jobs.Wait()
	n.own(at, addr, &t, &extra)

	receiving := heard && talk.In >= 5
	if receiving {
		t.Connected = true
	}
	if playing != nil && !playing.Loading && heard && talk.Steady && (talk.Gap >= 1000 || talk.Quiet >= 2800) {
		t.Frozen, receiving = true, false
	}

	n.watchFrames(set, playing, pid, &t, &extra)
	t.CPU, t.Memory, t.App, t.Stall = n.cpu.Load(), probe.Memory(), n.cpu.Busiest(), n.stall.Take()
	now := time.Now()
	if in, out, e := probe.Traffic(link.Index); err == nil && e == nil {
		if n.counted == link.Index && in >= n.in && out >= n.out {
			if s := now.Sub(n.at).Seconds(); s > .2 {
				t.Down, t.Up = int64(float64(in-n.in)/s), int64(float64(out-n.out)/s)
			}
		}
		n.counted, n.in, n.out, n.at = link.Index, in, out, now
		n.spend(in, out)
		t.DownBy, t.UpBy = eaters(n.users)
	}
	n.down = t.Down
	extra.Users, extra.SeesUsers = n.users, n.seesUsers
	n.warm(playing, &t)
	if receiving || !t.Frozen && t.Down >= 60_000 {
		for _, r := range []*judge.Reading{&t.Router, &t.ISP, &t.NetA, &t.NetB, &t.Game} {
			if r.State == judge.Lost {
				r.State = judge.Off
			}
		}
	}
	return t, extra
}

func (n *network) warm(p *Playing, t *judge.Tick) {
	if p == nil {
		n.heat = frames.Heat{}
		return
	}
	if now := time.Now(); now.Sub(n.heatAt) >= 2*time.Second {
		n.heatAt = now
		n.heat, _ = frames.ReadHeat()
	}
	t.Heat, t.Hot = n.heat.Now, n.heat.Hot()
}

func (n *network) watchFrames(set Settings, p *Playing, pid uint32, t *judge.Tick, extra *Extra) {
	extra.GPU = -1
	if p == nil || !set.FPS {
		if n.counter != nil {
			n.counter.Close()
			n.counter = nil
		}
	} else {
		if n.counter == nil && time.Now().After(n.retry) {
			c, err := frames.Start()
			n.refused = ""
			if err != nil {
				n.refused, n.retry = "failed", time.Now().Add(time.Minute)
				if err == frames.ErrDenied {
					n.refused = "denied"
				}
			} else {
				n.counter = c
			}
		}
		if n.counter != nil {
			if r, ok := n.counter.Rate(pid); ok {
				t.FPS, t.Away, extra.Low = r.FPS, !p.Front, r.Low
			}
		}
		extra.Frames = n.refused
	}
	if p == nil || !set.GPU {
		if n.gpu != nil {
			n.gpu.Close()
			n.gpu = nil
		}
		return
	}
	if n.gpu == nil {
		n.gpu, _ = frames.OpenGPU()
		return
	}
	if load, ok := n.gpu.Load(); ok {
		extra.GPU = load
	}
}
