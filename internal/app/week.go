package app

import (
	"slices"
	"time"
)

type WeekGame struct {
	Name    string `json:"name"`
	Icon    string `json:"icon"`
	Seconds int    `json:"seconds"`
}

type Week struct {
	From     string     `json:"from"`
	To       string     `json:"to"`
	Seconds  int        `json:"seconds"`
	Previous int        `json:"previous"`
	Lags     int        `json:"lags"`
	Steady   int        `json:"steady"`
	Ping     int        `json:"ping"`
	FPS      int        `json:"fps"`
	Games    []WeekGame `json:"games"`
	Best     string     `json:"best"`
	BestAt   int        `json:"bestAt"`
	Days     []int      `json:"days"`
	Level    int        `json:"level"`
}

func (a *App) Week() (Week, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	days, err := a.everyDay()
	if err != nil {
		return Week{}, err
	}
	now := a.now()
	noon := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, now.Location())
	w := Week{From: noon.AddDate(0, 0, -6).Format(time.DateOnly), To: noon.Format(time.DateOnly), Days: make([]int, 7), Games: []WeekGame{}, Level: level(a.pet.Seconds)}
	before := noon.AddDate(0, 0, -13).Format(time.DateOnly)
	all, played := []Session{}, map[string]int{}
	best := Stretch{Steady: -1}
	for _, d := range days {
		one := stretch(d.Sessions, 0, 1<<62)
		if d.Date < w.From || d.Date > w.To {
			if d.Date >= before && d.Date < w.From {
				w.Previous += one.Seconds
			}
			continue
		}
		date, err := time.ParseInLocation(time.DateOnly, d.Date, now.Location())
		if err != nil {
			continue
		}
		if i := 6 - int(noon.Sub(date.Add(12*time.Hour)).Hours()+12)/24; i >= 0 && i < 7 {
			w.Days[i] = one.Seconds
		}
		for _, s := range d.Sessions {
			played[s.Game] += s.Seconds
		}
		all = append(all, d.Sessions...)
		if one.Seconds >= 20*60 && (one.Steady > best.Steady || one.Steady == best.Steady && one.Seconds > best.Seconds) {
			best, w.Best, w.BestAt = one, d.Date, one.Steady
		}
	}
	s := stretch(all, 0, 1<<62)
	w.Seconds, w.Lags, w.Steady, w.Ping, w.FPS = s.Seconds, s.Lags, s.Steady, s.Ping, s.FPS
	for id, n := range played {
		t := a.library[id]
		if t.Name == "" {
			t.Name = id
		}
		w.Games = append(w.Games, WeekGame{t.Name, t.Icon, n})
	}
	slices.SortFunc(w.Games, func(x, y WeekGame) int { return y.Seconds - x.Seconds })
	w.Games = w.Games[:min(len(w.Games), 3)]
	return w, nil
}
