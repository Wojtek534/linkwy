//go:build darwin || windows

package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed" // embeds the window-only picker script, never served to a browser
	"fmt"
	"net/http"
	"net/url"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/wojtek534/linkwy/app/cmd/internal/server"
	"github.com/wojtek534/linkwy/app/pkg/logx"
)

const backupPickerPath = "/desktop/backup-folder"
const nativeAccessHeader = "X-Linkwy-Native"
const nativeStartPath = "/desktop/start"
const nativeCookieName = "linkwy-native-window"

//go:embed backup-folder.js
var backupFolderScript string

// backupFolderPicker accepts no path from a page: only the OS picker supplies the stored path.
type backupFolderPicker struct {
	token  string
	origin atomic.Pointer[string]
	ctx    context.Context
	busy   atomic.Bool
	pick   func() (string, error)
	save   func(context.Context, string) error
	done   func(error, bool)
}

func newBackupFolderPicker() *backupFolderPicker {
	return &backupFolderPicker{token: rand.Text()}
}

func (p *backupFolderPicker) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != backupPickerPath && r.URL.Path != nativeStartPath {
			cookie, err := r.Cookie(nativeCookieName)
			origin := p.origin.Load()
			if err == nil && origin != nil && p.authorized(cookie.Value) {
				server.DesktopScript(p.script(*origin), next).ServeHTTP(w, r)
			} else {
				next.ServeHTTP(w, r)
			}
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		address := p.origin.Load()
		if address == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		origin, err := url.Parse(*address)
		if err != nil || r.Host != origin.Host ||
			(r.Header.Get("Origin") != "" && r.Header.Get("Origin") != origin.String()) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.URL.Path == nativeStartPath && r.Method == http.MethodGet {
			p.bootstrap(w)
			return
		}
		if r.Method != http.MethodPost || !p.authorized(r.Header.Get(nativeAccessHeader)) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.URL.Path == nativeStartPath {
			// #nosec G124 -- Desktop cookies use plain HTTP on the exact loopback host, as the app's other desktop cookies do.
			http.SetCookie(w, &http.Cookie{Name: nativeCookieName, Value: p.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if !p.busy.CompareAndSwap(false, true) {
			w.WriteHeader(http.StatusConflict)
			return
		}
		// The dialog may remain open longer than the HTTP deadline. Its own operation owns completion.
		go p.choose(p.ctx) //nolint:contextcheck // The dialog belongs to the application, not the completed HTTP request.
		w.WriteHeader(http.StatusAccepted)
	})
}

func (p *backupFolderPicker) authorized(value string) bool {
	return subtle.ConstantTimeCompare([]byte(value), []byte(p.token)) == 1
}

// bootstrap exchanges the window's fragment capability for an HttpOnly process cookie. The fragment is
// never sent in HTTP requests or referrers; it is removed before the page asks for its native cookie.
func (p *backupFolderPicker) bootstrap(w http.ResponseWriter) {
	nonce := rand.Text()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+nonce+"'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
	page := `<!doctype html><html><head><title>Linkwy</title></head><body><script nonce="` + nonce + `">
(() => {
  const access = location.hash.slice(1);
  history.replaceState(null, "", "/desktop/start");
  if (!access) { document.body.textContent = "Open Linkwy from the desktop app."; return; }
  fetch("/desktop/start", {method: "POST", headers: {"X-Linkwy-Native": access}, credentials: "same-origin", redirect: "error"})
    .then(response => { if (!response.ok) throw new Error("Desktop startup failed"); location.replace("/"); })
    .catch(() => { document.body.textContent = "Linkwy could not open. Quit and restart the desktop app."; });
})();
</script></body></html>`
	// A disconnected web view has no further error channel.
	_, _ = w.Write([]byte(page))
}

func (p *backupFolderPicker) startURL(origin string) string {
	return origin + nativeStartPath + "#" + p.token
}

func (p *backupFolderPicker) choose(ctx context.Context) {
	defer p.busy.Store(false)
	dir, err := p.pick()
	changed := false
	if err == nil && dir != "" {
		err = p.save(ctx, dir)
		changed = err == nil
	}
	p.done(err, changed)
}

func (p *backupFolderPicker) bind(s *server.Server, window *application.WebviewWindow) {
	p.ctx = application.Get().Context()
	p.pick = func() (string, error) {
		return application.Get().Dialog.OpenFile().AttachToWindow(window).SetTitle("Choose backup folder").
			SetButtonText("Choose folder").CanChooseDirectories(true).CanChooseFiles(false).
			CanCreateDirectories(true).PromptForSingleSelection()
	}
	p.save = s.SetBackupFolder
	p.done = func(err error, changed bool) {
		if err != nil {
			logx.Error("the backup folder could not be saved", logx.Err(err))
			application.Get().Dialog.Error().SetTitle("Backup folder could not be saved").
				SetMessage("Choose an existing, writable folder outside Linkwy's data folder. Your previous backup folder has been kept.").Show()
		}
		if changed {
			window.Reload()
		}
	}
	// Publish the handler only after all callbacks are ready.
	origin := s.URL()
	p.origin.Store(&origin)
}

func (p *backupFolderPicker) script(origin string) string {
	return backupFolderScript + fmt.Sprintf("\nsetupBackupFolderPicker(%q, %q);", origin, p.token)
}
