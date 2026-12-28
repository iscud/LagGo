package app

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"time"

	"golang.org/x/sys/windows"

	"laggo/internal/probe"
)

type BoostApp struct {
	Exe    string `json:"exe"`
	Name   string `json:"name"`
	Icon   string `json:"icon"`
	CPU    int    `json:"cpu"`
	MB     int    `json:"mb"`
	Loads  bool   `json:"loads"`
	Picked bool   `json:"picked"`
}

type Boost struct {
	On     bool       `json:"on"`
	Plan   bool       `json:"plan"`
	Since  int64      `json:"since"`
	Down   int64      `json:"down"`
	Apps   []BoostApp `json:"apps"`
	Stayed []string   `json:"stayed"`
}

type boosting struct {
	on, plan, played bool
	old              windows.GUID
	since, seen      time.Time
	skip             string
}

func (a *App) boostFile() string { return filepath.Join(a.dir, "power.json") }

func (a *App) recoverPlan() {
	data, err := os.ReadFile(a.boostFile())
	if err != nil {
		return
	}
	var saved struct{ Old string }
	if json.Unmarshal(data, &saved) == nil {
		if old, err := windows.GUIDFromString(saved.Old); err == nil {
			if now, ok := probe.ActivePlan(); ok && probe.IsFast(now) {
				probe.SetPlan(old)
			}
		}
	}
	os.Remove(a.boostFile())
}

func (a *App) boostView() Boost {
	return Boost{On: a.boost.on, Plan: a.boost.plan, Since: a.boost.since.UnixMilli(), Down: a.live.Tick.Down, Apps: []BoostApp{}, Stayed: []string{}}
}

func (a *App) BoostScan() Boost {
	a.mu.Lock()
	b, game, picked := a.boostView(), "", slices.Clone(a.set.BoostClose)
	if a.live.Playing != nil {
		game = a.live.Playing.Exe
	}
	a.mu.Unlock()
	for _, r := range probe.Closable(700*time.Millisecond, runtime.NumCPU(), game) {
		b.Apps = append(b.Apps, BoostApp{r.Exe, r.Name, probe.Icon(r.Path), r.CPU, r.MB, r.Loads, slices.Contains(picked, r.Exe)})
	}
	return b
}

func (a *App) speedUp() error {
	old, changed, ok := probe.FastPlan()
	if changed {
		data, _ := json.Marshal(struct{ Old string }{old.String()})
		if err := replace(a.boostFile(), data); err != nil {
			probe.SetPlan(old)
			return errors.New("failed")
		}
	}
	a.boost.on, a.boost.plan, a.boost.old = true, ok, old
	a.boost.since, a.boost.seen, a.boost.played = a.now(), a.now(), false
	return nil
}

func (a *App) BoostStart(list []string) (Boost, error) {
	list = cleanGames(list)
	a.mu.Lock()
	if p := a.live.Playing; p != nil {
		list = slices.DeleteFunc(list, func(s string) bool { return s == p.Exe })
	}
	set := a.set
	set.BoostClose = list
	a.mu.Unlock()
	if _, err := a.SaveSettings(set); err != nil {
		return Boost{}, err
	}
	stayed := []string{}
	if len(list) > 0 {
		stayed = append(stayed, probe.AskToClose(list, 4*time.Second)...)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.boost.on {
		if err := a.speedUp(); err != nil {
			return Boost{}, err
		}
	}
	b := a.boostView()
	b.Stayed = stayed
	return b, nil
}

func (a *App) slowDown() {
	if !a.boost.on {
		return
	}
	a.boost.on = false
	if now, ok := probe.ActivePlan(); ok && probe.IsFast(now) && a.boost.plan {
		probe.SetPlan(a.boost.old)
	}
	os.Remove(a.boostFile())
}

func (a *App) BoostStop() Boost {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.boost.skip = a.gameKey(a.live.Playing)
	a.slowDown()
	return a.boostView()
}

func (a *App) gameKey(p *Playing) string {
	if p == nil {
		return ""
	}
	return p.Exe + strconv.FormatInt(p.Since, 10)
}

func (a *App) boostStep(p *Playing) {
	now := a.now()
	if p != nil && !a.boost.on && a.set.BoostAuto && a.boost.skip != a.gameKey(p) {
		if a.speedUp() != nil {
			a.boost.skip = a.gameKey(p)
		}
	}
	if !a.boost.on {
		return
	}
	if p != nil {
		a.boost.played, a.boost.seen = true, now
		return
	}
	rest := 30 * time.Minute
	if a.boost.played {
		rest = 10 * time.Second
	}
	if now.Sub(a.boost.seen) >= rest {
		a.slowDown()
	}
}
