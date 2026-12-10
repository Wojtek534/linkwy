//go:build darwin || windows

// Package main is the desktop app: Linkwy's own server, a window on the system's web view that shows it, and
// a tray icon that keeps it answering while the window is closed.
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/wojtek534/linkwy/app/cmd/internal/server"
	"github.com/wojtek534/linkwy/app/config"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
)

// version is the build's version: a release build sets it through the linker, any other build keeps "dev".
var version = "dev"

const (
	appName        = "Linkwy"
	appDescription = "Your links and notes, organized."

	// The window opens at the width the screens are drawn for, and narrows to a phone's.
	windowWidth     = 1280
	windowHeight    = 800
	windowMinWidth  = 360
	windowMinHeight = 480

	// webViewDir is the folder, in Linkwy's data folder, where the Windows web view keeps its own files.
	webViewDir = "webview"
)

func main() {
	os.Exit(run(context.Background()))
}

// run starts the server, shows the window until Quit, then stops the server; it returns the program's exit
// code: 0 when it went well, 1 when the app could not start or stopped on an error. On macOS the system ends
// the program itself at Quit, with 0, so nothing after the window is certain to run: the server is stopped
// from inside the app's own shutdown.
func run(ctx context.Context) int {
	// The desktop app is the desktop edition, whatever the environment says.
	if err := os.Setenv("LW_EDITION", string(domain.EditionDesktop)); err != nil {
		fmt.Fprintln(os.Stderr, "linkwy:", err)
		return 1
	}
	if err := os.Setenv("LW_HTTP_PORT", "8455"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	dir, err := cfg.DataDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	var s *server.Server
	code := 0
	var once sync.Once
	stop := func() { // runs once: from the app's shutdown, or below where the system left the program running
		once.Do(func() {
			if s == nil {
				return
			}
			if err := s.Stop(ctx); err != nil {
				fmt.Fprintln(os.Stderr, "linkwy:", err)
				code = 1
			}
		})
	}
	app := application.New(application.Options{
		Name:         appName,
		Description:  appDescription,
		Logger:       logx.With("part", "window"),
		PostShutdown: stop,
		SingleInstance: &application.SingleInstanceOptions{UniqueID: "com.linkwy.desktop", OnSecondInstanceLaunch: func(application.SecondInstanceData) {
			if w, ok := application.Get().Window.GetByName("main"); ok {
				w.UnMinimise()
				w.Show()
				w.Focus()
			}
		}},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: true,
			WebviewUserDataPath:           filepath.Join(dir, webViewDir),
		},
	})

	picker := newBackupFolderPicker()
	s, err = server.Start(ctx, version, picker.middleware)
	if err != nil {
		var socket *net.OpError
		if errors.As(err, &socket) && socket.Op == "listen" {
			detail := "Port 8455 is already in use."
			if owner := portOwner(ctx); owner != "" {
				detail += " It is held by " + owner + "."
			}
			fmt.Fprintln(os.Stderr, detail)
			app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
				dialog := app.Dialog.Error().SetTitle("Linkwy could not start").SetMessage(detail)
				dialog.AddButton("Quit").OnClick(app.Quit)
				dialog.Show()
			})
			_ = app.Run()
			return 1
		}
		fmt.Fprintln(os.Stderr, "linkwy:", err)
		return 1
	}
	if runtime.GOOS == "darwin" {
		// A bundled launch repairs a previously enabled item's old executable path after a move or upgrade.
		enabled, _, readErr := s.DesktopPreferences(ctx)
		if readErr != nil {
			logx.Warn("could not read Start at login", logx.Err(readErr))
		} else if enabled {
			if err := registerLogin(ctx, true); err != nil {
				logx.Warn("could not refresh Start at login", logx.Err(err))
			}
		}
	}
	if err := show(app.Context(), app, s, picker); err != nil { //nolint:contextcheck // Tray jobs belong to the Wails application and stop when it quits.
		fmt.Fprintln(os.Stderr, "linkwy:", err)
		code = 1
	}
	stop()
	return code
}

func show(appCtx context.Context, app *application.App, s *server.Server, picker *backupFolderPicker) error {
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      "main",
		Frameless: runtime.GOOS == "windows",
		Mac:       application.MacWindow{TitleBar: application.MacTitleBarHidden, InvisibleTitleBarHeight: 32},
		Windows:   application.WindowsWindow{NonClientRegionSupport: true},
		Title:     appName,
		URL:       picker.startURL(s.URL()),
		Width:     windowWidth,
		Height:    windowHeight,
		MinWidth:  windowMinWidth,
		MinHeight: windowMinHeight,
	})
	picker.bind(s, window)
	// Closing the window hides it: the server goes on answering the browser extension until Quit.
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		window.Hide()
		event.Cancel()
	})
	open := func() {
		window.UnMinimise()
		window.Show()
		window.Focus()
	}

	menu := app.NewMenu()
	menu.Add("Open").OnClick(func(*application.Context) { open() })
	menu.Add("Open in browser").OnClick(func(*application.Context) {
		if err := app.Browser.OpenURL(picker.browserURL(s.URL())); err != nil {
			app.Dialog.Error().SetMessage("The default browser could not open.").Show()
		}
	})
	report := func(err error) {
		if err != nil {
			app.Dialog.Error().SetTitle("Linkwy").SetMessage(err.Error()).Show()
		}
	}
	var jobs sync.WaitGroup
	var accepting sync.Mutex
	shuttingDown := false
	app.OnShutdown(func() {
		accepting.Lock()
		shuttingDown = true
		accepting.Unlock()
		jobs.Wait()
	})
	menu.Add("Back up now").OnClick(func(*application.Context) {
		accepting.Lock()
		defer accepting.Unlock()
		if shuttingDown {
			return
		}
		jobs.Go(func() {
			err := s.BackUpNow(appCtx)
			if err != nil && appCtx.Err() == nil {
				logx.Error("tray backup failed", logx.Err(err))
			}
		})
	})
	menu.Add("Open data folder").OnClick(func(*application.Context) { report(app.Env.OpenFileManager(s.DataDir(), false)) })
	menu.Add("Open daily log").OnClick(func(*application.Context) {
		report(app.Browser.OpenFile(filepath.Join(s.DataDir(), "logs", "linkwy-"+time.Now().Format(time.DateOnly)+".log")))
	})
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) { app.Quit() })
	tray := app.SystemTray.New()
	if runtime.GOOS == "darwin" {
		tray.SetTemplateIcon(trayMacTemplate)
	} else {
		tray.SetIcon(trayWindowsLight).SetDarkModeIcon(trayWindowsDark)
	}
	tray.SetTooltip(appName)
	tray.SetMenu(menu)

	// A click on the Dock's icon opens the window again.
	app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) {
		open()
	})

	// A server that stops answering leaves the window nothing to show, so the app says why and quits.
	go func() { // ends when the server fails or the app quits
		select {
		case err := <-s.Failed():
			logx.Error("the server stopped answering, so the app quits", logx.Err(err))
			app.Quit()
		case <-app.Context().Done():
		}
	}()
	releaseCtx, cancel := context.WithCancel(appCtx)
	done := make(chan struct{})
	go func() { defer close(done); watchReleases(releaseCtx, s, app) }()
	app.OnShutdown(func() { cancel(); <-done })
	defer cancel()
	return app.Run()
}
