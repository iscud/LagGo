package app

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"

	"laggo/internal/judge"
	"laggo/internal/probe"
)

type NetUser struct {
	Exe       string `json:"exe"`
	Name      string `json:"name"`
	Icon      string `json:"icon"`
	Path      string `json:"-"`
	Down      int64  `json:"down"`
	Up        int64  `json:"up"`
	DownShare int    `json:"downShare"`
	UpShare   int    `json:"upShare"`
}

type warned struct {
	exe   string
	since time.Time
	told  map[string]time.Time
	hot   time.Time
}

func share(part, whole int64) int {
	if whole <= 0 {
		return 0
	}
	return int(min(100, part*100/whole))
}

func (n *network) spend(in, out uint64) {
	if now := time.Now(); now.Sub(n.spentAt) < 1900*time.Millisecond {
		return
	} else {
		n.spentAt = now
	}
	list, down, up, ok := n.usage.Take(in, out)
	n.users, n.seesUsers = []NetUser{}, ok
	for _, x := range list {
		if len(n.users) == 5 {
			break
		}
		face, known := n.faces[x.Exe]
		if !known && x.Path != "" {
			face = Title{Name: probe.NameOf(x.Path), Icon: probe.Icon(x.Path)}
			n.faces[x.Exe] = face
		}
		n.users = append(n.users, NetUser{x.Exe, face.Name, face.Icon, x.Path, x.Down, x.Up, share(x.Down, max(down, x.Down)), share(x.Up, max(up, x.Up))})
	}
}

func eaters(list []NetUser) (down, up judge.Eater) {
	for _, x := range list {
		name := x.Name
		if x.Exe == probe.WindowsItself {
			name = x.Exe
		}
		if x.DownShare >= 40 && x.DownShare > down.Share {
			down = judge.Eater{Name: name, Share: x.DownShare}
		}
		if x.UpShare >= 40 && x.UpShare > up.Share {
			up = judge.Eater{Name: name, Share: x.UpShare}
		}
	}
	return down, up
}

func speed(n int64) string {
	if n >= 1_000_000 {
		return strconv.FormatFloat(float64(n)/1e6, 'f', 1, 64) + " MB/s"
	}
	return strconv.FormatInt(n/1000, 10) + " KB/s"
}

func (a *App) hog(p *Playing, busy bool) *Toast {
	if p == nil || busy || !a.set.Hog {
		a.warn.exe = ""
		return nil
	}
	uploading := a.live.Event != nil && a.live.Event.Cause == "load" && a.live.Event.Detail == "up"
	for _, x := range a.live.Users {
		down := x.Down >= 300_000 && x.DownShare >= 50
		if !down && !(uploading && x.Up >= 150_000 && x.UpShare >= 50) || x.Exe == p.Exe || x.Exe == "laggo.exe" {
			continue
		}
		now := a.now()
		if a.warn.exe != x.Exe {
			a.warn.exe, a.warn.since = x.Exe, now
			return nil
		}
		if told, ok := a.warn.told[x.Exe]; now.Sub(a.warn.since) < 6*time.Second || ok && now.Sub(told) < 15*time.Minute {
			return nil
		}
		if a.warn.told == nil {
			a.warn.told = map[string]time.Time{}
		}
		a.warn.told[x.Exe] = now
		t := a.hogCard(p, x, down)
		return &t
	}
	a.warn.exe = ""
	return nil
}

func (a *App) hogCard(p *Playing, x NetUser, down bool) Toast {
	t := a.card(p)
	t.Title, t.Picture, t.Seconds = x.Name, nil, 8
	if _, data, ok := strings.Cut(x.Icon, ";base64,"); ok {
		t.Picture, _ = base64.StdEncoding.DecodeString(data)
	}
	part, much := x.DownShare, speed(x.Down)
	if !down {
		part, much = x.UpShare, speed(x.Up)
	}
	if t.RTL {
		t.Head = "برنامج يستهلك الإنترنت"
		what := "التنزيل"
		if !down {
			what = "الرفع"
		}
		if x.Exe == probe.WindowsItself {
			t.Title = "خدمة في الخلفية"
		}
		t.Text = "\u200f" + percent(part) + " من " + what + "  ·  \u200e" + much + "\u200e"
		return t
	}
	t.Head = "Using up your internet"
	what := "download"
	if !down {
		what = "upload"
	}
	if x.Exe == probe.WindowsItself {
		t.Title = "A background service"
	}
	t.Text = percent(part) + " of the " + what + "  ·  " + much
	return t
}

func (a *App) heated(p *Playing) *Toast {
	if p == nil || !a.live.Tick.Hot || !a.set.HeatTell {
		a.warn.hot = time.Time{}
		return nil
	}
	now := a.now()
	if a.warn.hot.IsZero() {
		a.warn.hot = now
	}
	if told, ok := a.warn.told["\x00heat"]; now.Sub(a.warn.hot) < 10*time.Second || ok && now.Sub(told) < 30*time.Minute {
		return nil
	}
	if a.warn.told == nil {
		a.warn.told = map[string]time.Time{}
	}
	a.warn.told["\x00heat"] = now
	t := a.card(p)
	t.Picture, t.Seconds = nil, 8
	value := strconv.Itoa(a.live.Tick.Heat) + "°C"
	t.Head, t.Title, t.Text = "Your graphics card is hot", value, "Frames may drop until it cools down"
	if t.RTL {
		t.Head, t.Title, t.Text = "كرت الشاشة ساخن", "\u200e"+value+"\u200e", "قد تنخفض الإطارات حتى يبرد"
	}
	return &t
}

func (a *App) OpenUser(exe string) error {
	if exe == probe.WindowsItself {
		if a.host.Open("ms-settings:windowsupdate") != nil {
			return errors.New("failed")
		}
		return nil
	}
	a.mu.Lock()
	path := ""
	for _, x := range a.live.Users {
		if x.Exe == exe {
			path = x.Path
		}
	}
	a.mu.Unlock()
	if probe.Bring(exe) {
		return nil
	}
	if path == "" || !probe.Reopens(exe) || a.host.Open(path) != nil {
		return errors.New("no_window")
	}
	return nil
}
