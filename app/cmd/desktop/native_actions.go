//go:build darwin || windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/wojtek534/linkwy/app/cmd/internal/server"
)

type nativeActions struct {
	window *application.WebviewWindow
	server *server.Server
	app    *application.App
	mu     sync.Mutex
}

func (a *nativeActions) serve(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/desktop/window":
		switch r.URL.Query().Get("action") {
		case "minimize":
			a.window.Minimise()
		case "maximize":
			a.window.ToggleMaximise()
		case "close":
			a.window.Hide()
		default:
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	case "/desktop/open":
		target, err := url.Parse(r.URL.Query().Get("url"))
		if err != nil || target.Hostname() == "" || target.User != nil || (target.Scheme != "https" && target.Scheme != "http") || strings.ContainsAny(target.String(), "\r\n") || len(target.String()) > 8192 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if err = a.app.Browser.OpenURL(target.String()); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	case "/desktop/data":
		if err := a.app.Env.OpenFileManager(a.server.DataDir(), false); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	case "/desktop/services":
		a.mu.Lock()
		defer a.mu.Unlock()
		login, updates, err := a.preferences(r.Context(), r.URL.Query().Get("set"), r.URL.Query().Get("value"))
		if err != nil {
			http.Error(w, "The desktop setting could not be applied.", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]bool{"login": login, "updates": updates})
		return
	default:
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (a *nativeActions) preferences(ctx context.Context, key, value string) (bool, bool, error) {
	login, updates, err := a.server.DesktopPreferences(ctx)
	if err != nil || key == "" {
		return login, updates, err
	}
	if value != "true" && value != "false" {
		return false, false, errors.New("invalid switch")
	}
	enabled := value == "true"
	old := login
	switch key {
	case "login":
		if err = registerLogin(ctx, enabled); err != nil {
			return false, false, err
		}
		login = enabled
	case "updates":
		updates = enabled
	default:
		return false, false, errors.New("unknown switch")
	}
	err = a.server.SetDesktopPreferences(ctx, login, updates)
	if err != nil && key == "login" {
		err = errors.Join(err, registerLogin(context.WithoutCancel(ctx), old))
	}
	return login, updates, err
}
