package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func registerLogin(_ context.Context, enabled bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if !enabled {
		err = key.DeleteValue("Linkwy")
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return key.SetStringValue("Linkwy", `"`+exe+`"`)
}

// portOwner asks the system for a display name only; OS permission may hide it.
func portOwner(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return ""
	}
	const query = "Get-NetTCPConnection -LocalPort 8455 -State Listen | ForEach-Object { (Get-Process -Id $_.OwningProcess).ProcessName } | Select-Object -First 1"
	// #nosec G204 -- The OS supplies its own system directory; every path component and argument is fixed.
	out, _ := exec.CommandContext(ctx, filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", query).Output()
	return strings.TrimSpace(string(out))
}
