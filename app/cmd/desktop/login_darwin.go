package main

import (
	"context"
	"encoding/xml"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func registerLogin(enabled bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	folder := filepath.Join(home, "Library", "LaunchAgents")
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return updateLaunchAgent(folder, exe, enabled)
}

func updateLaunchAgent(folder, exe string, enabled bool) error {
	path := filepath.Join(folder, "com.linkwy.desktop.plist")
	if !enabled {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if err := os.MkdirAll(folder, 0700); err != nil {
		return err
	}
	var value strings.Builder
	if err := xml.EscapeText(&value, []byte(exe)); err != nil {
		return err
	}
	file, err := os.CreateTemp(folder, ".linkwy-login-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.WriteString(`<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>Label</key><string>com.linkwy.desktop</string><key>ProgramArguments</key><array><string>` + value.String() + `</string></array><key>RunAtLoad</key><true/></dict></plist>`)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

// portOwner asks lsof for the name of the listener visible to the current user.
func portOwner(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, "/usr/sbin/lsof", "-nP", "-iTCP:8455", "-sTCP:LISTEN", "-Fc").Output()
	for line := range strings.SplitSeq(string(out), "\n") {
		if name, ok := strings.CutPrefix(line, "c"); ok {
			return name
		}
	}
	return ""
}
