package app

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"
)

type Server struct {
	Job        string `json:"job"`
	Place      string `json:"place"`
	Game       string `json:"game"`
	Address    string `json:"address"`
	First      int64  `json:"first"`
	Last       int64  `json:"last"`
	Seconds    int    `json:"seconds"`
	LagSeconds int    `json:"lagSeconds"`
	Lags       int    `json:"lags"`
	FPS        int    `json:"fps"`
	Best       bool   `json:"best"`
	Here       bool   `json:"here"`
	Frames     int64  `json:"frames"`
	FrameCount int    `json:"frameCount"`
}

const keepServers = 200

var (
	jobID   = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)
	placeID = regexp.MustCompile(`^\d{1,18}$`)
)

func (a *App) loadServers() {
	a.servers = map[string]*Server{}
	if data, err := os.ReadFile(filepath.Join(a.dir, "servers.json")); err == nil {
		_ = json.Unmarshal(data, &a.servers)
	}
	oldest := a.now().AddDate(0, 0, -30).UnixMilli()
	for id, s := range a.servers {
		if s == nil || s.Last < oldest || !jobID.MatchString(id) {
			delete(a.servers, id)
		}
	}
	if a.servers == nil {
		a.servers = map[string]*Server{}
	}
}

func (a *App) saveServers() {
	data, err := json.Marshal(a.servers)
	if err == nil {
		_ = replace(filepath.Join(a.dir, "servers.json"), data)
	}
	a.serversAt = a.now()
}

func (a *App) visit(p *Playing, e Extra, k tickView) {
	a.job = ""
	if p == nil || p.Place == "" || !jobID.MatchString(e.Job) || !placeID.MatchString(e.Place) {
		return
	}
	a.job = e.Job
	now := a.now().UnixMilli()
	s := a.servers[e.Job]
	if s == nil {
		if len(a.servers) >= keepServers {
			old := ""
			for id, x := range a.servers {
				if old == "" || x.Last < a.servers[old].Last {
					old = id
				}
			}
			delete(a.servers, old)
		}
		s = &Server{Job: e.Job, First: now}
		a.servers[e.Job] = s
	}
	s.Place, s.Game, s.Address, s.Last = e.Place, p.ID, e.Address, now
	if p.Loading {
		return
	}
	s.Seconds++
	if k.lag {
		s.LagSeconds++
	}
	if k.opened {
		s.Lags++
	}
	if k.fps > 0 {
		s.Frames += int64(k.fps)
		s.FrameCount++
	}
	if a.now().Sub(a.serversAt) > time.Minute {
		a.saveServers()
	}
}

func (s Server) steady() float64 {
	return 1 - (float64(s.LagSeconds)+3)/(float64(s.Seconds)+120)
}

func (a *App) Servers(game string) []Server {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := []Server{}
	for _, s := range a.servers {
		if s.Game != game || s.Seconds < 60 && s.Job != a.job {
			continue
		}
		x := *s
		x.Here = x.Job == a.job
		if x.FrameCount > 0 {
			x.FPS = int(x.Frames / int64(x.FrameCount))
		}
		out = append(out, x)
	}
	slices.SortFunc(out, func(x, y Server) int {
		if d := y.steady() - x.steady(); d > 0 {
			return 1
		} else if d < 0 {
			return -1
		}
		return int(min(1, max(-1, y.Last-x.Last)))
	})
	if len(out) > 1 && out[0].Seconds >= 300 {
		out[0].Best = true
	}
	return out[:min(len(out), 30)]
}

func (a *App) Rejoin(job string) error {
	a.mu.Lock()
	s := a.servers[job]
	a.mu.Unlock()
	if s == nil || !jobID.MatchString(job) || !placeID.MatchString(s.Place) {
		return errors.New("failed")
	}
	if a.host.Open("roblox://experiences/start?placeId="+s.Place+"&gameInstanceId="+job) != nil {
		return errors.New("failed")
	}
	return nil
}
