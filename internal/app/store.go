package app

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"laggo/internal/judge"
)

const keepDays = 60

type Day struct {
	Date     string        `json:"date"`
	Seconds  int           `json:"seconds"`
	Events   []judge.Event `json:"events"`
	Sessions []Session     `json:"sessions"`
	Hours    [24]int       `json:"hours"`
}

type Summary struct {
	Date    string `json:"date"`
	Seconds int    `json:"seconds"`
	Count   int    `json:"count"`
}

type store struct{ root *os.Root }

var dayFile = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}\.json$`)

func openStore(dir string) (*store, error) {
	dir = filepath.Join(dir, "days")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &store{root}, nil
}

func (s *store) load(date string) (Day, error) {
	name := date + ".json"
	d := Day{Date: date, Events: []judge.Event{}}
	if !dayFile.MatchString(name) {
		return d, errors.New("not_found")
	}
	data, err := s.root.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return d, nil
	}
	if err != nil {
		return d, err
	}
	if err := json.Unmarshal(data, &d); err != nil {
		return Day{Date: date, Events: []judge.Event{}}, err
	}
	d.Date = date
	if d.Events == nil {
		d.Events = []judge.Event{}
	}
	return d, nil
}

func (s *store) save(d Day) error {
	data, err := json.Marshal(d)
	if err != nil {
		return err
	}
	tmp := d.Date + ".new"
	if err := s.root.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return s.root.Rename(tmp, d.Date+".json")
}

func (s *store) list(now time.Time) ([]Summary, error) {
	entries, err := fs.ReadDir(s.root.FS(), ".")
	if err != nil {
		return nil, err
	}
	oldest := now.AddDate(0, 0, -keepDays).Format(time.DateOnly)
	out := []Summary{}
	for _, e := range entries {
		if !e.Type().IsRegular() || !dayFile.MatchString(e.Name()) {
			continue
		}
		date := strings.TrimSuffix(e.Name(), ".json")
		if date < oldest {
			_ = s.root.Remove(e.Name())
			continue
		}
		if d, err := s.load(date); err == nil {
			out = append(out, Summary{date, d.Seconds, len(d.Events)})
		}
	}
	slices.SortFunc(out, func(a, b Summary) int { return strings.Compare(b.Date, a.Date) })
	return out, nil
}
