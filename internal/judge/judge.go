package judge

import "slices"

const (
	Off  = "off"
	OK   = "ok"
	Lost = "lost"
)

type Reading struct {
	State string `json:"state"`
	MS    int    `json:"ms"`
}

type Eater struct {
	Name  string
	Share int
}

type Tick struct {
	Time      int64   `json:"time"`
	Connected bool    `json:"connected"`
	Link      string  `json:"link"`
	Router    Reading `json:"router"`
	ISP       Reading `json:"isp"`
	NetA      Reading `json:"-"`
	NetB      Reading `json:"-"`
	Net       Reading `json:"net"`
	Game      Reading `json:"game"`
	CPU       int     `json:"cpu"`
	Memory    int     `json:"memory"`
	FPS       int     `json:"fps"`
	Away      bool    `json:"-"`
	App       string  `json:"-"`
	Stall     int     `json:"-"`
	Heat      int     `json:"heat"`
	Hot       bool    `json:"hot"`
	DownBy    Eater   `json:"-"`
	UpBy      Eater   `json:"-"`
	Down      int64   `json:"down"`
	Up        int64   `json:"up"`
	Lag       bool    `json:"lag"`
	Frozen    bool    `json:"frozen"`
}

type Event struct {
	Start  int64  `json:"start"`
	End    int64  `json:"end"`
	Cause  string `json:"cause"`
	Detail string `json:"detail"`
	Sure   bool   `json:"sure"`
	Lost   int    `json:"lost"`
	Worst  int    `json:"worst"`
	Normal int    `json:"normal"`
	App    string `json:"app"`
	First  string `json:"first,omitempty"`
	Since  int64  `json:"since,omitempty"`
	Trace  *Trace `json:"trace,omitempty"`
	Game   string `json:"game,omitempty"`
	Eater  string `json:"eater,omitempty"`
	Share  int    `json:"share,omitempty"`
	Heat   int    `json:"heat,omitempty"`
}

type Trace struct {
	From   int64  `json:"from"`
	Ping   []int  `json:"ping"`
	Router []int  `json:"router"`
	FPS    []int  `json:"fps"`
	CPU    []int  `json:"cpu"`
	Down   []int  `json:"down"`
	Up     []int  `json:"up"`
	Times  []int  `json:"times"`
	Frozen []bool `json:"frozen"`
}

func See(t *Tick) { t.Net = join(t.NetA, t.NetB) }

type base struct {
	values []int
	high   []int
}

func (b *base) normal() (int, bool) {
	if len(b.values) < 6 {
		return 0, false
	}
	s := slices.Clone(b.values)
	slices.Sort(s)
	return s[len(s)/2], true
}

func (b *base) bad(r Reading, slack int) bool {
	if r.State == Lost {
		return true
	}
	if r.State != OK {
		return false
	}
	n, known := b.normal()
	if known && r.MS > n+max(30, n/2)*slack/100 {
		b.high = append(b.high, r.MS)
		if len(b.high) >= 60 {
			b.values, b.high = b.high, nil
		}
		return true
	}
	b.high = nil
	b.values = append(b.values, r.MS)
	if len(b.values) > 90 {
		b.values = b.values[1:]
	}
	return false
}

type marks struct {
	tick                                            Tick
	router, isp, net, game, pc, squeeze, load, slow string
	lag                                             bool
}

type Judge struct {
	router, isp, a, b, gm base
	recent                []marks
	event                 []marks
	silent                map[string]int
	open                  bool
	calm, hot             int
	peakDown, peakUp      float64
	Slack                 int
	drawn                 []int
	few                   int
}

func New() *Judge { return &Judge{silent: map[string]int{}, Slack: 100} }

const yes = "yes"

func (j *Judge) dropped(fps int) bool {
	if fps <= 0 {
		j.few = 0
		return false
	}
	if len(j.drawn) >= 20 {
		s := slices.Clone(j.drawn)
		slices.Sort(s)
		if n := s[len(s)/2]; n >= 25 && fps*2 < n {
			if j.few++; j.few < 30 {
				return true
			}
			j.drawn = nil
		}
	}
	j.few = 0
	j.drawn = append(j.drawn, fps)
	if len(j.drawn) > 90 {
		j.drawn = j.drawn[1:]
	}
	return false
}

func flag(v bool) string {
	if v {
		return yes
	}
	return ""
}

func (j *Judge) hear(name string, r Reading) Reading {
	switch r.State {
	case OK:
		j.silent[name] = -1
	case Lost:
		if j.silent[name] >= 0 {
			j.silent[name]++
			return Reading{State: Off}
		}
	}
	return r
}

func (j *Judge) Forget(names ...string) {
	for _, n := range names {
		delete(j.silent, n)
		switch n {
		case "router":
			j.router = base{}
		case "isp":
			j.isp = base{}
		case "net":
			delete(j.silent, "a")
			delete(j.silent, "b")
			j.a, j.b = base{}, base{}
		case "game":
			j.gm = base{}
		}
	}
}

func join(a, b Reading) Reading {
	switch {
	case a.State == OK && b.State == OK:
		return Reading{OK, min(a.MS, b.MS)}
	case a.State == OK:
		return a
	case b.State == OK:
		return b
	case a.State == Lost || b.State == Lost:
		return Reading{State: Lost}
	}
	return Reading{State: Off}
}

func (j *Judge) Add(t *Tick) (closed *Event) {
	t.Router, t.ISP, t.Game = j.hear("router", t.Router), j.hear("isp", t.ISP), j.hear("game", t.Game)
	t.NetA, t.NetB = j.hear("a", t.NetA), j.hear("b", t.NetB)
	t.Net = join(t.NetA, t.NetB)
	m := marks{}
	m.router, m.isp, m.game = flag(j.router.bad(t.Router, j.Slack)), flag(j.isp.bad(t.ISP, j.Slack)), flag(j.gm.bad(t.Game, j.Slack) || t.Frozen)
	badA, badB := j.a.bad(t.NetA, j.Slack), j.b.bad(t.NetB, j.Slack)
	heardA, heardB := t.NetA.State != Off, t.NetB.State != Off
	m.net = flag(!t.Connected || (heardA || heardB) && (badA || !heardA) && (badB || !heardB))
	if t.CPU >= 97 {
		j.hot++
	} else {
		j.hot = 0
	}
	m.squeeze = flag(j.hot >= 5)
	fps := t.FPS
	if t.Away {
		fps = 0
	}
	m.slow = flag(j.dropped(fps))
	m.pc = flag(t.Stall >= 300 || j.hot >= 5 || m.slow == yes)
	down, up := float64(t.Down), float64(t.Up)
	j.peakDown, j.peakUp = max(down, j.peakDown*.9995), max(up, j.peakUp*.9995)
	if down >= 500_000 && down >= j.peakDown*.6 {
		m.load = "down"
	} else if up >= 150_000 && up >= j.peakUp*.6 {
		m.load = "up"
	}
	m.lag = m.net == yes || m.game == yes || m.pc == yes
	t.Lag = m.lag
	m.tick = *t
	if j.open {
		j.event = append(j.event, m)
		if m.lag {
			j.calm = 0
		} else {
			j.calm++
		}
		if j.calm >= 5 || len(j.event) >= 1800 {
			return j.Close()
		}
		return nil
	}
	j.recent = append(j.recent, m)
	if len(j.recent) > 4 {
		j.recent = j.recent[1:]
	}
	n := 0
	for _, r := range j.recent {
		if r.lag {
			n++
		}
	}
	if n >= 2 {
		j.open, j.calm = true, 0
		if !m.lag {
			j.calm = 1
		}
		j.event, j.recent = j.recent, nil
	}
	return nil
}

func (j *Judge) Current() *Event {
	if !j.open {
		return nil
	}
	return verdict(j.event, j)
}

func (j *Judge) Close() *Event {
	if !j.open {
		return nil
	}
	e := verdict(j.event, j)
	j.open, j.event, j.recent, j.calm = false, nil, nil, 0
	return e
}

func (j *Judge) Drop(cause string) bool {
	if !j.open || verdict(j.event, j).Cause != cause {
		return false
	}
	j.open, j.event, j.recent, j.calm = false, nil, nil, 0
	return true
}

func first(list []marks) (string, int64) {
	for i, m := range list {
		if !m.lag {
			continue
		}
		for _, x := range list[max(0, i-2) : i+1] {
			at := x.tick.Time
			switch {
			case !x.tick.Connected:
				return "unplugged", at
			case x.slow == yes:
				return "frames", at
			case x.pc == yes:
				return "pc", at
			case x.router == yes && x.tick.Router.State != Off:
				return "router", at
			case x.load != "":
				return x.load, at
			case x.isp == yes && x.tick.ISP.State != Off:
				return "isp", at
			}
		}
		if m.net == yes {
			return "net", m.tick.Time
		}
		return "game", m.tick.Time
	}
	return "", 0
}

func eater(list []marks, way string) (string, int) {
	times, sums, all := map[string]int{}, map[string]int{}, 0
	for _, m := range list {
		if m.load == "" {
			continue
		}
		all++
		x := m.tick.DownBy
		if way == "up" {
			x = m.tick.UpBy
		}
		if x.Name != "" {
			times[x.Name]++
			sums[x.Name] += x.Share
		}
	}
	best := ""
	for name, n := range times {
		if n > times[best] || n == times[best] && name < best {
			best = name
		}
	}
	if best == "" || times[best]*2 < all {
		return "", 0
	}
	return best, sums[best] / times[best]
}

func verdict(list []marks, j *Judge) *Event {
	e := &Event{}
	var n, net, game, pc, squeezed, slow, router, heard, isp, ispHeard, load, up, lost, anchorsFine, hot int
	unplugged := false
	link := ""
	apps := map[string]int{}
	for _, m := range list {
		if !m.lag {
			continue
		}
		t := m.tick
		if e.Start == 0 {
			e.Start = t.Time
		}
		e.End = t.Time + 1000
		n++
		link = t.Link
		unplugged = unplugged || !t.Connected
		if m.pc == yes {
			pc++
			apps[t.App]++
		}
		if m.slow == yes {
			slow++
			if t.Hot {
				hot++
				e.Heat = max(e.Heat, t.Heat)
			}
		}
		if m.squeeze == yes {
			squeezed++
		}
		if m.load != "" {
			load++
		}
		if m.load == "up" {
			up++
		}
		worst := t.Net
		if m.net == yes {
			net++
			if t.Router.State != Off {
				heard++
				if m.router == yes {
					router++
				}
			}
			if t.ISP.State != Off {
				ispHeard++
				if m.isp == yes {
					isp++
				}
			}
		} else if m.game == yes {
			game++
			worst = t.Game
			if t.Net.State == OK {
				anchorsFine++
			}
		}
		if worst.State == Lost || !t.Connected || m.net != yes && t.Frozen {
			lost++
		} else {
			e.Worst = max(e.Worst, worst.MS)
		}
	}
	if n == 0 {
		return e
	}
	e.Lost = lost
	e.First, e.Since = first(list)
	switch {
	case unplugged:
		e.Cause, e.Detail, e.Sure = "home", "unplugged", true
	case pc*5 >= n*3 && (net*2 < n || squeezed*2 >= n):
		e.Cause, e.Detail, e.Sure = "pc", "stall", net == 0 && game == 0
		if squeezed*2 >= n {
			e.Detail = "cpu"
		} else if list[len(list)-1].tick.Memory >= 93 {
			e.Detail = "memory"
		} else if slow*2 >= pc {
			e.Detail = "frames"
			if hot*2 > slow {
				e.Detail, e.Sure = "heat", false
			}
		}
		most := 0
		for a, c := range apps {
			if a != "" && (c > most || c == most && a < e.App) {
				e.App, most = a, c
			}
		}
	case net > 0 && net >= game:
		switch {
		case load*2 >= net:
			e.Cause, e.Detail = "load", "down"
			if up*2 > load {
				e.Detail = "up"
			}
			e.Eater, e.Share = eater(list, e.Detail)
		case heard > 0 && router*2 >= heard:
			e.Cause, e.Detail, e.Sure = "home", link, heard >= 3 && router*4 >= heard*3
		case heard == 0:
			e.Cause, e.Detail = "unknown", ""
		default:
			e.Cause, e.Detail = "isp", "beyond"
			if ispHeard > 0 && isp*2 >= ispHeard {
				e.Detail = "inside"
			}
			e.Sure = net >= 3
		}
	case game > 0:
		e.Cause, e.Sure = "server", game >= 3 && anchorsFine == game
	default:
		e.Cause = "unknown"
	}
	if e.Cause == "server" {
		e.Normal, _ = j.gm.normal()
		return e
	}
	a, known := j.a.normal()
	b, also := j.b.normal()
	if !known || also && b < a {
		a = b
	}
	e.Normal = a
	return e
}
