package main

import (
	"context"
	"log/slog"
	"os"
	goruntime "runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"fyne.io/systray"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows/registry"
)

const (
	backgroundFlag = "--background"
	runKey         = `Software\Microsoft\Windows\CurrentVersion\Run`
	runName        = "LagGo"
)

type desktop struct {
	ctx      context.Context
	shown    func()
	playing  sync.Mutex
	sound    []byte
	notifies bool
	counter  atomic.Int64
	quitting atomic.Bool
	told     atomic.Bool
	tray     atomic.Bool
	keys     sync.Mutex
	thread   uint32
	released chan struct{}
}

func (d *desktop) start(ctx context.Context, ar bool) {
	d.ctx = ctx
	go func() {
		goruntime.LockOSThread()
		systray.Run(func() { d.menu(ar) }, nil)
	}()
	if err := runtime.InitializeNotifications(ctx); err != nil {
		slog.Warn("notifications unavailable", "error", err)
		return
	}
	d.notifies = true
	runtime.OnNotificationResponse(ctx, func(runtime.NotificationResult) { d.Show() })
}

func (d *desktop) menu(ar bool) {
	show, quit := "Open LagGo", "Quit"
	if ar {
		show, quit = "فتح LagGo", "إنهاء"
	}
	systray.SetIcon(trayIcon)
	systray.SetTooltip("LagGo")
	systray.SetOnTapped(d.Show)
	open, end := systray.AddMenuItem(show, ""), systray.AddMenuItem(quit, "")
	d.tray.Store(true)
	go func() {
		for {
			select {
			case <-open.ClickedCh:
				d.Show()
			case <-end.ClickedCh:
				d.Quit()
				return
			}
		}
	}()
}

func (d *desktop) stop() {
	if d.tray.Load() {
		systray.Quit()
	}
	if d.notifies {
		runtime.CleanupNotifications(d.ctx)
	}
}

func (d *desktop) closing(keep, ar bool) bool {
	if d.quitting.Load() || !keep || !d.tray.Load() {
		return false
	}
	runtime.WindowHide(d.ctx)
	if !d.told.Swap(true) {
		text := "Still watching your connection. Open it from the icon beside the clock."
		if ar {
			text = "ما زال يراقب اتصالك. افتحه من الأيقونة بجانب الساعة."
		}
		d.Notify("LagGo", text)
	}
	return true
}

func (d *desktop) Quit() {
	d.quitting.Store(true)
	runtime.Quit(d.ctx)
}

func (d *desktop) Emit(event string, data any) { runtime.EventsEmit(d.ctx, event, data) }

func (d *desktop) PickSave(title, name string) (string, error) {
	kind := runtime.FileFilter{DisplayName: "PNG", Pattern: "*.png"}
	if strings.HasSuffix(name, ".pdf") {
		kind = runtime.FileFilter{DisplayName: "PDF", Pattern: "*.pdf"}
	}
	return runtime.SaveFileDialog(d.ctx, runtime.SaveDialogOptions{Title: title, DefaultFilename: name, Filters: []runtime.FileFilter{kind}})
}

func (d *desktop) Show() {
	if d.ctx == nil {
		return
	}
	runtime.WindowUnminimise(d.ctx)
	runtime.WindowShow(d.ctx)
	if d.shown != nil {
		d.shown()
	}
}

func (d *desktop) Notify(title, body string) {
	if !d.notifies {
		return
	}
	id := "laggo-" + strconv.FormatInt(d.counter.Add(1), 10)
	if err := runtime.SendNotification(d.ctx, runtime.NotificationOptions{ID: id, Title: title, Body: body}); err != nil {
		slog.Warn("notification failed", "error", err)
	}
}

func (d *desktop) Autostart() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(runName)
	return err == nil
}

func (d *desktop) SetAutostart(on bool) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		return k.DeleteValue(runName)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return k.SetStringValue(runName, `"`+exe+`" `+backgroundFlag)
}
