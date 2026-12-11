//go:build darwin || windows

package main

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/logx"
)

func TestTrayGrant(t *testing.T) {
	p := newBackupFolderPicker()
	origin := "http://127.0.0.1:8455"
	p.origin.Store(&origin)
	h := p.middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	request := func(path, host, method, token string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, origin+path, nil)
		r.Host = host
		r.Header.Set("Origin", origin)
		r.Header.Set(nativeAccessHeader, token)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	const host = "127.0.0.1:8455"
	for _, path := range []string{"/", "/desktop/start", "/desktop/browser", "/api/v1/me"} {
		require.Equal(t, 403, request(path, "other.test:8455", "GET", "", nil).Code)
	}
	require.Equal(t, 403, request("/", host, "GET", "", nil).Code)
	_, grant, _ := strings.Cut(p.browserURL(origin), "#")
	bootstrap := request("/desktop/browser", host, "GET", "", nil)
	require.NotContains(t, bootstrap.Body.String(), grant)
	require.Equal(t, "no-referrer", bootstrap.Header().Get("Referrer-Policy"))
	var successes atomic.Int32
	cookies := make(chan *http.Cookie, 16)
	var group sync.WaitGroup
	for range 16 {
		group.Go(func() {
			result := request("/desktop/browser", host, "POST", grant, nil)
			if result.Code == 204 {
				successes.Add(1)
				cookies <- result.Result().Cookies()[0]
			}
		})
	}
	group.Wait()
	require.EqualValues(t, 1, successes.Load())
	cookie := <-cookies
	require.True(t, cookie.HttpOnly)
	require.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
	require.Equal(t, 200, request("/", host, "GET", "", cookie).Code)
	require.Equal(t, 403, request(backupPickerPath, host, "POST", cookie.Value, cookie).Code)
	_, grant, _ = strings.Cut(p.browserURL(origin), "#")
	p.expires = time.Now().Add(-time.Second)
	require.Equal(t, 403, request("/desktop/browser", host, "POST", grant, nil).Code)
}

// Table 8 case 6: a restart ends every grant and cookie of the process before it; each native operation asks for
// the window's token, its cookie and its origin; and every refusal leaves a line that names no token.
func TestDesktopAccessAcrossRestartAndNativePaths(t *testing.T) {
	var log bytes.Buffer
	logx.Init(&log, logx.FormatJSON, slog.LevelInfo)
	t.Cleanup(func() { logx.Init(io.Discard, logx.FormatJSON, slog.LevelInfo) })
	const origin = "http://127.0.0.1:8455"
	const host = "127.0.0.1:8455"
	start := func() (*backupFolderPicker, http.Handler) {
		p := newBackupFolderPicker()
		address := origin
		p.origin.Store(&address)
		return p, p.middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	}
	send := func(h http.Handler, method, path, token, from string, cookies ...*http.Cookie) int {
		r := httptest.NewRequest(method, origin+path, nil)
		r.Host = host
		if from != "" {
			r.Header.Set("Origin", from)
		}
		if token != "" {
			r.Header.Set(nativeAccessHeader, token)
		}
		for _, cookie := range cookies {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}

	// The process before the restart: a window cookie and a browser cookie, both good.
	before, oldHandler := start()
	window := &http.Cookie{Name: nativeCookieName, Value: before.token}
	_, grant, _ := strings.Cut(before.browserURL(origin), "#")
	r := httptest.NewRequest(http.MethodPost, origin+"/desktop/browser", nil)
	r.Host, r.Header = host, http.Header{"Origin": {origin}, nativeAccessHeader: {grant}}
	w := httptest.NewRecorder()
	oldHandler.ServeHTTP(w, r)
	require.Equal(t, http.StatusNoContent, w.Code)
	browser := w.Result().Cookies()[0]
	require.Equal(t, http.StatusOK, send(oldHandler, http.MethodGet, "/", "", "", browser))
	require.Equal(t, http.StatusOK, send(oldHandler, http.MethodGet, "/", "", "", window))
	_, unspent, _ := strings.Cut(before.browserURL(origin), "#")

	// After the restart nothing of the process before opens anything.
	after, handler := start()
	require.Equal(t, http.StatusForbidden, send(handler, http.MethodGet, "/", "", "", browser), "the old browser cookie")
	require.Equal(t, http.StatusForbidden, send(handler, http.MethodGet, "/", "", "", window), "the old window cookie")
	require.Equal(t, http.StatusForbidden, send(handler, http.MethodPost, "/desktop/browser", unspent, origin), "a grant made before the restart")
	require.Equal(t, http.StatusForbidden, send(handler, http.MethodPost, "/desktop/window?action=close", before.token, origin, window), "the old window token")

	// Every native path refuses each missing proof; with all three it reaches its action (none bound here: 404).
	good := &http.Cookie{Name: nativeCookieName, Value: after.token}
	pageCookie := &http.Cookie{Name: "linkwy-browser", Value: after.browserToken}
	for _, path := range []string{"/desktop/window?action=close", "/desktop/open?url=https://example.org", "/desktop/data", "/desktop/services?set=login&value=true", backupPickerPath} {
		require.Equal(t, http.StatusForbidden, send(handler, http.MethodGet, path, after.token, origin, good), "%s by GET", path)
		require.Equal(t, http.StatusForbidden, send(handler, http.MethodPost, path, "", origin, good), "%s without the token", path)
		require.Equal(t, http.StatusForbidden, send(handler, http.MethodPost, path, after.token, origin), "%s without the cookie", path)
		require.Equal(t, http.StatusForbidden, send(handler, http.MethodPost, path, after.token, "http://evil.test", good), "%s from another origin", path)
		require.Equal(t, http.StatusForbidden, send(handler, http.MethodPost, path, after.token, "", good), "%s with no origin", path)
		require.Equal(t, http.StatusForbidden, send(handler, http.MethodPost, path, after.browserToken, origin, pageCookie), "%s with the browser's cookie", path)
	}
	require.Equal(t, http.StatusNotFound, send(handler, http.MethodPost, "/desktop/data", after.token, origin, good))

	lines := log.String()
	require.Contains(t, lines, `"msg":"a desktop request was refused"`)
	require.Contains(t, lines, `"reason":"no window cookie or origin"`)
	require.Contains(t, lines, `"reason":"a browser grant spent, expired or unknown"`)
	require.Contains(t, lines, `"msg":"a browser was let in from the tray"`)
	for _, secret := range []string{before.token, before.browserToken, after.token, after.browserToken, grant, unspent} {
		require.NotContains(t, lines, secret)
	}
}

type fixtureTransport func(*http.Request) (*http.Response, error)

func (f fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestReleaseCheck(t *testing.T) {
	for _, test := range []struct {
		name, body  string
		newer, fail bool
	}{
		{"newer", `{"tag_name":"v1.2.1"}`, true, false},
		{"equal", `{"tag_name":"v1.2.0"}`, false, false},
		{"malformed", `{"tag_name":"yesterday"}`, false, true},
		{"offline", "", false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := &http.Client{Transport: fixtureTransport(func(r *http.Request) (*http.Response, error) {
				require.Equal(t, releaseAPI, r.URL.String())
				require.Empty(t, r.Header.Get("Authorization"))
				if test.name == "offline" {
					return nil, errors.New("offline")
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(test.body)), Header: make(http.Header), Request: r}, nil
			})}
			newer, err := newerRelease(t.Context(), client, "v1.2.0")
			require.Equal(t, test.fail, err != nil)
			require.Equal(t, test.newer, newer)
		})
	}
}
