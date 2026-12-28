package app

import "laggo/internal/judge"

const mostTraces = 150

func (a *App) trace(e *judge.Event) {
	n := 0
	for _, x := range a.day.Events {
		if x.Trace != nil {
			n++
		}
	}
	from := e.Start - 12_000
	to := min(e.End+6000, from+40_000)
	if n >= mostTraces {
		return
	}
	t := &judge.Trace{}
	for _, k := range a.recent {
		if k.Time < from || k.Time > to {
			continue
		}
		if t.From == 0 {
			t.From = k.Time
		}
		t.Times = append(t.Times, int((k.Time-t.From+500)/1000))
		t.Ping = append(t.Ping, value(k.Net, k.Connected))
		t.Router = append(t.Router, value(k.Router, k.Connected))
		t.FPS = append(t.FPS, k.FPS)
		t.CPU = append(t.CPU, k.CPU)
		t.Down = append(t.Down, int(k.Down/1000))
		t.Up = append(t.Up, int(k.Up/1000))
		t.Frozen = append(t.Frozen, k.Frozen)
	}
	if len(t.Ping) >= 5 {
		e.Trace = t
	}
}

func value(r judge.Reading, connected bool) int {
	switch {
	case !connected || r.State == judge.Lost:
		return -1
	case r.State == judge.OK:
		return r.MS
	}
	return -2
}
