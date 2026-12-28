package app

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"laggo/internal/judge"
)

type ReportDay struct {
	Date    string `json:"date"`
	Watched int    `json:"watched"`
	Count   int    `json:"count"`
	Seconds int    `json:"seconds"`
}

type ReportEvent struct {
	Start   int64  `json:"start"`
	Seconds int    `json:"seconds"`
	Worst   int    `json:"worst"`
	Lost    int    `json:"lost"`
	Detail  string `json:"detail"`
	Router  int    `json:"router"`
}

type Report struct {
	From     string        `json:"from"`
	To       string        `json:"to"`
	Link     string        `json:"link"`
	Watched  int           `json:"watched"`
	Count    int           `json:"count"`
	Seconds  int           `json:"seconds"`
	Outages  int           `json:"outages"`
	Down     int           `json:"down"`
	Longest  int           `json:"longest"`
	Worst    int           `json:"worst"`
	Normal   int           `json:"normal"`
	Inside   int           `json:"inside"`
	Others   int           `json:"others"`
	Checks   int           `json:"checks"`
	Answered int           `json:"answered"`
	RouterMS int           `json:"routerMS"`
	Days     []ReportDay   `json:"days"`
	Hours    [24]Hour      `json:"hours"`
	Events   []ReportEvent `json:"events"`
	Cut      bool          `json:"cut"`
}

const mostRows = 100

func routerDuring(e judge.Event) (checks, answered, sum int) {
	if e.Trace == nil {
		return 0, 0, 0
	}
	for i, ms := range e.Trace.Router {
		if i >= len(e.Trace.Times) {
			break
		}
		at := e.Trace.From + int64(e.Trace.Times[i])*1000
		if at < e.Start-500 || at > e.End || ms == -2 {
			continue
		}
		checks++
		if ms >= 0 {
			answered++
			sum += ms
		}
	}
	return checks, answered, sum
}

func (a *App) Report(length int) (Report, error) {
	if length != 7 && length != 30 {
		return Report{}, errors.New("failed")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	days, err := a.everyDay()
	if err != nil {
		return Report{}, err
	}
	now := a.now()
	noon := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, now.Location())
	r := Report{From: noon.AddDate(0, 0, 1-length).Format(time.DateOnly), To: noon.Format(time.DateOnly), Link: a.live.Tick.Link, Events: []ReportEvent{}}
	at := map[string]int{}
	for i := range length {
		date := noon.AddDate(0, 0, i+1-length).Format(time.DateOnly)
		at[date] = i
		r.Days = append(r.Days, ReportDay{Date: date})
	}
	normal, sum := []int{}, 0
	for _, d := range days {
		i, ok := at[d.Date]
		if !ok {
			continue
		}
		day := &r.Days[i]
		day.Watched = d.Seconds
		r.Watched += d.Seconds
		for h, s := range d.Hours {
			r.Hours[h].Seconds += s
		}
		for _, e := range d.Events {
			if e.Cause != "isp" {
				r.Others++
				continue
			}
			s := max(1, int((e.End-e.Start+500)/1000))
			day.Count++
			day.Seconds += s
			r.Count++
			r.Seconds += s
			r.Hours[time.UnixMilli(e.Start).In(now.Location()).Hour()].Lags++
			r.Longest, r.Worst = max(r.Longest, s), max(r.Worst, e.Worst)
			if e.Lost >= 2 {
				r.Outages++
				r.Down += e.Lost
			}
			if e.Detail == "inside" {
				r.Inside++
			}
			if e.Normal > 0 {
				normal = append(normal, e.Normal)
			}
			checks, answered, ms := routerDuring(e)
			r.Checks, r.Answered, sum = r.Checks+checks, r.Answered+answered, sum+ms
			row := ReportEvent{e.Start, s, e.Worst, e.Lost, e.Detail, -1}
			if answered > 0 {
				row.Router = ms / answered
			}
			r.Events = append(r.Events, row)
		}
	}
	if r.Count == 0 {
		return r, nil
	}
	if r.Answered > 0 {
		r.RouterMS = sum / r.Answered
	}
	if len(normal) > 0 {
		slices.Sort(normal)
		r.Normal = normal[len(normal)/2]
	}
	if len(r.Events) > mostRows {
		slices.SortFunc(r.Events, func(x, y ReportEvent) int { return y.Seconds - x.Seconds })
		r.Events, r.Cut = r.Events[:mostRows], true
	}
	slices.SortFunc(r.Events, func(x, y ReportEvent) int { return int(max(-1, min(1, x.Start-y.Start))) })
	return r, nil
}

func pdf(pages [][]byte) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	places := []int{}
	object := func(body string, stream []byte) {
		places = append(places, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s", len(places), body)
		if stream != nil {
			b.WriteString("\nstream\n")
			b.Write(stream)
			b.WriteString("\nendstream")
		}
		b.WriteString("\nendobj\n")
	}
	object("<< /Type /Catalog /Pages 2 0 R >>", nil)
	kids := []string{}
	for i := range pages {
		kids = append(kids, fmt.Sprintf("%d 0 R", 4+i*3))
	}
	object(fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", len(pages), strings.Join(kids, " ")), nil)
	object("<< /Title (LagGo connection report) /Producer (LagGo) >>", nil)
	for i, page := range pages {
		c, err := jpeg.DecodeConfig(bytes.NewReader(page))
		if err != nil || c.Width < 100 || c.Height < 100 || c.Width > 5000 || c.Height > 5000 {
			return nil, errors.New("failed")
		}
		n := 4 + i*3
		draw := []byte("q 595.28 0 0 841.89 0 0 cm /P Do Q")
		object(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595.28 841.89] /Resources << /XObject << /P %d 0 R >> >> /Contents %d 0 R >>", n+2, n+1), nil)
		object(fmt.Sprintf("<< /Length %d >>", len(draw)), draw)
		object(fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>", c.Width, c.Height, len(page)), page)
	}
	start := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(places)+1)
	for _, at := range places {
		fmt.Fprintf(&b, "%010d 00000 n \n", at)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R /Info 3 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(places)+1, start)
	return b.Bytes(), nil
}

func (a *App) SaveReport(title, name string, images []string) (bool, error) {
	if len(images) == 0 || len(images) > 8 {
		return false, errors.New("failed")
	}
	pages := [][]byte{}
	for _, s := range images {
		if len(s) > 8<<20 {
			return false, errors.New("failed")
		}
		data, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return false, errors.New("failed")
		}
		pages = append(pages, data)
	}
	data, err := pdf(pages)
	if err != nil {
		return false, err
	}
	path, err := a.host.PickSave(title, name)
	if err != nil {
		return false, errors.New("failed")
	}
	if path == "" {
		return false, nil
	}
	if !strings.EqualFold(filepath.Ext(path), ".pdf") {
		path += ".pdf"
	}
	if os.WriteFile(path, data, 0o644) != nil {
		return false, errors.New("failed")
	}
	return true, nil
}
