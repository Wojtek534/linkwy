//go:build darwin || windows

// Package main is the web view probe: it opens the system's web view on a plain loopback address, sets one
// cookie of each kind and prints which of them the web view sent back. Its answer decides the attributes the
// desktop app's cookies carry; it is a developer's tool and no part of Linkwy.
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	usage = "usage: webviewprobe"

	probeTimeout = 30 * time.Second // how long the web view has to load both hosts
	probeName    = "Linkwy web view probe"
	windowWidth  = 480
	windowHeight = 240
)

func main() {
	os.Exit(run(context.Background(), os.Args[1:]))
}

// run probes the web view and prints the result; it returns the program's exit code: 0 when both hosts were
// read, 1 when the web view did not load them in time or its window was closed first, 2 when it was given an
// argument.
func run(ctx context.Context, args []string) int {
	if len(args) != 0 {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	if err := probeWebView(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "webviewprobe:", err)
		return 1
	}
	return 0
}

// A result gathers what the web view showed while the window was open.
type result struct {
	lock     sync.Mutex
	readings []reading
	timedOut bool
}

// add records one host's reading and returns how many there are.
func (r *result) add(one reading) int {
	r.lock.Lock()
	defer r.lock.Unlock()
	r.readings = append(r.readings, one)
	return len(r.readings)
}

// print writes each reading and returns what kept the probe from reading both hosts, if anything did.
func (r *result) print() error {
	r.lock.Lock()
	defer r.lock.Unlock()
	for _, one := range r.readings {
		fmt.Printf("\n%s — %s\n", one.host, one.userAgent)
		for _, k := range kinds() {
			answer := "refused"
			if one.returned[k.label] {
				answer = "kept"
			}
			fmt.Printf("  %-16s %s\n", k.label, answer)
		}
	}
	switch {
	case len(r.readings) == len(hosts()):
		return nil
	case r.timedOut:
		return errors.New("the web view did not load both hosts in time")
	default:
		return errors.New("the window was closed before both hosts were read")
	}
}

// probeWebView serves the probe's pages on a free loopback port, shows them in a window and prints one
// reading for 127.0.0.1 and one for localhost. On macOS the system ends the program itself when the app
// quits, so the result is printed from inside the app's shutdown, and a failed probe ends the program there.
func probeWebView(ctx context.Context) error {
	var listen net.ListenConfig
	listener, err := listen.Listen(ctx, "tcp", net.JoinHostPort(loopback, "0"))
	if err != nil {
		return fmt.Errorf("listening on the loopback address: %w", err)
	}
	p, err := newProbe(listener.Addr())
	if err != nil {
		return errors.Join(err, listener.Close())
	}
	server := &http.Server{Handler: p.routes(), ReadHeaderTimeout: probeTimeout}
	go func() { _ = server.Serve(listener) }() // ends at the Close below; its error is that close

	// The Windows web view keeps a folder of its own; the probe's is temporary, so a run leaves nothing behind.
	profile, err := os.MkdirTemp("", "linkwy-webviewprobe-")
	if err != nil {
		return errors.Join(fmt.Errorf("making the web view's folder: %w", err), server.Close())
	}

	var (
		found  result
		once   sync.Once
		failed error
	)
	finish := func() error { // runs once: from the app's shutdown, or below where the system left the program running
		once.Do(func() {
			failed = errors.Join(found.print(), server.Close(), os.RemoveAll(profile))
		})
		return failed
	}
	app := application.New(application.Options{
		Name: probeName,
		PostShutdown: func() {
			if err := finish(); err != nil {
				fmt.Fprintln(os.Stderr, "webviewprobe:", err)
				os.Exit(1)
			}
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Windows: application.WindowsOptions{
			WebviewUserDataPath: profile,
		},
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  probeName,
		URL:    p.address(loopback, pathSet),
		Width:  windowWidth,
		Height: windowHeight,
	})

	go func() { // ends when both hosts were read, the time is up or the app quits
		timeout := time.After(probeTimeout)
		for {
			select {
			case one := <-p.readings:
				if found.add(one) == len(hosts()) {
					app.Quit()
					return
				}
			case <-timeout:
				found.lock.Lock()
				found.timedOut = true
				found.lock.Unlock()
				app.Quit()
				return
			case <-app.Context().Done():
				return
			}
		}
	}()
	return errors.Join(app.Run(), finish())
}
