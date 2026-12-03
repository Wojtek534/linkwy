package services

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func TestFetchRefuses_KeepsEachEditionOutOfItsOwnNetwork(t *testing.T) {
	const ownPort = 8455
	tests := []struct {
		name        string
		address     string
		wantDesktop bool
		wantServer  bool
	}{
		{name: "a public address", address: "93.184.216.34:443"},
		{name: "a public address, IPv6", address: "[2606:2800:220:1:248:1893:25c8:1946]:443"},
		{name: "a cloud's own address", address: "169.254.169.254:80", wantDesktop: true, wantServer: true},
		{name: "another cloud's own address", address: "100.100.100.200:80", wantDesktop: true, wantServer: true},
		{name: "a cloud's own address, IPv6", address: "[fd00:ec2::254]:80", wantDesktop: true, wantServer: true},
		{name: "a link-local address", address: "169.254.10.10:80", wantDesktop: true, wantServer: true},
		{name: "a link-local address, IPv6", address: "[fe80::1]:80", wantDesktop: true, wantServer: true},
		{name: "no address", address: "0.0.0.0:80", wantDesktop: true, wantServer: true},
		{name: "a multicast address", address: "224.0.0.1:80", wantDesktop: true, wantServer: true},
		{name: "the app's own port", address: "127.0.0.1:8455", wantDesktop: true, wantServer: true},
		{name: "the app's own port, IPv6", address: "[::1]:8455", wantDesktop: true, wantServer: true},
		{name: "the app's own port, an IPv4 address written as IPv6", address: "[::ffff:127.0.0.1]:8455", wantDesktop: true, wantServer: true},
		{name: "another program on this computer", address: "127.0.0.1:3000", wantServer: true},
		{name: "a private network", address: "192.168.1.10:80", wantServer: true},
		{name: "a private network, ten", address: "10.0.0.5:5432", wantServer: true},
		{name: "a private network, IPv6", address: "[fd12:3456::1]:80", wantServer: true},
		{name: "a provider's shared range", address: "100.64.0.1:80", wantServer: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			to := netip.MustParseAddrPort(tt.address)
			assert.Equal(t, tt.wantDesktop, fetchRefuses(domain.EditionDesktop, ownPort, to), "on the desktop")
			assert.Equal(t, tt.wantServer, fetchRefuses(domain.EditionServer, ownPort, to), "on a server")
		})
	}
}

// portOf returns the port a test server listens on.
func portOf(t *testing.T, server *httptest.Server) int {
	t.Helper()
	address, err := url.Parse(server.URL)
	require.NoError(t, err)
	port, err := strconv.Atoi(address.Port())
	require.NoError(t, err)
	return port
}

func TestFetcher_Get_ReadsAnAnswerWithinItsLimits(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/page":
			assert.Contains(t, r.Header.Get("User-Agent"), "Mozilla/5.0")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("<title>A page</title>"))
		case "/moved":
			http.Redirect(w, r, "/page", http.StatusFound)
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		case "/elsewhere":
			http.Redirect(w, r, "ftp://example.com/file", http.StatusFound)
		case "/long":
			_, _ = w.Write([]byte(strings.Repeat("a", fetchBodyMax+100)))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(site.Close)
	fetcher := newFetcher(func(netip.AddrPort) bool { return false })
	ctx := t.Context()

	page, err := fetcher.Get(ctx, site.URL+"/page", nil)
	require.NoError(t, err)
	assert.Equal(t, "<title>A page</title>", string(page.Body))
	assert.Equal(t, "text/html; charset=utf-8", page.ContentType)
	assert.False(t, page.Cut)

	moved, err := fetcher.Get(ctx, site.URL+"/moved", nil)
	require.NoError(t, err)
	assert.Equal(t, site.URL+"/page", moved.Address, "the address is the one the answer came from in the end")

	long, err := fetcher.Get(ctx, site.URL+"/long", nil)
	require.NoError(t, err)
	assert.Len(t, long.Body, fetchBodyMax)
	assert.True(t, long.Cut)

	_, err = fetcher.Get(ctx, site.URL+"/loop", nil)
	require.ErrorIs(t, err, ErrFetchRefused, "one redirect too many")
	_, err = fetcher.Get(ctx, site.URL+"/elsewhere", nil)
	require.ErrorIs(t, err, ErrFetchRefused, "a redirect to another scheme")
	_, err = fetcher.Get(ctx, "file:///etc/passwd", nil)
	require.ErrorIs(t, err, ErrFetchRefused)
	_, err = fetcher.Get(ctx, site.URL+"/missing?token=mine", nil)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "token", "an error names the host alone")
}

func TestFetcher_Get_ConnectsToNoAddressItsEditionRefuses(t *testing.T) {
	inside := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("inside"))
	}))
	t.Cleanup(inside.Close)
	outside := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, inside.URL, http.StatusFound)
	}))
	t.Cleanup(outside.Close)
	ctx := t.Context()

	_, err := NewFetcher(domain.EditionServer, 8080).Get(ctx, inside.URL, nil)
	require.ErrorIs(t, err, ErrFetchRefused, "a server asks nothing of its own computer")

	desktop := NewFetcher(domain.EditionDesktop, portOf(t, inside))
	_, err = desktop.Get(ctx, inside.URL, nil)
	require.ErrorIs(t, err, ErrFetchRefused, "the desktop does not ask its own port")
	_, err = desktop.Get(ctx, outside.URL, nil)
	require.ErrorIs(t, err, ErrFetchRefused, "a redirect is checked where it connects")

	other, err := NewFetcher(domain.EditionDesktop, 8455).Get(ctx, inside.URL, nil)
	require.NoError(t, err, "another program on the user's own computer is a fair bookmark")
	assert.Equal(t, "inside", string(other.Body))
}

func TestFetcher_PostJSON_SendsAndReadsJSON(t *testing.T) {
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "a key", r.Header.Get("X-Key"))
		_, _ = w.Write([]byte(`{"matches":[{"threat":"MALWARE"}]}`))
	}))
	t.Cleanup(service.Close)
	var answer struct {
		Matches []struct{ Threat string } `json:"matches"`
	}
	err := newFetcher(func(netip.AddrPort) bool { return false }).
		PostJSON(t.Context(), service.URL, http.Header{"X-Key": {"a key"}}, map[string]string{"url": "https://example.com/"}, &answer)
	require.NoError(t, err)
	require.Len(t, answer.Matches, 1)
	assert.Equal(t, "MALWARE", answer.Matches[0].Threat)
}
