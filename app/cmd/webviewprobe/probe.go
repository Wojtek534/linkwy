//go:build darwin || windows

package main

import (
	"crypto/rand"
	"fmt"
	"net"
	"net/http"
	"strings"
)

const (
	loopback  = "127.0.0.1"
	localhost = "localhost"

	pathSet  = "/set"
	pathRead = "/read"
	pathDone = "/done"
)

// A kind is one way of setting a cookie: the name's prefix and the attributes that follow the value.
type kind struct {
	label      string
	prefix     string
	attributes string
}

// kinds lists what is probed, from the plain cookie to the one a server's session carries (Security Standard SY13).
func kinds() []kind {
	return []kind{
		{label: "plain", prefix: "lw_plain_", attributes: "Path=/; HttpOnly; SameSite=Lax"},
		{label: "Secure", prefix: "lw_secure_", attributes: "Path=/; HttpOnly; SameSite=Lax; Secure"},
		{label: "__Secure-", prefix: "__Secure-lw_", attributes: "Path=/; HttpOnly; SameSite=Lax; Secure"},
		{label: "__Host-", prefix: "__Host-lw_", attributes: "Path=/; HttpOnly; SameSite=Lax; Secure"},
		{label: "SameSite=Strict", prefix: "lw_strict_", attributes: "Path=/; HttpOnly; SameSite=Strict"},
	}
}

// hosts lists the two names of the loopback address the desktop app answers to, in the order they are probed.
func hosts() []string {
	return []string{loopback, localhost}
}

// A reading is what one host's round showed: the web view's own name and the kinds it sent back.
type reading struct {
	host      string
	userAgent string
	returned  map[string]bool
}

// A probe is one run: the token that tells this run's cookies from an earlier run's, and the port it listens on.
type probe struct {
	token    string
	port     string
	readings chan reading
}

// newProbe returns a run's probe for the address its server listens on.
func newProbe(address net.Addr) (*probe, error) {
	_, port, err := net.SplitHostPort(address.String())
	if err != nil {
		return nil, fmt.Errorf("reading the port of %s: %w", address, err)
	}
	return &probe{token: rand.Text(), port: port, readings: make(chan reading, len(hosts()))}, nil
}

// routes returns the probe's three pages.
func (p *probe) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+pathSet, p.set)
	mux.HandleFunc("GET "+pathRead, p.read)
	mux.HandleFunc("GET "+pathDone, p.done)
	return mux
}

// address returns the probe's own address on a host.
func (p *probe) address(host, path string) string {
	return "http://" + net.JoinHostPort(host, p.port) + path
}

// set sends one cookie of each kind, named with the run's token, then sends the web view on to read.
func (p *probe) set(w http.ResponseWriter, r *http.Request) {
	for _, k := range kinds() {
		w.Header().Add("Set-Cookie", k.prefix+p.token+"=1; "+k.attributes)
	}
	http.Redirect(w, r, pathRead, http.StatusSeeOther)
}

// read records which of the run's cookies came back, then sends the web view to the second host, or to the end.
func (p *probe) read(w http.ResponseWriter, r *http.Request) {
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		http.Error(w, "the request names no port", http.StatusBadRequest)
		return
	}
	result := reading{host: host, userAgent: r.UserAgent(), returned: map[string]bool{}}
	for _, k := range kinds() {
		if _, err := r.Cookie(k.prefix + p.token); err == nil {
			result.returned[k.label] = true
		}
	}
	p.readings <- result
	next := p.address(localhost, pathSet)
	if strings.EqualFold(host, localhost) {
		next = pathDone
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

// done is the last page the window shows before the app quits.
func (p *probe) done(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = fmt.Fprintln(w, "Both hosts were read. This window closes itself.") // a page nobody waits for
}
