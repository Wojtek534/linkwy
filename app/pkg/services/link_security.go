package services

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"github.com/wojtek534/linkwy/app/pkg/adapter"
)

const (
	trustedSitesFile = "trusted/sites.txt"
	// safeBrowsingLookup is Google's Safe Browsing lookup, asked only with the user's own key.
	safeBrowsingLookup = "https://safebrowsing.googleapis.com/v4/threatMatches:find"
	safeBrowsingClient = "linkwy"
)

// ErrLinkBlocked reports an address the user's Safe Browsing check names as harmful.
var ErrLinkBlocked = errors.New("the address is reported as harmful")

// LinkVerdict is what the check says of an address before it is saved.
type LinkVerdict struct {
	// Trusted says the address's site is on the list of trusted sites.
	Trusted bool
}

// LinkSecurity checks an address before a link to it is saved: whether its site is a trusted one — by the
// list built into the program, with the changes made to it on this installation — and, where the user has set
// a Safe Browsing key, whether Google reports it as harmful.
type LinkSecurity struct {
	builtIn  map[string]struct{}
	sites    adapter.SiteRepository
	settings adapter.UserSettingRepository
	box      *SecretBox
	fetcher  *Fetcher
	lookup   string
	version  string
}

// NewLinkSecurity reads the built-in list of trusted sites from files and returns the check. It fails on a
// list that cannot be read or that names nothing.
func NewLinkSecurity(files fs.FS, sites adapter.SiteRepository, settings adapter.UserSettingRepository, box *SecretBox, fetcher *Fetcher, version string) (s *LinkSecurity, err error) {
	list, err := files.Open(trustedSitesFile)
	if err != nil {
		return nil, fmt.Errorf("opening the trusted sites: %w", err)
	}
	defer func() { err = errors.Join(err, list.Close()) }()
	builtIn := map[string]struct{}{}
	lines := bufio.NewScanner(list)
	for lines.Scan() {
		site := strings.ToLower(strings.TrimSpace(lines.Text()))
		if site != "" && !strings.HasPrefix(site, "#") {
			builtIn[site] = struct{}{}
		}
	}
	if err := lines.Err(); err != nil {
		return nil, fmt.Errorf("reading the trusted sites: %w", err)
	}
	if len(builtIn) == 0 {
		return nil, errors.New("the list of trusted sites names no site")
	}
	return &LinkSecurity{builtIn: builtIn, sites: sites, settings: settings, box: box, fetcher: fetcher, lookup: safeBrowsingLookup, version: version}, nil
}

// Check says whether an address's site is trusted, and fails with ErrLinkBlocked where the user's Safe
// Browsing check reports the address. A user who has set no key is asked of nobody. A check that cannot be
// made — the service does not answer — fails, and its caller decides what a save does then.
func (s *LinkSecurity) Check(ctx context.Context, userID int, address, site string) (LinkVerdict, error) {
	trusted, err := s.trusted(ctx, site)
	if err != nil {
		return LinkVerdict{}, err
	}
	verdict := LinkVerdict{Trusted: trusted}
	setting, err := s.settings.GetUserSetting(ctx, userID)
	if err != nil {
		return verdict, err
	}
	if len(setting.SafeBrowsingKey) == 0 {
		return verdict, nil
	}
	key, err := s.box.Open(setting.SafeBrowsingKey)
	if err != nil {
		return verdict, fmt.Errorf("opening the Safe Browsing key of user %d: %w", userID, err)
	}
	harmful, err := s.reported(ctx, key, address)
	if err != nil {
		return verdict, err
	}
	if harmful {
		return verdict, ErrLinkBlocked
	}
	return verdict, nil
}

// trusted reports whether a site, or a site above it, is on the list: news.example.com is trusted where
// example.com is. A change made on this installation for the nearest of them decides before the built-in list.
func (s *LinkSecurity) trusted(ctx context.Context, site string) (bool, error) {
	names := siteAndAbove(site)
	changes, err := s.sites.TrustChanges(ctx, names)
	if err != nil {
		return false, err
	}
	for _, name := range names {
		if added, changed := changes[name]; changed {
			return added, nil
		}
		if _, listed := s.builtIn[name]; listed {
			return true, nil
		}
	}
	return false, nil
}

// siteAndAbove returns a site and every site above it that has a dot in its name: for a.b.example.com, itself,
// b.example.com and example.com.
func siteAndAbove(site string) []string {
	var names []string
	for name := strings.ToLower(site); strings.Contains(name, "."); {
		names = append(names, name)
		_, name, _ = strings.Cut(name, ".")
	}
	return names
}

// reported asks Safe Browsing whether an address is on one of its lists. The key travels in a header, never in
// the address asked.
func (s *LinkSecurity) reported(ctx context.Context, key, address string) (bool, error) {
	type entry struct {
		URL string `json:"url"`
	}
	request := map[string]any{
		"client": map[string]string{"clientId": safeBrowsingClient, "clientVersion": s.version},
		"threatInfo": map[string]any{
			"threatTypes":      []string{"MALWARE", "SOCIAL_ENGINEERING", "UNWANTED_SOFTWARE", "POTENTIALLY_HARMFUL_APPLICATION"},
			"platformTypes":    []string{"ANY_PLATFORM"},
			"threatEntryTypes": []string{"URL"},
			"threatEntries":    []entry{{URL: address}},
		},
	}
	var answer struct {
		Matches []struct {
			ThreatType string `json:"threatType"`
		} `json:"matches"`
	}
	if err := s.fetcher.PostJSON(ctx, s.lookup, http.Header{"X-Goog-Api-Key": {key}}, request, &answer); err != nil {
		return false, fmt.Errorf("asking Safe Browsing: %w", err)
	}
	return len(answer.Matches) > 0, nil
}
