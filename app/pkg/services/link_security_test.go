package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// lookupSite is a test's Safe Browsing: it counts the requests and the addresses asked, reports every
// address that has "harmful" in it, and answers as the service does when it is down once fail is set.
type lookupSite struct {
	*httptest.Server

	lock     sync.Mutex
	requests []int // the addresses each request asked
	fail     bool
	rewrite  bool // report an address in the service's own writing of it, with its fragment cut
}

// newLookupSite returns the test's Safe Browsing, closed when the test ends.
func newLookupSite(t *testing.T) *lookupSite {
	t.Helper()
	site := &lookupSite{}
	site.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		site.lock.Lock()
		defer site.lock.Unlock()
		assert.Equal(t, "the user's key", r.Header.Get("X-Goog-Api-Key"))
		assert.Empty(t, r.URL.RawQuery, "the key is in no address")
		var asked struct {
			ThreatInfo struct {
				ThreatEntries []struct {
					URL string `json:"url"`
				} `json:"threatEntries"`
			} `json:"threatInfo"`
		}
		if !assert.NoError(t, json.NewDecoder(r.Body).Decode(&asked)) || site.fail {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		site.requests = append(site.requests, len(asked.ThreatInfo.ThreatEntries))
		type threat struct {
			URL string `json:"url"`
		}
		type match struct {
			ThreatType string `json:"threatType"`
			Threat     threat `json:"threat"`
		}
		matches := []match{}
		for _, entry := range asked.ThreatInfo.ThreatEntries {
			if strings.Contains(entry.URL, "harmful") {
				address := entry.URL
				if site.rewrite {
					address, _, _ = strings.Cut(address, "#")
				}
				matches = append(matches, match{ThreatType: "MALWARE", Threat: threat{URL: address}})
			}
		}
		assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{"matches": matches}))
	}))
	t.Cleanup(site.Close)
	return site
}

// It needs the database: a file's addresses are asked 500 a request, and nobody is asked without a key.
func TestLinkSecurity_CheckMany_AsksFiveHundredARequest(t *testing.T) {
	lookup := newLookupSite(t)
	c := newLinksContainer(t, lookup.Server)
	ctx, owner, security := t.Context(), c.LocalUser.ID, c.LinkSecurity
	require.Same(t, c.Links.security, security, "the container gives the check a link's save uses")
	require.NoError(t, c.ORM.TrustedDomain.Create().SetDomain("example.org").Exec(ctx))
	require.NoError(t, c.ORM.TrustedDomain.Create().SetDomain("wikipedia.org").SetDomainState(domain.TrustedDomainStateDeleted).Exec(ctx))

	addresses := make([]string, 0, 1203)
	for i := range 1196 {
		addresses = append(addresses, fmt.Sprintf("https://site-%d.example.net/page", i))
	}
	addresses = append(addresses,
		"https://gist.github.com/a", "https://news.example.org/b", "https://en.wikipedia.org/wiki/C",
		"https://site-7.example.net/harmful", "https://site-7.example.net/page", "https://gist.github.com/a")

	checks, err := security.CheckMany(ctx, owner, addresses)
	require.NoError(t, err)
	assert.Len(t, checks, 1200, "an address that stands twice is checked once")
	assert.Empty(t, lookup.requests, "a user with no key is asked of nobody")
	assert.Equal(t, LinkCheck{Trusted: true}, checks["https://gist.github.com/a"], "a site above it is on the built-in list")
	assert.Equal(t, LinkCheck{Trusted: true}, checks["https://news.example.org/b"], "a site above it was added here")
	assert.Equal(t, LinkCheck{}, checks["https://en.wikipedia.org/wiki/C"], "a site above it was taken out here")
	assert.Equal(t, LinkCheck{}, checks["https://site-7.example.net/harmful"])

	sealed, err := c.Secrets.Seal("the user's key")
	require.NoError(t, err)
	require.NoError(t, c.Repository.UserSettingRepository.SetSafeBrowsingKey(ctx, owner, sealed))
	checks, err = security.CheckMany(ctx, owner, addresses)
	require.NoError(t, err)
	assert.Equal(t, []int{500, 500, 200}, lookup.requests, "1,200 addresses, three requests")
	reported := 0
	for _, check := range checks {
		if check.Reported {
			reported++
		}
	}
	assert.Equal(t, 1, reported)
	assert.True(t, checks["https://site-7.example.net/harmful"].Reported)
	assert.False(t, checks["https://site-7.example.net/page"].Reported)
	assert.True(t, checks["https://gist.github.com/a"].Trusted, "the trusted marks stand beside the reports")

	none, err := security.CheckMany(ctx, owner, nil)
	require.NoError(t, err)
	assert.Empty(t, none)
	assert.Len(t, lookup.requests, 3, "no address, no request")
}

// It needs the database: a report is never dropped, and a check that cannot be made says so.
func TestLinkSecurity_CheckMany_FailsClosed(t *testing.T) {
	lookup := newLookupSite(t)
	c := newLinksContainer(t, lookup.Server)
	ctx, owner, security := t.Context(), c.LocalUser.ID, c.LinkSecurity
	sealed, err := c.Secrets.Seal("the user's key")
	require.NoError(t, err)
	require.NoError(t, c.Repository.UserSettingRepository.SetSafeBrowsingKey(ctx, owner, sealed))
	addresses := []string{"https://a.example.net/harmful#top", "https://a.example.net/fine", "https://b.example.net/fine", "https://github.com/"}

	lookup.rewrite = true
	checks, err := security.CheckMany(ctx, owner, addresses)
	require.NoError(t, err)
	assert.True(t, checks["https://a.example.net/harmful#top"].Reported, "a report written the service's own way still refuses its address")
	assert.True(t, checks["https://a.example.net/fine"].Reported, "and, for want of the letter, its site's other addresses in the file")
	assert.False(t, checks["https://b.example.net/fine"].Reported)

	lookup.fail = true
	checks, err = security.CheckMany(ctx, owner, addresses)
	require.Error(t, err, "a service that does not answer")
	assert.Len(t, checks, 4, "the trusted marks are returned with the error")
	assert.True(t, checks["https://github.com/"].Trusted)
	assert.False(t, checks["https://a.example.net/harmful#top"].Reported)
}
