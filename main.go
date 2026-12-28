package main

import (
	"context"
	"embed"
	"log/slog"
	"os"
	"path/filepath"
	"slices"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/logger"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"laggo/internal/app"
)

//go:embed all:dist
var assets embed.FS

//go:embed build/icon.ico
var trayIcon []byte

var version = "1.0.0"

func main() {
	if err := run(); err != nil {
		slog.Error("LagGo stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	base, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(base, "LagGo")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	host := &desktop{}
	replaceRunning(dir, version)
	hidden := slices.Contains(os.Args[1:], backgroundFlag)
	a := app.New(dir, version)
	if hidden {
		app.Hide(a)
	}
	host.shown = func() { app.Shown(a) }
	return wails.Run(&options.App{
		Title: "LagGo", Width: 1200, Height: 800, MinWidth: 720, MinHeight: 520,
		StartHidden:        hidden,
		BackgroundColour:   options.NewRGB(28, 49, 64),
		AssetServer:        &assetserver.Options{Assets: assets},
		LogLevelProduction: logger.ERROR,
		SingleInstanceLock: &options.SingleInstanceLock{UniqueId: "iscud.laggo", OnSecondInstanceLaunch: func(options.SecondInstanceData) { host.Show() }},
		Windows:            &windows.Options{Theme: windows.SystemDefault, CustomTheme: titleBar(), WebviewUserDataPath: filepath.Join(dir, "webview")},
		OnStartup: func(ctx context.Context) {
			host.watchReplace(dir, version)
			layer.start()
			toasts.start()
			host.start(ctx, app.Arabic(a))
			if err := app.Start(a, ctx, host, nil); err != nil {
				slog.Error("start", "error", err)
			}
		},
		OnBeforeClose: func(context.Context) bool { return host.closing(app.KeepRunning(a), app.Arabic(a)) },
		OnShutdown: func(context.Context) {
			app.Stop(a)
			layer.stop()
			toasts.stop()
			host.stop()
		},
		Bind: []any{a},
	})
}

func titleBar() *windows.ThemeSettings {
	dark, light := windows.RGB(28, 49, 64), windows.RGB(185, 223, 224)
	return &windows.ThemeSettings{
		DarkModeTitleBar: dark, DarkModeTitleBarInactive: dark, DarkModeBorder: dark, DarkModeBorderInactive: dark,
		DarkModeTitleText: windows.RGB(247, 233, 236), DarkModeTitleTextInactive: windows.RGB(165, 177, 184),
		LightModeTitleBar: light, LightModeTitleBarInactive: light, LightModeBorder: light, LightModeBorderInactive: light,
		LightModeTitleText: windows.RGB(44, 24, 38), LightModeTitleTextInactive: windows.RGB(82, 92, 96),
	}
}
