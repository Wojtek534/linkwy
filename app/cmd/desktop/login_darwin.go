package main

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const desktopBundleID = "com.linkwy.desktop"

func registerLogin(ctx context.Context, enabled bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	folder := filepath.Join(home, "Library", "LaunchAgents")
	if !enabled {
		return updateLaunchAgent(ctx, folder, "", "", false)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	data := os.Getenv("LW_DATA_DIR")
	if data != "" {
		data, err = filepath.Abs(data)
		if err != nil {
			return err
		}
	}
	return updateLaunchAgent(ctx, folder, exe, data, true)
}

// Require the executable of the named app before recording an address for the next login.
// App Translocation and go run both supply temporary addresses.
func checkLoginBundle(ctx context.Context, exe string) error {
	macOS := filepath.Dir(exe)
	contents := filepath.Dir(macOS)
	if !filepath.IsAbs(exe) || filepath.Base(exe) != "Linkwy" || filepath.Base(macOS) != "MacOS" || filepath.Base(contents) != "Contents" ||
		filepath.Ext(filepath.Dir(contents)) != ".app" || strings.Contains(exe, "/AppTranslocation/") {
		return errors.New("open Linkwy.app from a permanent folder to set Start at login")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	// #nosec G204 -- System plutil reads one metadata key from the running executable's own bundle.
	out, err := exec.CommandContext(ctx, "/usr/bin/plutil", "-extract", "CFBundleIdentifier", "raw", "-o", "-", filepath.Join(contents, "Info.plist")).Output()
	if err != nil || strings.TrimSpace(string(out)) != desktopBundleID {
		return errors.New("the running app does not have Linkwy's bundle identifier")
	}
	return nil
}

// Install or refresh the registration atomically. An app opened against a development
// library must open that same library when launchd starts its executable at login.
func updateLaunchAgent(ctx context.Context, folder, exe, data string, enabled bool) error {
	path := filepath.Join(folder, desktopBundleID+".plist")
	if !enabled {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if err := checkLoginBundle(ctx, exe); err != nil {
		return err
	}
	var plist bytes.Buffer
	plist.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>` + desktopBundleID + `</string>
<key>AssociatedBundleIdentifiers</key><array><string>` + desktopBundleID + `</string></array>
<key>ProgramArguments</key><array><string>`)
	if err := xml.EscapeText(&plist, []byte(exe)); err != nil {
		return err
	}
	plist.WriteString(`</string></array>
<key>RunAtLoad</key><true/>
`)
	if data != "" {
		plist.WriteString(`<key>EnvironmentVariables</key><dict><key>LW_DATA_DIR</key><string>`)
		if err := xml.EscapeText(&plist, []byte(data)); err != nil {
			return err
		}
		plist.WriteString("</string></dict>\n")
	}
	plist.WriteString("</dict></plist>\n")
	if err := os.MkdirAll(folder, 0700); err != nil {
		return err
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return err
	}
	defer root.Close()
	existing, err := root.ReadFile(desktopBundleID + ".plist")
	if err == nil && bytes.Equal(existing, plist.Bytes()) {
		return nil
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	file, err := os.CreateTemp(folder, ".linkwy-login-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(plist.Bytes())
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return root.Rename(filepath.Base(file.Name()), desktopBundleID+".plist")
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
