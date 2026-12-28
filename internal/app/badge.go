package app

import (
	"encoding/base64"
	"strconv"
	"strings"
	"time"

	"laggo/internal/judge"
)

func (a *App) arabic() bool {
	return a.set.Language == "ar" || a.set.Language == "system" && systemArabic()
}

func (a *App) look() Badge {
	s := a.set
	return Badge{Corner: s.Corner, Size: s.Size, Opacity: s.Opacity, Style: s.Style, Column: s.Column, ShiftX: s.ShiftX, ShiftY: s.ShiftY, RTL: a.arabic()}
}

func percent(n int) string { return strconv.Itoa(n) + "%" }

func (a *App) badge() Badge {
	l, s, now := a.live, a.set, a.now()
	trouble := l.Event != nil || l.Status == "offline"
	b, preview := a.look(), now.Before(a.preview)
	front := l.Playing != nil
	b.Show, b.Force = preview || s.Overlay && !a.hidden && front && (s.When != "lag" || trouble), preview
	if !b.Show {
		return b
	}
	if front {
		b.Window = l.Playing.Window
		if strings.HasPrefix(s.Corner, "top") && !strings.HasSuffix(s.Corner, "center") {
			b.Bar = l.Playing.Bar
		}
	}
	add := func(label, value string, level int) {
		if !s.Labels {
			label = ""
		}
		b.Items = append(b.Items, Item{label, value, level})
	}
	ms := a.ping()
	if ms > 120 {
		b.Level = 1
	}
	if s.Ping {
		value, level := "-- ms", 2
		if ms >= 0 {
			value, level = strconv.Itoa(ms)+" ms", b.Level
		}
		label := ""
		if s.Column && s.Labels {
			label = "PING"
		}
		b.Items = append(b.Items, Item{label, value, level})
	}
	sample := preview && !front
	if fps, low := l.FPS, l.Low; s.FPS && (fps > 0 || sample) {
		if sample {
			fps, low = 60, 52
		}
		level := 0
		if fps < 25 {
			level = 2
		} else if fps < 40 {
			level = 1
		}
		b.Items = append(b.Items, Item{"FPS", strconv.Itoa(fps), level})
		if s.Low && low > 0 {
			b.Items = append(b.Items, Item{"1%", strconv.Itoa(low), 0})
		}
	}
	if s.GPU && l.GPU >= 0 && (front || sample) {
		add("GPU", percent(l.GPU), 0)
	}
	if heat := l.Tick.Heat; s.Heat && (heat > 0 || sample) {
		level := 0
		if l.Tick.Hot {
			level = 1
		}
		if heat == 0 {
			heat = 64
		}
		add("TEMP", strconv.Itoa(heat)+"°C", level)
	}
	if s.CPU {
		add("CPU", percent(l.Tick.CPU), 0)
	}
	if s.Memory {
		add("RAM", percent(l.Tick.Memory), 0)
	}
	if s.Detail {
		b.Items = append(b.Items, Item{"±", strconv.Itoa(l.Jitter) + " ms", 0}, Item{"loss", percent(l.Loss), min(l.Loss, 1)})
	}
	if s.Clock {
		b.Items = append(b.Items, Item{"", now.Format("15:04"), 0})
	}
	if s.Graph {
		for _, t := range a.recent[max(0, len(a.recent)-60):] {
			v := -1
			if t.Net.State == judge.OK {
				v = min(t.Net.MS, 400)
			}
			b.Graph = append(b.Graph, v)
		}
	}
	if trouble && !(l.Playing != nil && l.Playing.Loading) {
		cause := "home"
		if l.Event != nil {
			cause = l.Event.Cause
		}
		b.Level, b.Cause = 2, short[cause][0]
		if b.RTL {
			b.Cause = short[cause][1]
		}
	}
	if len(b.Items) == 0 && b.Cause == "" && len(b.Graph) == 0 {
		b.Show = false
	}
	return b
}

func length(seconds int, ar bool) string {
	h, m := seconds/3600, seconds/60%60
	if ar {
		if h > 0 {
			return strconv.Itoa(h) + " س " + strconv.Itoa(m) + " د"
		}
		return strconv.Itoa(m) + " د"
	}
	if h > 0 {
		return strconv.Itoa(h) + "h " + strconv.Itoa(m) + "m"
	}
	return strconv.Itoa(m) + " min"
}

func (a *App) part(p *Playing) *Toast {
	now := a.now()
	if p != nil {
		if a.was != nil && a.was.ID != p.ID && a.was.Seconds > p.Seconds && now.Sub(a.wasSeen) < time.Minute && a.was.Exe == p.Exe && p.Place == "" {
			a.wasSeen = now
			return nil
		}
		a.was, a.wasSeen = p, now
		return nil
	}
	if a.was == nil || now.Sub(a.wasSeen) < 4*time.Second {
		return nil
	}
	last := a.was
	a.was, a.group, a.met = nil, "", ""
	if !a.set.Summary || last.Seconds < 180 {
		return nil
	}
	var s Session
	for i := len(a.day.Sessions) - 1; i >= 0; i-- {
		if a.day.Sessions[i].Game == last.ID {
			s = a.day.Sessions[i]
			break
		}
	}
	if s.Seconds == 0 {
		return nil
	}
	t := a.card(last)
	t.Window, t.Bar, t.Seconds = 0, 0, 9
	parts := []string{length(s.Seconds, t.RTL)}
	steady := percent(100 - s.LagSeconds*100/s.Seconds)
	if t.RTL {
		t.Head = "انتهت الجلسة"
		parts = append(parts, "الثبات "+steady)
	} else {
		t.Head = "Session finished"
		parts = append(parts, steady+" steady")
	}
	if s.Samples > 0 {
		parts = append(parts, strconv.FormatInt(s.Sum/int64(s.Samples), 10)+" ms")
	}
	if s.FrameCount > 0 {
		parts = append(parts, strconv.FormatInt(s.Frames/int64(s.FrameCount), 10)+" FPS")
	}
	t.Text = join(parts, t.RTL)
	return &t
}

func join(parts []string, rtl bool) string {
	if rtl {
		for i, p := range parts {
			if strings.HasSuffix(p, "ms") || strings.HasSuffix(p, "FPS") {
				parts[i] = "\u200e" + p + "\u200e"
			}
		}
		return strings.Join(parts, "\u200f  ·  \u200f")
	}
	return strings.Join(parts, "  ·  ")
}

func (a *App) card(p *Playing) Toast {
	t := Toast{Shell: a.set.Shell, Hat: a.set.Hat, Corner: a.set.ToastPlace, Seconds: 6, RTL: a.arabic()}
	if p == nil {
		return t
	}
	t.Window, t.Title = p.Window, p.Name
	if strings.HasPrefix(t.Corner, "top") {
		t.Bar = p.Bar
	}
	if _, data, ok := strings.Cut(p.Icon, ";base64,"); ok {
		t.Picture, _ = base64.StdEncoding.DecodeString(data)
	}
	return t
}

func (a *App) greet(p *Playing) *Toast {
	if p == nil {
		return nil
	}
	now := a.now()
	if group := p.Exe + strconv.FormatInt(p.Since, 10); group != a.group {
		a.group, a.met, a.metAt = group, "", now
	}
	if p.ID == a.met {
		return nil
	}
	if p.Exe == "robloxplayerbeta.exe" && p.Place == "" && (a.met != "" || a.set.Names && now.Sub(a.metAt) < 12*time.Second) {
		return nil
	}
	if now.Sub(a.metAt) < 2*time.Second && a.met == "" || a.seen < 3 {
		return nil
	}
	a.met = p.ID
	if !a.set.Toast {
		return nil
	}
	t := a.welcome(p)
	return &t
}

func (a *App) welcome(p *Playing) Toast {
	t := a.card(p)
	parts := []string{}
	ms := a.ping()
	if t.RTL {
		t.Head = "LagGo معك في اللعبة"
		if p != nil && p.Place != "" {
			t.Head = "دخلت الخريطة"
		}
		if ms >= 0 {
			parts = append(parts, "زمن الاستجابة \u200e"+strconv.Itoa(ms)+" ms\u200e")
		}
		if ms >= 0 && ms <= 80 {
			parts = append(parts, "لعباً ممتعاً")
		}
	} else {
		t.Head = "LagGo is with you"
		if p != nil && p.Place != "" {
			t.Head = "You joined"
		}
		if ms >= 0 {
			parts = append(parts, "Ping "+strconv.Itoa(ms)+" ms")
		}
		if ms >= 0 && ms <= 80 {
			parts = append(parts, "Have fun")
		}
	}
	t.Text = join(parts, t.RTL)
	return t
}

func (a *App) noted(e *judge.Event) Toast {
	t := a.card(a.live.Playing)
	t.Seconds, t.Picture = 4, nil
	i := 0
	t.Head, t.Text = "Lag noted", "You will find it in today's list"
	if t.RTL {
		i, t.Head, t.Text = 1, "سُجّل التقطّع", "ستجده في قائمة اليوم"
	}
	t.Title = short[e.Cause][i]
	return t
}

func (a *App) PreviewToast() {
	a.mu.Lock()
	t := a.welcome(a.live.Playing)
	if a.live.Playing == nil {
		t.Title = "Counter-Strike 2"
	}
	a.mu.Unlock()
	a.host.Toast(t)
}

func (a *App) toggle() {
	a.mu.Lock()
	a.hidden = !a.hidden
	b := a.badge()
	a.mu.Unlock()
	a.host.Badge(b)
}
