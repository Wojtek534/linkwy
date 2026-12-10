//go:build darwin || windows

package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBackupFolderPicker_BootstrapLoadsScriptOnlyForTheNativeWindow(t *testing.T) {
	p := newBackupFolderPicker()
	origin := "http://127.0.0.1:8455"
	p.origin.Store(&origin)
	handler := p.middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("Content-Security-Policy", "script-src 'nonce-page-nonce'")
		_, _ = w.Write([]byte("<html><body>Backup folder</body></html>"))
	}))
	request := func(path, method, access string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, origin+path, http.NoBody)
		r.Header.Set("Accept", "text/html")
		r.Header.Set(nativeAccessHeader, access)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	start := request(nativeStartPath, http.MethodGet, "", nil)
	assert.Contains(t, start.Body.String(), "location.hash.slice(1)")
	assert.Contains(t, start.Body.String(), "history.replaceState")
	assert.Contains(t, start.Body.String(), `type="module"`)
	assert.Equal(t, "nosniff", start.Header().Get("X-Content-Type-Options"))
	assert.Contains(t, start.Header().Get("Content-Security-Policy"), "object-src 'none'")
	assert.Contains(t, start.Header().Get("Content-Security-Policy"), "form-action 'self'")
	assert.NotEmpty(t, start.Header().Get("Permissions-Policy"))
	assert.NotContains(t, start.Body.String(), p.token)
	assert.Contains(t, p.startURL(origin), "#"+p.token)
	assert.Equal(t, http.StatusForbidden, request(nativeStartPath, http.MethodPost, "wrong", nil).Code)
	bootstrapped := request(nativeStartPath, http.MethodPost, p.token, nil)
	require.Equal(t, http.StatusNoContent, bootstrapped.Code)
	cookies := bootstrapped.Result().Cookies()
	require.Len(t, cookies, 1)
	assert.True(t, cookies[0].HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, cookies[0].SameSite)
	ordinary := request("/settings/import-export", http.MethodGet, "", nil)
	assert.NotContains(t, ordinary.Body.String(), "setupBackupFolderPicker")
	native := request("/settings/import-export", http.MethodGet, "", cookies[0])
	assert.Contains(t, native.Body.String(), `<script type="module" nonce="page-nonce">`)
	assert.Contains(t, native.Body.String(), "setupBackupFolderPicker")
	assert.Contains(t, native.Body.String(), p.token)
	// A previous process's cookie cannot activate native UI after a restart.
	stale := *cookies[0]
	stale.Value = "old-process"
	assert.NotContains(t, request("/settings/import-export", http.MethodGet, "", &stale).Body.String(), "setupBackupFolderPicker")
}

func TestBackupFolderPicker_ExportsUseNativeSaveOnlyForTheNativeWindow(t *testing.T) {
	p := newBackupFolderPicker()
	origin := "http://127.0.0.1:8455"
	p.origin.Store(&origin)
	saved := 0
	p.download = func(name string, data []byte) {
		saved++
		assert.Equal(t, "links.json", name)
		assert.Equal(t, "exported bytes", string(data))
	}
	handler := p.middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="links.json"`)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("exported bytes"))
	}))
	for _, test := range []struct {
		name   string
		access string
		status int
	}{
		{name: "ordinary browser", status: http.StatusForbidden},
		{name: "stale window", access: "old-process", status: http.StatusForbidden},
		{name: "native window", access: p.token, status: http.StatusNoContent},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, origin+"/export/links.json", http.NoBody)
			if test.access != "" {
				r.AddCookie(&http.Cookie{Name: nativeCookieName, Value: test.access})
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			assert.Equal(t, test.status, w.Code)
			if test.status == http.StatusForbidden {
				assert.Zero(t, saved)
				assert.Empty(t, w.Header().Get("Content-Disposition"))
				assert.Contains(t, w.Body.String(), "Open in browser")
			} else {
				assert.Equal(t, 1, saved)
				assert.Empty(t, w.Body.String())
			}
		})
	}
}

func TestBackupFolderPicker_CancelAndFailureKeepTheOldFolder(t *testing.T) {
	for _, test := range []struct {
		name string
		dir  string
		err  error
	}{
		{name: "cancel"},
		{name: "picker failure", err: errors.New("picker unavailable")},
		{name: "save failure", dir: "/chosen"},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newBackupFolderPicker()
			p.pick = func() (string, error) { return test.dir, test.err }
			p.save = func(context.Context, string) error {
				assert.Equal(t, "save failure", test.name)
				return errors.New("unwritable folder")
			}
			p.done = func(err error, changed bool) {
				assert.False(t, changed)
				assert.Equal(t, test.name != "cancel", err != nil)
			}
			p.busy.Store(true)
			p.choose(t.Context())
			assert.False(t, p.busy.Load())
		})
	}
}

func TestBackupFolderPicker_RequiresWindowAuthorityAndUsesOnlyTheOSPath(t *testing.T) {
	p := newBackupFolderPicker()
	p.ctx = t.Context()
	origin := "http://127.0.0.1:8455"
	p.origin.Store(&origin)
	saved := make(chan string, 1)
	p.pick = func() (string, error) { return "/picked-by-os", nil }
	p.save = func(_ context.Context, dir string) error { saved <- dir; return nil }
	finished := make(chan bool, 1)
	p.done = func(err error, changed bool) { assert.NoError(t, err); finished <- changed }
	handler := p.middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("native request reached the app router") }))
	for _, test := range []struct{ name, host, origin, token, method string }{
		{name: "ordinary browser", host: "127.0.0.1:8455", method: http.MethodPost},
		{name: "wrong token", host: "127.0.0.1:8455", token: "wrong", method: http.MethodPost},
		{name: "wrong host", host: "evil.test:8455", token: p.token, method: http.MethodPost},
		{name: "wrong origin", host: "127.0.0.1:8455", origin: "https://evil.test", token: p.token, method: http.MethodPost},
		{name: "wrong method", host: "127.0.0.1:8455", token: p.token, method: http.MethodGet},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := httptest.NewRequest(test.method, origin+backupPickerPath, http.NoBody)
			r.Host = test.host
			r.Header.Set("Origin", test.origin)
			r.Header.Set(nativeAccessHeader, test.token)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			assert.Equal(t, http.StatusForbidden, w.Code)
		})
	}
	r := httptest.NewRequest(http.MethodPost, origin+backupPickerPath+"?dir=/browser-supplied", http.NoBody)
	r.Header.Set(nativeAccessHeader, p.token)
	r.Header.Set("Origin", origin)
	r.AddCookie(&http.Cookie{Name: nativeCookieName, Value: p.token})
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	require.Equal(t, http.StatusAccepted, w.Code)
	select {
	case dir := <-saved:
		assert.Equal(t, "/picked-by-os", dir)
	case <-time.After(5 * time.Second):
		t.Fatal("picker did not save its selection")
	}
	select {
	case changed := <-finished:
		assert.True(t, changed)
	case <-time.After(5 * time.Second):
		t.Fatal("picker did not report completion")
	}
}
