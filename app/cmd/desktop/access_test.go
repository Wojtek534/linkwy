//go:build darwin || windows

package main

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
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
