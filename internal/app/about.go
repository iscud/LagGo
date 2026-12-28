package app

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"path/filepath"

	"laggo/internal/probe"
)

func (a *App) Device() probe.Device {
	d := probe.ReadDevice()
	if link, err := probe.Route(anchors[0]); err == nil {
		d.Link, d.Mbps = link.Kind, int(link.Speed/1_000_000)
	}
	return d
}

//go:embed intro.wav
var introWave []byte

func louder(wave []byte, volume int) []byte {
	out := append([]byte{}, wave...)
	for i := 44; i+1 < len(out); i += 2 {
		v := int(int16(binary.LittleEndian.Uint16(out[i:]))) * volume / 60
		binary.LittleEndian.PutUint16(out[i:], uint16(int16(max(-32768, min(32767, v)))))
	}
	return out
}

func (a *App) IntroSound(on bool) {
	a.mu.Lock()
	allowed, volume, host := a.set.Taps, a.set.Volume, a.host
	a.mu.Unlock()
	if host == nil {
		return
	}
	if !on {
		host.Play(nil)
	} else if allowed {
		host.Play(louder(introWave, volume))
	}
}

func (a *App) OpenData() error {
	if a.host.Open(filepath.Clean(a.dir)) != nil {
		return errors.New("failed")
	}
	return nil
}

func Hide(a *App) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.away = true
}

func Shown(a *App) {
	a.mu.Lock()
	was, host := a.away, a.host
	a.away = false
	a.mu.Unlock()
	if was && host != nil {
		host.Emit("shown", nil)
	}
}
