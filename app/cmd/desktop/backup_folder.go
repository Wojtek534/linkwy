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
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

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

//go:embed native-start.js
var nativeStartScript string

// backupFolderPicker accepts no path from a page: only the OS picker supplies the stored path.
type backupFolderPicker struct {
	actions      *nativeActions
	browserToken string
	grantMu      sync.Mutex
	grant        string
	expires      time.Time
	token        string
	origin       atomic.Pointer[string]
	ctx          context.Context
	busy         atomic.Bool
	pick         func() (string, error)
	save         func(context.Context, string) error
	done         func(error, bool)
	download     func(string, []byte)
}

func newBackupFolderPicker() *backupFolderPicker {
	return &backupFolderPicker{token: rand.Text(), browserToken: rand.Text(), download: queueDownload}
}

func (p *backupFolderPicker) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		address := p.origin.Load()
		if address == nil {
			http.Error(w, "Starting Linkwy", http.StatusServiceUnavailable)
			return
		}
		origin, err := url.Parse(*address)
		if err != nil || (r.Host != origin.Host && r.Host != "localhost:"+origin.Port()) {
			refused(r, "another host")
			http.Error(w, "Unknown host", http.StatusForbidden)
			return
		}
		if r.URL.Path == "/desktop/browser" {
			p.browserGrant(w, r, origin)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/desktop/") {
			cookie, err := r.Cookie(nativeCookieName)
			origin := p.origin.Load()
			if err == nil && origin != nil && p.authorized(cookie.Value) {
				native := server.DesktopScript(p.script(*origin), next)
				server.DesktopDownloads(p.download)(native).ServeHTTP(w, r)
			} else if strings.HasPrefix(r.URL.Path, "/api/v1/") || p.browserAllowed(r) {
				next.ServeHTTP(w, r)
			} else {
				refused(r, "no window or browser grant")
				w.Header().Set("Cache-Control", "no-store")
				http.Error(w, "Choose Open in browser from the Linkwy tray menu.", http.StatusForbidden)
			}
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "accelerometer=(), camera=(), geolocation=(), gyroscope=(), magnetometer=(), microphone=(), payment=(), usb=()")
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; base-uri 'none'; frame-ancestors 'none'; object-src 'none'; form-action 'self'")
		if r.Host != origin.Host ||
			(r.Header.Get("Origin") != "" && r.Header.Get("Origin") != origin.String()) {
			refused(r, "another host or origin")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.URL.Path == nativeStartPath && r.Method == http.MethodGet {
			p.bootstrapScript(w, nativeStartScript)
			return
		}
		if r.Method != http.MethodPost || !p.authorized(r.Header.Get(nativeAccessHeader)) {
			refused(r, "no window authority")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.URL.Path == nativeStartPath {
			// #nosec G124 -- Desktop cookies use plain HTTP on the exact loopback host, as the app's other desktop cookies do.
			http.SetCookie(w, &http.Cookie{Name: nativeCookieName, Value: p.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
			w.WriteHeader(http.StatusNoContent)
			return
		}
		cookie, cookieErr := r.Cookie(nativeCookieName)
		if cookieErr != nil || !p.authorized(cookie.Value) || r.Header.Get("Origin") != origin.String() {
			refused(r, "no window cookie or origin")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.URL.Path != backupPickerPath {
			if p.actions == nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			p.actions.serve(w, r)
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

// refused records a refused desktop request: what was refused and from where, never the token it carried (SY63,
// SY64). The path is written as a field, the query not at all.
func refused(r *http.Request, reason string) {
	logx.Warn("a desktop request was refused", "reason", reason, "method", r.Method, "path", r.URL.Path, "host", r.Host, "remote_ip", r.RemoteAddr)
}

func (p *backupFolderPicker) authorized(value string) bool {
	return subtle.ConstantTimeCompare([]byte(value), []byte(p.token)) == 1
}

// bootstrap exchanges the window's fragment capability for an HttpOnly process cookie. The fragment is
// never sent in HTTP requests or referrers; it is removed before the page asks for its native cookie.
func (p *backupFolderPicker) bootstrapScript(w http.ResponseWriter, script string) {
	nonce := rand.Text()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+nonce+"'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; object-src 'none'; form-action 'self'")
	page := `<!doctype html><html><head><title>Linkwy</title></head><body><script type="module" nonce="` + nonce + `">` + script + "</script></body></html>"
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
	p.actions = &nativeActions{app: application.Get(), server: s, window: window}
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
	return backupFolderScript + fmt.Sprintf("\nsetupBackupFolderPicker(%q, %q,%q);", origin, p.token, runtime.GOOS)
}

func (p *backupFolderPicker) browserURL(origin string) string {
	p.grantMu.Lock()
	defer p.grantMu.Unlock()
	p.grant = rand.Text()
	p.expires = time.Now().Add(time.Minute)
	return origin + "/desktop/browser#" + p.grant
}

func (p *backupFolderPicker) browserAllowed(r *http.Request) bool {
	cookie, err := r.Cookie("linkwy-browser")
	return err == nil && subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(p.browserToken)) == 1
}

func (p *backupFolderPicker) browserGrant(w http.ResponseWriter, r *http.Request, origin *url.URL) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Host != origin.Host {
		refused(r, "another host")
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if r.Method == http.MethodGet {
		p.bootstrapScript(w, strings.ReplaceAll(nativeStartScript, nativeStartPath, "/desktop/browser"))
		return
	}
	if r.Method != http.MethodPost || r.Header.Get("Origin") != origin.String() {
		refused(r, "another origin")
		w.WriteHeader(http.StatusForbidden)
		return
	}
	p.grantMu.Lock()
	defer p.grantMu.Unlock()
	if p.grant == "" || !time.Now().Before(p.expires) || subtle.ConstantTimeCompare([]byte(r.Header.Get(nativeAccessHeader)), []byte(p.grant)) != 1 {
		refused(r, "a browser grant spent, expired or unknown")
		w.WriteHeader(http.StatusForbidden)
		return
	}
	p.grant = ""
	logx.Info("a browser was let in from the tray", "remote_ip", r.RemoteAddr)
	// #nosec G124 -- Exact loopback HTTP uses a host-only session cookie.
	http.SetCookie(w, &http.Cookie{Name: "linkwy-browser", Value: p.browserToken, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
	w.WriteHeader(http.StatusNoContent)
}
