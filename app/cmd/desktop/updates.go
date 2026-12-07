//go:build darwin || windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/mod/semver"

	"github.com/wojtek534/linkwy/app/cmd/internal/server"
)

const releaseAPI = "https://api.github.com/repos/Wojtek534/linkwy/releases/latest"
const releasePage = "https://github.com/Wojtek534/linkwy/releases/latest"

func newerRelease(ctx context.Context, client *http.Client, current string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releaseAPI, nil)
	if err != nil {
		return false, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, errors.New("release check unavailable")
	}
	var release struct {
		Tag string `json:"tag_name"`
	}
	const maxReleaseBytes = 1 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxReleaseBytes+1))
	if err != nil || len(body) > maxReleaseBytes {
		return false, errors.New("release response could not be read")
	}
	if err = json.Unmarshal(body, &release); err != nil {
		return false, err
	}
	if !semver.IsValid(release.Tag) {
		return false, errors.New("invalid release")
	}
	if !semver.IsValid(current) {
		current = "v" + current
	}
	return semver.IsValid(current) && semver.Compare(release.Tag, current) > 0, nil
}

func watchReleases(ctx context.Context, s *server.Server, app *application.App) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	stamp := filepath.Join(s.DataDir(), "release-check")
	client := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for {
		if info, err := os.Stat(stamp); os.IsNotExist(err) || (err == nil && time.Since(info.ModTime()) >= 24*time.Hour) {
			_, enabled, err := s.DesktopPreferences(ctx)
			if err == nil && enabled && os.WriteFile(stamp, []byte(time.Now().UTC().Format(time.RFC3339)), 0600) == nil {
				newer, err := newerRelease(ctx, client, version)
				if err == nil && newer {
					dialog := app.Dialog.Question().SetTitle("Linkwy update available").SetMessage("A newer Linkwy release is available on GitHub.")
					dialog.AddButton("Open release").OnClick(func() { _ = app.Browser.OpenURL(releasePage) })
					dialog.AddButton("Later")
					application.InvokeAsync(func() {
						if ctx.Err() == nil {
							dialog.Show()
						}
					})
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
