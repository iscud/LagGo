package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sys/windows"

	"laggo/internal/judge"
)

type Host interface {
	Emit(event string, data any)
	PickSave(title, name string) (string, error)
	Hotkey(on bool, press, toggle func()) bool
	Autostart() bool
	SetAutostart(on bool) error
	Quit()
	Alert()
	Badge(Badge)
	Toast(Toast)
	Open(uri string) error
	Play(sound []byte)
	Allow() error
}

type Settings struct {
	Theme      string   `json:"theme"`
	Language   string   `json:"language"`
	Server     string   `json:"server"`
	Background bool     `json:"background"`
	Hotkey     bool     `json:"hotkey"`
	Autostart  bool     `json:"autostart"`
	Overlay    bool     `json:"overlay"`
	Corner     string   `json:"corner"`
	When       string   `json:"when"`
	Opacity    int      `json:"opacity"`
	CPU        bool     `json:"cpu"`
	Clock      bool     `json:"clock"`
	Discord    bool     `json:"discord"`
	DiscordID  string   `json:"discordID"`
	Size       string   `json:"size"`
	Detail     bool     `json:"detail"`
	Sound      bool     `json:"sound"`
	Only       bool     `json:"only"`
	Names      bool     `json:"names"`
	Sense      string   `json:"sense"`
	Shell      string   `json:"shell"`
	Added      []string `json:"added"`
	Ignored    []string `json:"ignored"`
	Ping       bool     `json:"ping"`
	FPS        bool     `json:"fps"`
	Low        bool     `json:"low"`
	GPU        bool     `json:"gpu"`
	Memory     bool     `json:"memory"`
	Graph      bool     `json:"graph"`
	Labels     bool     `json:"labels"`
	Style      string   `json:"style"`
	Column     bool     `json:"column"`
	ShiftX     int      `json:"shiftX"`
	ShiftY     int      `json:"shiftY"`
	Summary    bool     `json:"summary"`
	Map        bool     `json:"map"`
	Stats      bool     `json:"stats"`
	Toast      bool     `json:"toast"`
	ToastPlace string   `json:"toastPlace"`
	Hat        string   `json:"hat"`
	BoostAuto  bool     `json:"boostAuto"`
	BoostClose []string `json:"boostClose"`
	Updates    bool     `json:"updates"`
	AutoUpdate bool     `json:"autoUpdate"`
	Intro      bool     `json:"intro"`
	Taps       bool     `json:"taps"`
	Volume     int      `json:"volume"`
	Hog        bool     `json:"hog"`
	Heat       bool     `json:"heat"`
	HeatTell   bool     `json:"heatTell"`
	Seen       string   `json:"seen"`
}

type Live struct {
	Tick    judge.Tick   `json:"tick"`
	Status  string       `json:"status"`
	Event   *judge.Event `json:"event"`
	Server  string       `json:"server"`
	Via     string       `json:"via"`
	Slow    bool         `json:"slow"`
	Count   int          `json:"count"`
	Date    string       `json:"date"`
	Playing *Playing     `json:"playing"`
	Jitter  int          `json:"jitter"`
	Loss    int          `json:"loss"`
	Testing bool         `json:"testing"`
	Discord string       `json:"discord"`
	FPS     int          `json:"fps"`
	Low     int          `json:"low"`
	GPU     int          `json:"gpu"`
	Frames  string       `json:"frames"`
	Boost   bool         `json:"boost"`
	Level   int          `json:"level"`
	Users   []NetUser    `json:"users"`
	Sees    bool         `json:"sees"`
}

type Boot struct {
	Version  string       `json:"version"`
	Settings Settings     `json:"settings"`
	Recent   []judge.Tick `json:"recent"`
	Live     Live         `json:"live"`
	HotkeyOK bool         `json:"hotkeyOK"`
	NeedID   bool         `json:"needID"`
	Away     bool         `json:"away"`
}

type Source interface {
	Take(s Settings) (judge.Tick, Extra)
	Close()
}

type Extra struct {
	Server    string
	Via       string
	Slow      bool
	Moved     []string
	Playing   *Playing
	Low       int
	GPU       int
	Frames    string
	Left      bool
	Job       string
	Place     string
	Address   string
	Link      string
	Speed     int
	Users     []NetUser
	SeesUsers bool
}

type App struct {
	ctx     context.Context
	cancel  context.CancelFunc
	host    Host
	dir     string
	version string
	now     func() time.Time
	source  Source
	done    chan struct{}
	ended   sync.WaitGroup

	mu            sync.Mutex
	set           Settings
	store         *store
	judge         *judge.Judge
	day           Day
	recent        []judge.Tick
	live          Live
	seen          int
	saved         time.Time
	last          *judge.Event
	hotkeyOK      bool
	library       map[string]Title
	preview       time.Time
	gone          int
	lagging       bool
	busy, testing atomic.Bool
	shownID       string
	rpc           string
	rest          atomic.Int64
	hidden        bool
	away          bool
	was           *Playing
	wasSeen       time.Time
	group, met    string
	metAt         time.Time
	lastMS        int
	lastMSAt      time.Time
	boost         boosting
	changes       journal
	cut           int64
	linkNew       string
	linkFor       int
	servers       map[string]*Server
	serversAt     time.Time
	job           string
	pet           petFile
	petAt         time.Time
	update        Update
	found         release
	toldOf        string
	updating      atomic.Bool
	tried         time.Time
	installed     bool
	releases      string
	install       func(string) error
	warn          warned
}

func defaults() Settings {
	return Settings{Theme: "system", Language: "system", Background: true, Hotkey: true, Overlay: true, Corner: "top-left", When: "always", Opacity: 85, Size: "medium", Names: true, Sense: "normal", Shell: "coral", Added: []string{}, Ignored: []string{}, Ping: true, FPS: true, Labels: true, Style: "card", ShiftX: 14, ShiftY: 14, Summary: true, Map: true, Stats: true, Discord: true, Toast: true, ToastPlace: "top-right", BoostClose: []string{}, Updates: true, Intro: true, Taps: true, Volume: 60, Hog: true, HeatTell: true}
}

func New(dir, version string) *App {
	a := &App{ctx: context.Background(), dir: dir, version: version, now: time.Now, done: make(chan struct{}), set: defaults(), judge: judge.New(), recent: []judge.Tick{}, live: Live{Status: "starting", Users: []NetUser{}}, releases: releases, install: runSetup}
	if data, err := os.ReadFile(a.file()); err == nil {
		if err := json.Unmarshal(data, &a.set); err != nil {
			slog.Error("settings", "error", err)
			a.set = defaults()
		}
	}
	a.set.Added, a.set.Ignored, a.set.BoostClose = cleanGames(a.set.Added), cleanGames(a.set.Ignored), cleanGames(a.set.BoostClose)
	a.judge.Slack = senses[a.set.Sense]
	if a.judge.Slack == 0 {
		a.set.Sense, a.judge.Slack = "normal", 100
	}
	a.loadLibrary()
	a.loadChanges()
	a.loadServers()
	return a
}

var senses = map[string]int{"high": 60, "normal": 100, "low": 200}

func (a *App) file() string { return filepath.Join(a.dir, "settings.json") }

func Start(a *App, ctx context.Context, h Host, s Source) error {
	st, err := openStore(a.dir)
	if err != nil {
		return err
	}
	if s == nil {
		if s, err = newNetwork(); err != nil {
			return err
		}
	}
	a.mu.Lock()
	a.host, a.store, a.source = h, st, s
	a.ctx, a.cancel = context.WithCancel(ctx)
	a.turn()
	a.loadPet()
	a.recoverPlan()
	hotkey := a.set.Hotkey
	a.mu.Unlock()
	ok := h.Hotkey(hotkey, a.pressed, a.toggle)
	a.mu.Lock()
	a.hotkeyOK = ok
	a.mu.Unlock()
	a.ended.Go(a.loop)
	a.ended.Go(a.presence)
	a.ended.Go(a.updates)
	return nil
}

func Stop(a *App) {
	if a.source == nil {
		return
	}
	a.host.Hotkey(false, nil, nil)
	close(a.done)
	a.cancel()
	a.ended.Wait()
	a.source.Close()
	a.mu.Lock()
	defer a.mu.Unlock()
	a.keep(a.judge.Close())
	a.write()
	a.slowDown()
	a.savePet()
	a.saveServers()
	a.store.root.Close()
}

func KeepRunning(a *App) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.set.Background
}

func Arabic(a *App) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.set.Language != "system" {
		return a.set.Language == "ar"
	}
	return systemArabic()
}

func systemArabic() bool {
	names, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	return err == nil && len(names) > 0 && strings.HasPrefix(names[0], "ar")
}

func (a *App) turn() {
	date := a.now().Format(time.DateOnly)
	if a.day.Date == date {
		return
	}
	a.write()
	d, err := a.store.load(date)
	if err != nil {
		slog.Error("day", "error", err)
	}
	a.day = d
}

func (a *App) write() {
	if a.store == nil || a.day.Date == "" || a.day.Seconds == 0 && len(a.day.Events) == 0 {
		return
	}
	if err := a.store.save(a.day); err != nil {
		slog.Error("save", "error", err)
	}
	a.saved = a.now()
}

func (a *App) keep(e *judge.Event) {
	if e == nil {
		return
	}
	a.trace(e)
	a.last = e
	if len(a.day.Events) < 3000 {
		a.day.Events = append(a.day.Events, *e)
	}
}

func (a *App) loop() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-a.done:
			return
		case <-t.C:
			a.step()
		}
	}
}

func (a *App) step() {
	a.mu.Lock()
	set := a.set
	a.mu.Unlock()
	tick, extra := a.source.Take(set)
	tick.Time = a.now().UnixMilli()
	a.mu.Lock()
	if len(extra.Moved) > 0 {
		a.judge.Forget(extra.Moved...)
	}
	closed := (*judge.Event)(nil)
	if tick.Stall > 5000 {
		closed = a.judge.Close()
		tick.Stall = 0
	}
	if extra.Left && a.judge.Drop("server") {
		a.unlag()
	}
	testing := a.testing.Load() || tick.Time < a.rest.Load()
	judge.See(&tick)
	if tick.Connected && tick.Net.State != judge.Lost {
		a.gone = 0
	} else {
		a.gone++
	}
	loading := extra.Playing != nil && extra.Playing.Loading && a.gone < 8
	if extra.Playing != nil {
		extra.Playing.Loading = loading
	}
	if testing || loading {
		if e := a.judge.Close(); e != nil {
			closed = e
		}
	} else if e := a.judge.Add(&tick); e != nil {
		closed = e
	}
	playing := extra.Playing
	counted := !set.Only || playing != nil
	if !counted {
		closed = nil
	}
	if closed != nil && playing != nil {
		closed.Game = playing.ID
	}
	a.keep(closed)
	a.turn()
	opened := a.judge.Current() != nil && !a.lagging
	a.lagging = a.judge.Current() != nil
	if counted {
		a.day.Seconds++
		a.day.Hours[a.now().Hour()]++
	}
	var grown *Toast
	if playing != nil {
		view := tickView{tick.Lag, opened, -1, tick.FPS}
		if tick.Game.State == judge.OK && (extra.Via == "server" || extra.Via == "own") {
			view.ms = tick.Game.MS
		} else if tick.Net.State == judge.OK {
			view.ms = tick.Net.MS
		}
		if testing || loading {
			view = tickView{ms: -1, fps: tick.FPS}
		}
		a.remember(playing)
		a.play(playing, view)
		a.visit(playing, extra, view)
		if !testing && !loading && !tick.Lag {
			grown = a.grow(playing)
		}
	} else {
		a.job = ""
	}
	a.boostStep(playing)
	a.noticeLink(extra.Link, extra.Speed)
	summary := a.part(playing)
	a.seen++
	a.recent = append(a.recent, tick)
	if len(a.recent) > 180 {
		a.recent = slices.Clone(a.recent[len(a.recent)-180:])
	}
	now := a.judge.Current()
	status := "good"
	switch {
	case !tick.Connected:
		status = "offline"
	case now != nil:
		status = "lag"
	case a.seen < 8:
		status = "starting"
	}
	a.live = Live{Tick: tick, Status: status, Event: now, Server: extra.Server, Via: extra.Via, Slow: extra.Slow, Count: len(a.day.Events), Date: a.day.Date, Playing: playing, Testing: testing, Discord: a.rpc, FPS: tick.FPS, Low: extra.Low, GPU: extra.GPU, Frames: extra.Frames, Boost: a.boost.on, Level: level(a.pet.Seconds), Users: extra.Users, Sees: extra.SeesUsers}
	if a.live.Users == nil {
		a.live.Users = []NetUser{}
	}
	a.live.Jitter, a.live.Loss = quality(a.recent)
	if closed != nil || a.now().Sub(a.saved) > time.Minute {
		a.write()
	}
	live, badge := a.live, a.badge()
	toast := a.greet(playing)
	if toast == nil {
		toast = grown
	}
	if toast == nil {
		toast = a.hog(playing, testing)
	}
	if toast == nil {
		toast = a.heated(playing)
	}
	if summary != nil {
		toast = summary
	}
	a.mu.Unlock()
	if opened && counted && set.Sound {
		a.host.Alert()
	}
	a.host.Badge(badge)
	if toast != nil {
		a.host.Toast(*toast)
	}
	a.host.Emit("tick", live)
	if closed != nil {
		a.host.Emit("event", closed)
	}
}

func (a *App) unlag() {
	a.lagging = false
	for i := len(a.day.Sessions) - 1; i >= 0; i-- {
		if s := &a.day.Sessions[i]; s.Lags > 0 {
			s.Lags--
			return
		}
	}
}

func (a *App) ping() int {
	if ms := a.reading(); ms >= 0 {
		a.lastMS, a.lastMSAt = ms, a.now()
		return ms
	}
	if a.live.Event == nil && a.live.Tick.Connected && a.now().Sub(a.lastMSAt) < 8*time.Second {
		return a.lastMS
	}
	return -1
}

func (a *App) reading() int {
	r := a.live.Tick.Net
	if (a.live.Via == "server" || a.live.Via == "own") && a.live.Tick.Game.State != judge.Off {
		r = a.live.Tick.Game
	}
	if r.State != judge.OK {
		return -1
	}
	return r.MS
}

func (a *App) PreviewBadge() {
	a.mu.Lock()
	a.preview = a.now().Add(6 * time.Second)
	b := a.badge()
	a.mu.Unlock()
	a.host.Badge(b)
}

func (a *App) pressed() {
	e, err := a.Felt()
	if err == nil {
		a.host.Emit("felt", e)
		a.mu.Lock()
		t := a.noted(e)
		a.mu.Unlock()
		a.host.Toast(t)
	}
}

func (a *App) Felt() (*judge.Event, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.seen < 8 {
		return nil, errors.New("starting")
	}
	if e := a.judge.Current(); e != nil {
		return e, nil
	}
	now := a.now().UnixMilli()
	if a.last != nil && now-a.last.End < 20_000 {
		return a.last, nil
	}
	e := &judge.Event{Start: now - 5000, End: now, Cause: "server", Detail: "felt"}
	if r := a.live.Tick.Net; r.State == judge.OK {
		e.Worst, e.Normal = r.MS, r.MS
	}
	if p := a.live.Playing; p != nil {
		e.Game = p.ID
		if n := len(a.day.Sessions); n > 0 && a.day.Sessions[n-1].Game == p.ID {
			a.day.Sessions[n-1].Lags++
		}
	}
	a.keep(e)
	a.write()
	a.live.Count = len(a.day.Events)
	return e, nil
}

func (a *App) Boot() Boot {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.set
	if a.host != nil {
		s.Autostart = a.host.Autostart()
	}
	return Boot{a.version, s, slices.Clone(a.recent), a.live, a.hotkeyOK, discordApp == "", a.away}
}

func (a *App) Days() ([]Summary, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.store == nil {
		return nil, errors.New("failed")
	}
	a.write()
	return a.store.list(a.now())
}

func (a *App) Day(date string) (Day, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.store == nil {
		return Day{}, errors.New("failed")
	}
	if date == "" || date == a.day.Date {
		d := a.day
		d.Events = slices.Clone(d.Events)
		return d, nil
	}
	return a.store.load(date)
}

var hostName = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,62}[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]{0,62}[A-Za-z0-9])?)*$`)

func cleanServer(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	if h, port, err := net.SplitHostPort(s); err == nil {
		if _, err := strconv.ParseUint(port, 10, 16); err != nil {
			return "", errors.New("bad_server")
		}
		s = h
	}
	if len(s) > 253 || !hostName.MatchString(s) {
		return "", errors.New("bad_server")
	}
	if ip, err := netip.ParseAddr(s); err == nil && (!ip.Is4() || ip.IsUnspecified() || ip.IsMulticast()) {
		return "", errors.New("bad_server")
	}
	return s, nil
}

func (a *App) SaveSettings(s Settings) (Settings, error) {
	server, err := cleanServer(s.Server)
	if err != nil {
		return s, err
	}
	s.Server = server
	if !slices.Contains([]string{"light", "dark", "system"}, s.Theme) || !slices.Contains([]string{"ar", "en", "system"}, s.Language) || senses[s.Sense] == 0 || s.Opacity < 20 || s.Opacity > 100 || !slices.Contains([]string{"always", "lag"}, s.When) ||
		!slices.Contains([]string{"top-left", "top-center", "top-right", "bottom-left", "bottom-center", "bottom-right"}, s.Corner) || !slices.Contains([]string{"small", "medium", "large"}, s.Size) || !slices.Contains([]string{"coral", "mint", "violet", "blue", "gold", "rose", "night", "lime", "snow"}, s.Shell) ||
		!slices.Contains([]string{"top-left", "top-right", "bottom-left", "bottom-right"}, s.ToastPlace) || !slices.Contains([]string{"card", "light", "text"}, s.Style) || s.ShiftX < 0 || s.ShiftX > 400 || s.ShiftY < 0 || s.ShiftY > 400 {
		return s, errors.New("failed")
	}
	a.mu.Lock()
	open := (s.Shell == a.set.Shell || a.unlocked("shell", s.Shell)) && (s.Hat == a.set.Hat || a.unlocked("hat", s.Hat))
	a.mu.Unlock()
	if !open {
		return s, errors.New("locked")
	}
	if s.DiscordID = strings.TrimSpace(s.DiscordID); s.DiscordID != "" && !discordID.MatchString(s.DiscordID) {
		return s, errors.New("discord_id")
	}
	if len(s.Seen) > 20 || s.Volume < 5 || s.Volume > 100 {
		return s, errors.New("failed")
	}
	s.Added, s.Ignored, s.BoostClose = cleanGames(s.Added), cleanGames(s.Ignored), cleanGames(s.BoostClose)
	if s.Autostart != a.host.Autostart() {
		if err := a.host.SetAutostart(s.Autostart); err != nil {
			return s, errors.New("failed")
		}
	}
	a.mu.Lock()
	changed := s.Hotkey != a.set.Hotkey
	a.mu.Unlock()
	if changed {
		if ok := a.host.Hotkey(s.Hotkey, a.pressed, a.toggle); !ok {
			return s, errors.New("hotkey")
		}
	}
	data, _ := json.MarshalIndent(s, "", "  ")
	if err := replace(a.file(), data); err != nil {
		return s, errors.New("failed")
	}
	a.mu.Lock()
	a.set, a.judge.Slack = s, senses[s.Sense]
	if changed {
		a.hotkeyOK = true
	}
	a.mu.Unlock()
	return s, nil
}

func (a *App) SaveCard(title, name, image string) (bool, error) {
	if len(image) > 12<<20 {
		return false, errors.New("failed")
	}
	data, err := base64.StdEncoding.DecodeString(image)
	if err != nil || !bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) {
		return false, errors.New("failed")
	}
	path, err := a.host.PickSave(title, name)
	if err != nil {
		return false, errors.New("failed")
	}
	if path == "" {
		return false, nil
	}
	if !strings.EqualFold(filepath.Ext(path), ".png") {
		path += ".png"
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return false, errors.New("failed")
	}
	return true, nil
}

func (a *App) AllowFrames() error {
	if a.host.Allow() != nil {
		return errors.New("failed")
	}
	return nil
}

func (a *App) Quit() { a.host.Quit() }

var _ Source = (*network)(nil)
