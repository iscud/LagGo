package app

import (
	"path/filepath"
	"slices"
	"strings"

	"laggo/internal/judge"
	"laggo/internal/probe"
)

type Playing struct {
	ID         string `json:"id"`
	Exe        string `json:"exe"`
	Name       string `json:"name"`
	Icon       string `json:"-"`
	Since      int64  `json:"since"`
	Front      bool   `json:"front"`
	Loading    bool   `json:"loading"`
	Reach      string `json:"reach"`
	Packets    int    `json:"packets"`
	Pause      int    `json:"pause"`
	Seconds    int    `json:"seconds"`
	Lags       int    `json:"lags"`
	LagSeconds int    `json:"lagSeconds"`
	Window     uint64 `json:"-"`
	Image      string `json:"-"`
	Place      string `json:"-"`
	Bar        int    `json:"-"`
}

type Item struct {
	Label string
	Value string
	Level int
}

type Badge struct {
	Show    bool
	Force   bool
	Window  uint64
	Items   []Item
	Graph   []int
	Column  bool
	Style   string
	ShiftX  int
	ShiftY  int
	Bar     int
	Cause   string
	Level   int
	Opacity int
	Corner  string
	Size    string
	RTL     bool
}

type Toast struct {
	Window  uint64
	Head    string
	Title   string
	Text    string
	Picture []byte
	Shell   string
	Hat     string
	Corner  string
	Bar     int
	Seconds int
	RTL     bool
}

var short = map[string][2]string{
	"home": {"Home network", "شبكة المنزل"}, "isp": {"Provider", "شركة الإنترنت"}, "server": {"Game server", "خادم اللعبة"},
	"load": {"Busy line", "خط مشغول"}, "pc": {"Your PC", "حاسوبك"}, "unknown": {"Lag", "تقطّع"},
}

func quality(list []judge.Tick) (jitter, loss int) {
	list = list[max(0, len(list)-60):]
	last, sum, steps, lost, asked := -1, 0, 0, 0, 0
	for _, t := range list {
		switch t.Net.State {
		case judge.OK:
			asked++
			if last >= 0 {
				sum += max(t.Net.MS-last, last-t.Net.MS)
				steps++
			}
			last = t.Net.MS
		case judge.Lost:
			asked++
			lost++
			last = -1
		}
	}
	if steps > 0 {
		jitter = (sum + steps/2) / steps
	}
	if asked > 0 {
		loss = lost * 100 / asked
	}
	return jitter, loss
}

func (a *App) Apps() []Open {
	a.mu.Lock()
	added := slices.Clone(a.set.Added)
	a.mu.Unlock()
	out, seen := []Open{}, map[string]bool{}
	for _, w := range probe.Windows() {
		exe := strings.ToLower(filepath.Base(w.Path))
		if w.Path == "" || seen[exe] || exe == "laggo.exe" || strings.Contains(strings.ToLower(w.Path), `\windows\`) || slices.Contains(added, exe) {
			continue
		}
		seen[exe] = true
		out = append(out, Open{exe, w.Title, probe.Icon(w.Path)})
	}
	return out
}

func cleanGames(list []string) []string {
	out := []string{}
	for _, s := range list {
		s = strings.ToLower(strings.TrimSpace(s))
		if s != "" && len(s) <= 120 && strings.HasSuffix(s, ".exe") && !strings.ContainsAny(s, `\/:`) && !slices.Contains(out, s) && len(out) < 100 {
			out = append(out, s)
		}
	}
	return out
}
