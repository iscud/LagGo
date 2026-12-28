package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/windows"

	"laggo/internal/probe"
)

const (
	releases  = "https://api.github.com/repos/iscud/LagGo/releases/latest"
	filesFrom = "https://github.com/iscud/LagGo/releases/download/"
	mostSetup = 80 << 20
)

type Update struct {
	State   string `json:"state"`
	Version string `json:"version"`
	Percent int    `json:"percent"`
}

type release struct {
	version, url, sum string
	size              int64
}

var (
	numbered = regexp.MustCompile(`^v?(\d{1,4})\.(\d{1,4})\.(\d{1,4})$`)
	digest   = regexp.MustCompile(`^sha256:([0-9a-f]{64})$`)
)

func newer(a, b string) bool {
	x, y := numbered.FindStringSubmatch(a), numbered.FindStringSubmatch(b)
	if x == nil || y == nil {
		return false
	}
	for i := 1; i < 4; i++ {
		p, _ := strconv.Atoi(x[i])
		q, _ := strconv.Atoi(y[i])
		if p != q {
			return p > q
		}
	}
	return false
}

func readRelease(data []byte) (release, error) {
	var r struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Assets     []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Size   int64  `json:"size"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return release{}, err
	}
	if r.Draft || r.Prerelease || !numbered.MatchString(r.Tag) {
		return release{}, errors.New("no release")
	}
	v := strings.TrimPrefix(r.Tag, "v")
	for _, x := range r.Assets {
		m := digest.FindStringSubmatch(x.Digest)
		if x.Name == "LagGo-Setup-"+v+".exe" && x.URL == filesFrom+r.Tag+"/"+x.Name && m != nil && x.Size > 0 && x.Size <= mostSetup {
			return release{v, x.URL, m[1], x.Size}, nil
		}
	}
	return release{}, errors.New("no setup")
}

func (a *App) tell(u Update) {
	a.mu.Lock()
	a.update = u
	a.mu.Unlock()
	a.host.Emit("update", u)
}

func (a *App) Update() Update {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.update
}

func (a *App) CheckUpdate() (Update, error) {
	if !a.updating.CompareAndSwap(false, true) {
		return a.Update(), nil
	}
	defer a.updating.Store(false)
	if a.Update().State == "ready" {
		return a.Update(), nil
	}
	ctx, cancel := context.WithTimeout(a.ctx, 12*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, a.releases, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := web.Do(req)
	if err != nil {
		return a.Update(), errors.New("no_update_check")
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		a.tell(Update{State: "none"})
		return a.Update(), nil
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil || res.StatusCode != http.StatusOK {
		return a.Update(), errors.New("no_update_check")
	}
	r, err := readRelease(data)
	if err != nil || !newer(r.version, a.version) {
		a.tell(Update{State: "none"})
		return a.Update(), nil
	}
	a.mu.Lock()
	a.found = r
	first := a.toldOf != r.version
	a.toldOf = r.version
	t := a.card(nil)
	a.mu.Unlock()
	a.tell(Update{State: "found", Version: r.version})
	if first {
		t.Seconds, t.Title = 8, "LagGo "+r.version
		t.Head, t.Text = "New version", "Open LagGo to update"
		if t.RTL {
			t.Head, t.Text = "نسخة جديدة", "افتح LagGo للتحديث"
		}
		a.host.Toast(t)
	}
	return a.Update(), nil
}

func (a *App) setupPath(v string) string {
	return filepath.Join(a.dir, "updates", "LagGo-Setup-"+v+".exe")
}

func (a *App) GetUpdate() error {
	if !a.updating.CompareAndSwap(false, true) {
		return errors.New("busy")
	}
	defer a.updating.Store(false)
	a.mu.Lock()
	r, state := a.found, a.update.State
	a.mu.Unlock()
	if state == "ready" {
		return nil
	}
	if r.version == "" {
		return errors.New("failed")
	}
	if err := a.download(r); err != nil {
		a.tell(Update{State: "found", Version: r.version})
		return errors.New("update_failed")
	}
	a.tell(Update{State: "ready", Version: r.version, Percent: 100})
	return nil
}

func (a *App) download(r release) error {
	path := a.setupPath(r.version)
	if err := os.RemoveAll(filepath.Dir(path)); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.url, nil)
	if err != nil {
		return err
	}
	res, err := web.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errors.New(res.Status)
	}
	f, err := os.OpenFile(path+".part", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	sum, got, shown := sha256.New(), int64(0), -1
	buf := make([]byte, 128<<10)
	for {
		n, err := res.Body.Read(buf)
		if n > 0 {
			got += int64(n)
			if got > r.size {
				f.Close()
				return errors.New("size")
			}
			sum.Write(buf[:n])
			if _, err := f.Write(buf[:n]); err != nil {
				f.Close()
				return err
			}
			if p := int(got * 100 / r.size); p != shown {
				shown = p
				a.tell(Update{"downloading", r.version, p})
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			f.Close()
			return err
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	if got != r.size || hex.EncodeToString(sum.Sum(nil)) != r.sum {
		os.Remove(path + ".part")
		return errors.New("damaged")
	}
	return os.Rename(path+".part", path)
}

func (a *App) InstallUpdate() error {
	a.mu.Lock()
	r, state := a.found, a.update.State
	a.mu.Unlock()
	if state != "ready" {
		return errors.New("failed")
	}
	path := a.setupPath(r.version)
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return errors.New("failed")
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		a.tell(Update{State: "found", Version: r.version})
		return errors.New("update_failed")
	}
	f := os.NewFile(uintptr(h), path)
	defer f.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, f); err != nil || hex.EncodeToString(sum.Sum(nil)) != r.sum {
		a.tell(Update{State: "found", Version: r.version})
		return errors.New("update_failed")
	}
	if err := a.install(path); err != nil {
		return errors.New("update_failed")
	}
	return nil
}

func runSetup(path string) error {
	c := exec.Command(path, "/S", "/RELAUNCH")
	if err := c.Start(); err != nil {
		return err
	}
	return c.Process.Release()
}

func onScreen() bool {
	return slices.ContainsFunc(probe.Windows(), func(w probe.Window) bool { return w.PID == uint32(os.Getpid()) })
}

func (a *App) updates() {
	t := time.NewTimer(25 * time.Second)
	defer t.Stop()
	var checked time.Time
	for {
		select {
		case <-a.done:
			return
		case <-t.C:
		}
		t.Reset(time.Minute)
		a.mu.Lock()
		set, busy, u := a.set, a.live.Playing != nil, a.update
		a.mu.Unlock()
		if !set.Updates {
			continue
		}
		if u.State != "ready" && time.Since(checked) > 6*time.Hour {
			checked = time.Now()
			_, _ = a.CheckUpdate()
			u = a.Update()
		}
		if !set.AutoUpdate || busy {
			continue
		}
		if u.State == "found" && time.Since(a.tried) > time.Hour {
			a.tried = time.Now()
			_ = a.GetUpdate()
		} else if u.State == "ready" && !a.installed && !onScreen() {
			a.installed = true
			_ = a.InstallUpdate()
		}
	}
}
