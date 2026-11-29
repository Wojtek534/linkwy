//go:build darwin || windows

package main

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestProbe_ReadsBothHosts walks the probe's pages as a web view would, with Go's own cookie jar. Every jar
// keeps the plain cookies; which of the Secure ones it keeps is the jar's own rule, as it is a web view's.
func TestProbe_ReadsBothHosts(t *testing.T) {
	server := httptest.NewServer(nil)
	defer server.Close()
	p, err := newProbe(server.Listener.Addr())
	require.NoError(t, err)
	server.Config.Handler = p.routes()

	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	client := &http.Client{Jar: jar}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, p.address(loopback, pathSet), http.NoBody)
	require.NoError(t, err)
	response, err := client.Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.Equal(t, pathDone, response.Request.URL.Path, "the walk did not end on the last page")

	for _, host := range hosts() {
		r := <-p.readings
		assert.Equal(t, host, r.host)
		assert.True(t, r.returned["plain"], "the plain cookie did not come back from %s", host)
		assert.True(t, r.returned["SameSite=Strict"], "the strict cookie did not come back from %s", host)
	}
}

// TestProbe_IgnoresAnEarlierRunsCookies sends cookies under another run's token.
func TestProbe_IgnoresAnEarlierRunsCookies(t *testing.T) {
	server := httptest.NewServer(nil)
	defer server.Close()
	p, err := newProbe(server.Listener.Addr())
	require.NoError(t, err)
	server.Config.Handler = p.routes()

	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, p.address(loopback, pathRead), http.NoBody)
	require.NoError(t, err)
	for _, k := range kinds() {
		request.AddCookie(&http.Cookie{Name: k.prefix + "anearlierrun", Value: "1"})
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	assert.Equal(t, http.StatusSeeOther, response.StatusCode)
	assert.Empty(t, (<-p.readings).returned)
}
