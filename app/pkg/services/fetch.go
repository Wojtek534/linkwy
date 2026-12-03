package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"syscall"
	"time"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

const (
	fetchTimeout     = 15 * time.Second // one request, from its first byte sent to its last read
	fetchDialTimeout = 10 * time.Second
	fetchRedirects   = 10      // the redirects one request follows
	fetchBodyMax     = 2 << 20 // bytes read of an answer; the rest is left
	// fetchAgent names an ordinary browser: many sites answer nothing else.
	fetchAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

// ErrFetchRefused reports an address the fetcher does not ask: another scheme than http and https, an address
// inside the computer or its network that the edition keeps out, or one redirect too many.
var ErrFetchRefused = errors.New("the address is not one Linkwy fetches")

// The addresses a cloud answers its own machines on, which no edition ever asks.
var metadataAddresses = []netip.Addr{
	netip.MustParseAddr("169.254.169.254"),
	netip.MustParseAddr("100.100.100.200"),
	netip.MustParseAddr("fd00:ec2::254"),
}

// sharedAddresses is the range a provider shares among its customers, which a server treats as private.
var sharedAddresses = netip.MustParsePrefix("100.64.0.0/10")

// Fetched is one answer: what was read of its body, the type it named, and the address it came from in the end.
type Fetched struct {
	Body        []byte
	ContentType string
	Address     string
	// Cut says the body was longer than what is read.
	Cut bool
}

// Fetcher makes every request Linkwy sends out. The address is checked where the connection is made — after
// the name resolved, and again for every redirect — so a name that answers differently the second time, or a
// redirect into the network, reaches nothing the edition keeps out.
type Fetcher struct {
	client *http.Client
}

// NewFetcher returns the fetcher of an edition whose own server listens on ownPort.
func NewFetcher(edition domain.Edition, ownPort int) *Fetcher {
	return newFetcher(func(address netip.AddrPort) bool { return fetchRefuses(edition, ownPort, address) })
}

// newFetcher returns a fetcher that connects to no address refuses names.
func newFetcher(refuses func(netip.AddrPort) bool) *Fetcher {
	dialer := &net.Dialer{
		Timeout: fetchDialTimeout,
		// Control runs for every connection, with the address it is about to be made to.
		Control: func(_, address string, _ syscall.RawConn) error {
			to, err := netip.ParseAddrPort(address)
			if err != nil || refuses(to) {
				return fmt.Errorf("%w: %s", ErrFetchRefused, address)
			}
			return nil
		},
	}
	transport := &http.Transport{
		// No proxy: a proxy would make the connection, and the check would see the proxy's address alone.
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		TLSHandshakeTimeout:   fetchDialTimeout,
		ResponseHeaderTimeout: fetchTimeout,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
	}
	return &Fetcher{client: &http.Client{
		Transport: transport,
		Timeout:   fetchTimeout,
		CheckRedirect: func(next *http.Request, via []*http.Request) error {
			if len(via) >= fetchRedirects {
				return fmt.Errorf("%w: more than %d redirects", ErrFetchRefused, fetchRedirects)
			}
			return fetchable(next.URL)
		},
	}}
}

// fetchRefuses reports whether an edition keeps the fetcher from an address. Both refuse what is no address of
// a computer, a link-local one and a cloud's own. A server also refuses its own computer and its private
// network; the desktop, where a page on the user's own network is a fair bookmark, only the app's own port.
func fetchRefuses(edition domain.Edition, ownPort int, to netip.AddrPort) bool {
	address := to.Addr().Unmap()
	switch {
	case !address.IsValid(), address.IsUnspecified(), address.IsMulticast(), address.IsLinkLocalUnicast():
		return true
	}
	if slices.Contains(metadataAddresses, address) {
		return true
	}
	if edition == domain.EditionDesktop {
		return address.IsLoopback() && int(to.Port()) == ownPort
	}
	return address.IsLoopback() || address.IsPrivate() || sharedAddresses.Contains(address)
}

// fetchable reports, as an error, an address of another scheme than http and https.
func fetchable(address *url.URL) error {
	if address.Scheme != "http" && address.Scheme != "https" {
		return fmt.Errorf("%w: the scheme %q", ErrFetchRefused, address.Scheme)
	}
	return nil
}

// Get asks for an address and returns what it answered, up to the most that is read. It fails on an address
// that is refused, on an answer that is no success, and when the time is up.
func (f *Fetcher) Get(ctx context.Context, address string, header http.Header) (*Fetched, error) {
	return f.send(ctx, http.MethodGet, address, header, nil)
}

// PostJSON sends payload as JSON to an address and reads the answer's JSON into into.
func (f *Fetcher) PostJSON(ctx context.Context, address string, header http.Header, payload, into any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("writing the request to %s: %w", hostOf(address), err)
	}
	sent := header.Clone()
	if sent == nil {
		sent = http.Header{}
	}
	sent.Set("Content-Type", "application/json")
	answer, err := f.send(ctx, http.MethodPost, address, sent, body)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(answer.Body, into); err != nil {
		return fmt.Errorf("reading the answer of %s: %w", hostOf(address), err)
	}
	return nil
}

// send makes one request and reads its answer. Its errors name the address's host alone: a path or a query can
// hold what is its user's own.
func (f *Fetcher) send(ctx context.Context, method, address string, header http.Header, body []byte) (fetched *Fetched, err error) {
	target, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("%w: it cannot be read", ErrFetchRefused)
	}
	if err := fetchable(target); err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, method, target.String(), bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("asking %s: %w", target.Hostname(), err)
	}
	request.Header.Set("User-Agent", fetchAgent)
	request.Header.Set("Accept", "text/html,application/xhtml+xml,application/json;q=0.9,*/*;q=0.8")
	request.Header.Set("Accept-Language", "en")
	maps.Copy(request.Header, header)
	response, err := f.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("asking %s: %w", target.Hostname(), err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("asking %s: it answered %d", target.Hostname(), response.StatusCode)
	}
	read, err := io.ReadAll(io.LimitReader(response.Body, fetchBodyMax+1))
	if err != nil {
		return nil, fmt.Errorf("reading the answer of %s: %w", target.Hostname(), err)
	}
	fetched = &Fetched{Body: read, ContentType: response.Header.Get("Content-Type"), Address: response.Request.URL.String()}
	if len(read) > fetchBodyMax {
		fetched.Body, fetched.Cut = read[:fetchBodyMax], true
	}
	return fetched, nil
}

// hostOf returns an address's host, for an error's words.
func hostOf(address string) string {
	target, err := url.Parse(address)
	if err != nil {
		return "the address"
	}
	return target.Hostname()
}
