package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type Prize struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Level int    `json:"level"`
	Open  bool   `json:"open"`
}

type Pet struct {
	Level   int     `json:"level"`
	Seconds int     `json:"seconds"`
	Floor   int     `json:"floor"`
	Next    int     `json:"next"`
	Prizes  []Prize `json:"prizes"`
}

type petFile struct {
	Seconds int  `json:"seconds"`
	Counted bool `json:"counted"`
}

var prizes = []Prize{
	{"cap", "hat", 2, false}, {"rose", "shell", 3, false}, {"party", "hat", 3, false}, {"headset", "hat", 4, false}, {"night", "shell", 5, false},
	{"beanie", "hat", 5, false}, {"lime", "shell", 6, false}, {"crown", "hat", 7, false}, {"snow", "shell", 8, false}, {"wizard", "hat", 10, false},
}

func needs(level int) int { return 15 * 60 * level * (level - 1) }

func level(seconds int) int {
	n := 1
	for n < 99 && seconds >= needs(n+1) {
		n++
	}
	return n
}

func (a *App) petPath() string { return filepath.Join(a.dir, "snail.json") }

func (a *App) loadPet() {
	if data, err := os.ReadFile(a.petPath()); err == nil {
		_ = json.Unmarshal(data, &a.pet)
	}
	if a.pet.Counted {
		return
	}
	days, err := a.everyDay()
	if err != nil {
		return
	}
	a.pet = petFile{Counted: true}
	for _, d := range days {
		for _, s := range d.Sessions {
			a.pet.Seconds += max(0, s.Seconds-s.LagSeconds)
		}
	}
	a.savePet()
}

func (a *App) savePet() {
	data, _ := json.Marshal(a.pet)
	_ = replace(a.petPath(), data)
	a.petAt = a.now()
}

func (a *App) unlocked(kind, id string) bool {
	for _, p := range prizes {
		if p.ID == id && p.Kind == kind {
			return level(a.pet.Seconds) >= p.Level
		}
	}
	return kind == "hat" && id == "" || kind == "shell" && skinsFree[id]
}

var skinsFree = map[string]bool{"coral": true, "mint": true, "violet": true, "blue": true, "gold": true}

func (a *App) grow(p *Playing) *Toast {
	was := level(a.pet.Seconds)
	a.pet.Seconds++
	if now := level(a.pet.Seconds); now > was {
		a.savePet()
		t := a.card(p)
		t.Picture, t.Seconds = nil, 7
		won := false
		for _, x := range prizes {
			won = won || x.Level == now
		}
		n := strconv.Itoa(now)
		if t.RTL {
			t.Head, t.Title, t.Text = "حلزونك يكبر", "المستوى "+n, "استمر بهذا الثبات"
			if won {
				t.Text = "فُتحت لك هدية جديدة"
			}
		} else {
			t.Head, t.Title, t.Text = "Your snail is growing", "Level "+n, "Keep it steady"
			if won {
				t.Text = "You opened a new prize"
			}
		}
		return &t
	}
	if a.now().Sub(a.petAt) > time.Minute {
		a.savePet()
	}
	return nil
}

func (a *App) Snail() Pet {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := level(a.pet.Seconds)
	p := Pet{Level: n, Seconds: a.pet.Seconds, Floor: needs(n), Next: needs(n + 1), Prizes: []Prize{}}
	for _, x := range prizes {
		x.Open = n >= x.Level
		p.Prizes = append(p.Prizes, x)
	}
	return p
}
