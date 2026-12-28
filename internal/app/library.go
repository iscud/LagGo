package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

type Title struct {
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Last  int64  `json:"last"`
	image string
}

type Session struct {
	Game       string `json:"game"`
	Start      int64  `json:"start"`
	End        int64  `json:"end"`
	Seconds    int    `json:"seconds"`
	LagSeconds int    `json:"lagSeconds"`
	Lags       int    `json:"lags"`
	Sum        int64  `json:"sum"`
	Samples    int    `json:"samples"`
	Frames     int64  `json:"frames"`
	FrameCount int    `json:"frameCount"`
}

type GameStat struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Icon       string         `json:"icon"`
	Seconds    int            `json:"seconds"`
	LagSeconds int            `json:"lagSeconds"`
	Lags       int            `json:"lags"`
	Ping       int            `json:"ping"`
	FPS        int            `json:"fps"`
	Last       int64          `json:"last"`
	Times      int            `json:"times"`
	Causes     map[string]int `json:"causes"`
	Sessions   []Session      `json:"sessions"`
}

type Hour struct {
	Seconds int `json:"seconds"`
	Lags    int `json:"lags"`
}

func (a *App) loadLibrary() {
	a.library = map[string]Title{}
	data, err := os.ReadFile(filepath.Join(a.dir, "games.json"))
	if err == nil {
		if err := json.Unmarshal(data, &a.library); err != nil {
			slog.Error("games", "error", err)
		}
	}
	if a.library == nil {
		a.library = map[string]Title{}
	}
	oldest := a.now().AddDate(0, 0, -keepDays).UnixMilli()
	for id, t := range a.library {
		if t.Last < oldest {
			delete(a.library, id)
		}
	}
}

func (a *App) saveLibrary() {
	data, err := json.Marshal(a.library)
	if err == nil {
		err = replace(filepath.Join(a.dir, "games.json"), data)
	}
	if err != nil {
		slog.Error("games", "error", err)
	}
}

func replace(path string, data []byte) error {
	tmp := path + ".new"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (a *App) remember(p *Playing) {
	t, ok := a.library[p.ID]
	now := a.now().UnixMilli()
	fresh := !ok || t.Name != p.Name && p.Name != "" && !strings.HasPrefix(p.ID, "roblox:")
	if !fresh && now-t.Last < 60_000 && (t.Icon != "" || p.Icon == "") {
		return
	}
	if fresh {
		t.Name = p.Name
	}
	if t.Icon == "" {
		t.Icon = p.Icon
	}
	t.Last = now
	a.library[p.ID] = t
	a.saveLibrary()
}

func (a *App) play(p *Playing, k tickView) {
	now := a.now().UnixMilli()
	var s *Session
	for i := len(a.day.Sessions) - 1; i >= 0; i-- {
		if x := &a.day.Sessions[i]; x.Game == p.ID && now-x.End < 5*60_000 && x.Start >= a.cut {
			s = x
			break
		}
	}
	if s == nil {
		if len(a.day.Sessions) >= 500 {
			return
		}
		a.day.Sessions = append(a.day.Sessions, Session{Game: p.ID, Start: now})
		s = &a.day.Sessions[len(a.day.Sessions)-1]
	}
	s.End = now
	s.Seconds++
	if k.lag {
		s.LagSeconds++
	}
	if k.opened {
		s.Lags++
	}
	if k.ms >= 0 {
		s.Sum += int64(k.ms)
		s.Samples++
	}
	if k.fps > 0 {
		s.Frames += int64(k.fps)
		s.FrameCount++
	}
	p.Seconds, p.Lags, p.LagSeconds = s.Seconds, s.Lags, s.LagSeconds
}

type tickView struct {
	lag, opened bool
	ms          int
	fps         int
}

func (a *App) Titles() map[string]Title {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := map[string]Title{}
	for id, t := range a.library {
		out[id] = t
	}
	return out
}

func (a *App) everyDay() ([]Day, error) {
	if a.store == nil {
		return nil, errors.New("failed")
	}
	a.write()
	list, err := a.store.list(a.now())
	if err != nil {
		return nil, errors.New("failed")
	}
	days := []Day{}
	for _, s := range list {
		if d, err := a.store.load(s.Date); err == nil {
			days = append(days, d)
		}
	}
	return days, nil
}

func (a *App) Games() ([]GameStat, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	days, err := a.everyDay()
	if err != nil {
		return nil, err
	}
	stats := map[string]*GameStat{}
	sums, counts := map[string]int64{}, map[string]int{}
	frames, drawn := map[string]int64{}, map[string]int{}
	for _, d := range days {
		for _, s := range d.Sessions {
			g := stats[s.Game]
			if g == nil {
				t := a.library[s.Game]
				g = &GameStat{ID: s.Game, Name: t.Name, Icon: t.Icon, Causes: map[string]int{}}
				if g.Name == "" {
					g.Name = s.Game
				}
				stats[s.Game] = g
			}
			g.Seconds += s.Seconds
			g.LagSeconds += s.LagSeconds
			g.Lags += s.Lags
			g.Times++
			g.Last = max(g.Last, s.End)
			g.Sessions = append(g.Sessions, s)
			sums[s.Game] += s.Sum
			counts[s.Game] += s.Samples
			frames[s.Game] += s.Frames
			drawn[s.Game] += s.FrameCount
		}
		for _, e := range d.Events {
			if g := stats[e.Game]; g != nil && e.Game != "" {
				g.Causes[e.Cause]++
			}
		}
	}
	out := []GameStat{}
	for id, g := range stats {
		if counts[id] > 0 {
			g.Ping = int(sums[id] / int64(counts[id]))
		}
		if drawn[id] > 0 {
			g.FPS = int(frames[id] / int64(drawn[id]))
		}
		slices.SortFunc(g.Sessions, func(x, y Session) int { return int((y.Start - x.Start) / 1000) })
		g.Sessions = g.Sessions[:min(len(g.Sessions), 20)]
		out = append(out, *g)
	}
	slices.SortFunc(out, func(x, y GameStat) int { return y.Seconds - x.Seconds })
	return out, nil
}

func (a *App) Hours() ([24]Hour, error) {
	var out [24]Hour
	a.mu.Lock()
	defer a.mu.Unlock()
	days, err := a.everyDay()
	if err != nil {
		return out, err
	}
	for _, d := range days {
		for i, n := range d.Hours {
			out[i].Seconds += n
		}
		for _, e := range d.Events {
			if h := time.UnixMilli(e.Start).Hour(); d.Hours[h] > 0 {
				out[h].Lags++
			}
		}
	}
	return out, nil
}

var web = &http.Client{CheckRedirect: func(r *http.Request, before []*http.Request) error {
	if r.URL.Scheme != "https" || len(before) > 5 {
		return errors.New("redirect")
	}
	return nil
}}

var universe = regexp.MustCompile(`^\d{1,18}$`)

func fetch(ctx context.Context, address string, limit int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	res, err := web.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, errors.New(res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, limit))
}

func experience(ctx context.Context, id string) (Title, error) {
	t := Title{}
	if !universe.MatchString(id) {
		return t, errors.New("bad id")
	}
	data, err := fetch(ctx, "https://games.roblox.com/v1/games?universeIds="+id, 1<<20)
	if err != nil {
		return t, err
	}
	var games struct{ Data []struct{ Name string } }
	if err := json.Unmarshal(data, &games); err != nil || len(games.Data) == 0 || games.Data[0].Name == "" {
		return t, errors.New("no name")
	}
	name := []rune(games.Data[0].Name)
	t.Name = string(name[:min(len(name), 80)])
	data, err = fetch(ctx, "https://thumbnails.roblox.com/v1/games/icons?size=512x512&format=Png&isCircular=false&universeIds="+id, 1<<20)
	if err != nil {
		return t, nil
	}
	var icons struct{ Data []struct{ ImageURL string } }
	if json.Unmarshal(data, &icons) != nil || len(icons.Data) == 0 {
		return t, nil
	}
	u, err := url.Parse(icons.Data[0].ImageURL)
	if err != nil || u.Scheme != "https" || !strings.HasSuffix(u.Hostname(), ".rbxcdn.com") {
		return t, nil
	}
	t.image = u.String()
	small := strings.Replace(t.image, "/512/512/", "/128/128/", 1)
	if img, err := fetch(ctx, small, 512<<10); err == nil && bytes.HasPrefix(img, []byte("\x89PNG\r\n\x1a\n")) {
		t.Icon = "data:image/png;base64," + base64.StdEncoding.EncodeToString(img)
	}
	return t, nil
}
