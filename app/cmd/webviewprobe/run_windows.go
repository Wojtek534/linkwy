package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"

	"golang.org/x/sys/windows"
)

const probeProfileEnv = "LINKWY_WEBVIEWPROBE_PROFILE"

// WebView2 can hold its profile open until the host process exits. The parent
// owns the temporary directory and removes it after the window process ends.
func runPlatformProbe(ctx context.Context) error {
	if profile := os.Getenv(probeProfileEnv); profile != "" {
		return probeWebView(ctx, profile)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	profile, err := os.MkdirTemp("", "linkwy-webviewprobe-")
	if err != nil {
		return fmt.Errorf("creating the temporary WebView2 profile: %w", err)
	}
	child := exec.CommandContext(ctx, exe) // #nosec G204 -- The executable is the running probe itself.
	child.Env = append(os.Environ(), probeProfileEnv+"="+profile)
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	runErr := child.Run()
	return errors.Join(runErr, removeProbeProfile(profile))
}

func removeProbeProfile(profile string) error {
	deadline := time.Now().Add(10 * time.Second)
	for {
		err := os.RemoveAll(profile)
		if !errors.Is(err, windows.ERROR_SHARING_VIOLATION) && !errors.Is(err, windows.ERROR_DIR_NOT_EMPTY) {
			return err
		}
		if !time.Now().Before(deadline) {
			return fmt.Errorf("removing the temporary WebView2 profile: %w", err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
