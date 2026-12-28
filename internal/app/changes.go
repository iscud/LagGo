package app

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	enough   = 15 * 60
	settleIn = 60
)

var changeKinds = []string{"cable", "wifi", "router", "provider", "server", "pc", "settings", "other"}

type Change struct {
	ID   int64  `json:"id"`
	Kind string `json:"kind"`
	Note string `json:"note"`
	Auto bool   `json:"auto"`
	From string `json:"from"`
	To   string `json:"to"`
}

type Stretch struct {
	Seconds int `json:"seconds"`
	Lags    int `json:"lags"`
	Hourly  int `json:"hourly"`
	Steady  int `json:"steady"`
	Ping    int `json:"ping"`
	FPS     int `json:"fps"`
}

type Compared struct {
	Change
	Before Stretch `json:"before"`
	After  Stretch `json:"after"`
	Ready  bool    `json:"ready"`
	Left   int     `json:"left"`
}

type journal struct {
	Link string   `json:"link"`
	List []Change `json:"list"`
}

func (a *App) loadChanges() {
	if data, err := os.ReadFile(filepath.Join(a.dir, "changes.json")); err == nil {
		if json.Unmarshal(data, &a.changes) != nil {
			a.changes = journal{}
		}
	}
	for _, c := range a.changes.List {
		a.cut = max(a.cut, c.ID)
	}
}

func (a *App) saveChanges() error {
	data, _ := json.Marshal(a.changes)
	return replace(filepath.Join(a.dir, "changes.json"), data)
}

func (a *App) record(c Change) error {
	c.ID = a.now().UnixMilli()
	if n := len(a.changes.List); n > 0 && a.changes.List[n-1].ID >= c.ID {
		c.ID = a.changes.List[n-1].ID + 1
	}
	a.changes.List = append(a.changes.List, c)
	if len(a.changes.List) > 60 {
		a.changes.List = slices.Clone(a.changes.List[len(a.changes.List)-60:])
	}
	a.cut = c.ID
	return a.saveChanges()
}

func (a *App) noticeLink(kind string, speed int) {
	key := ""
	switch {
	case kind == "wifi":
		key = "wifi"
	case kind == "cable" && speed > 0:
		key = "cable:" + strconv.Itoa(speed)
	}
	if key == "" || key == a.changes.Link {
		a.linkNew, a.linkFor = "", 0
		return
	}
	if key != a.linkNew {
		a.linkNew, a.linkFor = key, 0
	}
	if a.linkFor++; a.linkFor < settleIn {
		return
	}
	old := a.changes.Link
	a.changes.Link, a.linkNew, a.linkFor = key, "", 0
	if old == "" {
		_ = a.saveChanges()
		return
	}
	which, _, _ := strings.Cut(key, ":")
	_ = a.record(Change{Kind: which, Auto: true, From: old, To: key})
}

func (a *App) AddChange(kind, note string) error {
	if !slices.Contains(changeKinds, kind) {
		return errors.New("failed")
	}
	text := []rune(strings.Join(strings.Fields(note), " "))
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.record(Change{Kind: kind, Note: string(text[:min(len(text), 80)])}) != nil {
		return errors.New("failed")
	}
	return nil
}

func (a *App) RemoveChange(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.changes.List = slices.DeleteFunc(a.changes.List, func(c Change) bool { return c.ID == id })
	if a.saveChanges() != nil {
		return errors.New("failed")
	}
	return nil
}

func stretch(sessions []Session, from, to int64) Stretch {
	s := Stretch{Steady: 100}
	var bad, sum, samples, frames, drawn int64
	for _, x := range sessions {
		if x.Start < from || x.Start >= to {
			continue
		}
		s.Seconds += x.Seconds
		s.Lags += x.Lags
		bad += int64(x.LagSeconds)
		sum, samples = sum+x.Sum, samples+int64(x.Samples)
		frames, drawn = frames+x.Frames, drawn+int64(x.FrameCount)
	}
	if s.Seconds > 0 {
		s.Hourly = (s.Lags*3600*10/s.Seconds + 5) / 10
		s.Steady = 100 - int(bad*100/int64(s.Seconds))
	}
	if samples > 0 {
		s.Ping = int(sum / samples)
	}
	if drawn > 0 {
		s.FPS = int(frames / drawn)
	}
	return s
}

func (a *App) Changes() ([]Compared, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	days, err := a.everyDay()
	if err != nil {
		return nil, err
	}
	all := []Session{}
	for _, d := range days {
		all = append(all, d.Sessions...)
	}
	out := []Compared{}
	for i, c := range a.changes.List {
		from, to := c.ID-14*24*3600_000, a.now().UnixMilli()+1
		if i > 0 {
			from = max(from, a.changes.List[i-1].ID)
		}
		if i+1 < len(a.changes.List) {
			to = a.changes.List[i+1].ID
		}
		x := Compared{Change: c, Before: stretch(all, from, c.ID), After: stretch(all, c.ID, to)}
		x.Ready = x.Before.Seconds >= enough && x.After.Seconds >= enough
		x.Left = max(0, enough-x.After.Seconds)
		out = append(out, x)
	}
	slices.Reverse(out)
	return out, nil
}
