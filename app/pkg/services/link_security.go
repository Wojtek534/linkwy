package services

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

const (
	trustedSitesFile = "trusted/sites.txt"
	// safeBrowsingLookup is Google's Safe Browsing lookup, asked only with the user's own key.
	safeBrowsingLookup = "https://safebrowsing.googleapis.com/v4/threatMatches:find"
	safeBrowsingClient = "linkwy"
	// safeBrowsingBatch is the most addresses one request to the lookup may ask.
	safeBrowsingBatch = 500
	// trustBatch is how many site names one query for the changes to the trusted list carries.
	trustBatch = 500
)

// ErrLinkBlocked reports an address the user's Safe Browsing check names as harmful.
var ErrLinkBlocked = errors.New("the address is reported as harmful")

// LinkVerdict is what the check says of an address before it is saved.
type LinkVerdict struct {
	// Trusted says the address's site is on the list of trusted sites.
	Trusted bool
}

// LinkCheck is what the check says of one address among the many of a file.
type LinkCheck struct {
	// Trusted says the address's site is on the list of trusted sites.
	Trusted bool
	// Reported says the user's Safe Browsing check names the address as harmful: it is not to be saved.
	Reported bool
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

// BuiltInDomains returns the shipped names in display order.
func (s *LinkSecurity) BuiltInDomains() []string {
	return slices.Sorted(maps.Keys(s.builtIn))
}

// trustSite keeps the exact hostname so an override for www applies only to that branch.
func trustSite(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}
	name, _ := domain.TrustDomain(u.Hostname())
	return name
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

// CheckMany checks the addresses of a file at once, each put in order as a save puts it, and returns
// what it says of each. The trusted mark is read with one query for every 500 site names; where the user
// has set a Safe Browsing key the addresses are asked 500 a request, the most the lookup takes, and a user
// who has set none is asked of nobody. A check that cannot be made fails, as Check does, with the marks
// made until then: every trusted mark, and the reports of the requests that were answered. Its caller
// decides what an import does then. A report is never dropped: see markReported.
func (s *LinkSecurity) CheckMany(ctx context.Context, userID int, addresses []string) (map[string]LinkCheck, error) {
	checks := make(map[string]LinkCheck, len(addresses))
	asked := make([]string, 0, len(addresses))
	sites := map[string][]string{} // a site's own name and those above it, by the site
	var names []string
	for _, address := range addresses {
		if _, seen := checks[address]; seen {
			continue
		}
		checks[address] = LinkCheck{}
		asked = append(asked, address)
		site := trustSite(address)
		if _, known := sites[site]; !known {
			sites[site] = siteAndAbove(site)
			names = append(names, sites[site]...)
		}
	}
	slices.Sort(names)
	changes := map[string]bool{}
	for batch := range slices.Chunk(slices.Compact(names), trustBatch) {
		found, err := s.sites.TrustChanges(ctx, batch)
		if err != nil {
			return nil, err
		}
		maps.Copy(changes, found)
	}
	for _, address := range asked {
		checks[address] = LinkCheck{Trusted: s.trustedBy(sites[trustSite(address)], changes)}
	}

	setting, err := s.settings.GetUserSetting(ctx, userID)
	if err != nil {
		return checks, err
	}
	if len(setting.SafeBrowsingKey) == 0 {
		return checks, nil
	}
	key, err := s.box.Open(setting.SafeBrowsingKey)
	if err != nil {
		return checks, fmt.Errorf("opening the Safe Browsing key of user %d: %w", userID, err)
	}
	for batch := range slices.Chunk(asked, safeBrowsingBatch) {
		reported, err := s.reportedAmong(ctx, key, batch)
		if err != nil {
			return checks, err
		}
		for _, address := range reported {
			if err := markReported(checks, batch, address); err != nil {
				return checks, err
			}
		}
	}
	return checks, nil
}

// markReported marks the address a report names. A report whose address is none of those asked, to the
// letter — the service wrote it its own way — marks every address asked of the same site, so that a
// harmful one is refused with its neighbours sooner than saved; one that names no site asked is an error.
func markReported(checks map[string]LinkCheck, batch []string, reported string) error {
	mark := func(address string) {
		check := checks[address]
		check.Reported = true
		checks[address] = check
	}
	if _, asked := checks[reported]; asked {
		mark(reported)
		return nil
	}
	site, found := domain.SiteOf(reported), false
	for _, address := range batch {
		if site != "" && domain.SiteOf(address) == site {
			mark(address)
			found = true
		}
	}
	if !found {
		return errors.New("asking Safe Browsing: it reports an address of a site that was not asked")
	}
	return nil
}

// trusted reports whether a site, or a site above it, is on the list: news.example.com is trusted where
// example.com is. A change made on this installation for the nearest of them decides before the built-in list.
func (s *LinkSecurity) trusted(ctx context.Context, site string) (bool, error) {
	names := siteAndAbove(site)
	changes, err := s.sites.TrustChanges(ctx, names)
	if err != nil {
		return false, err
	}
	return s.trustedBy(names, changes), nil
}

// trustedBy reports whether the nearest of a site's names that a change or the built-in list knows is a
// trusted one.
func (s *LinkSecurity) trustedBy(names []string, changes map[string]bool) bool {
	for _, name := range names {
		if added, changed := changes[name]; changed {
			return added
		}
		if _, listed := s.builtIn[name]; listed {
			return true
		}
	}
	return false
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

// reported asks Safe Browsing whether an address is on one of its lists.
func (s *LinkSecurity) reported(ctx context.Context, key, address string) (bool, error) {
	matches, err := s.reportedAmong(ctx, key, []string{address})
	return len(matches) > 0, err
}

// reportedAmong asks Safe Browsing, in one request, which of the addresses are on one of its lists, and
// returns one entry for each report: the address it names. The key travels in a header, never in an
// address asked.
func (s *LinkSecurity) reportedAmong(ctx context.Context, key string, addresses []string) ([]string, error) {
	type entry struct {
		URL string `json:"url"`
	}
	entries := make([]entry, 0, len(addresses))
	for _, address := range addresses {
		entries = append(entries, entry{URL: address})
	}
	request := map[string]any{
		"client": map[string]string{"clientId": safeBrowsingClient, "clientVersion": s.version},
		"threatInfo": map[string]any{
			"threatTypes":      []string{"MALWARE", "SOCIAL_ENGINEERING", "UNWANTED_SOFTWARE", "POTENTIALLY_HARMFUL_APPLICATION"},
			"platformTypes":    []string{"ANY_PLATFORM"},
			"threatEntryTypes": []string{"URL"},
			"threatEntries":    entries,
		},
	}
	var answer struct {
		Matches []struct {
			ThreatType string `json:"threatType"`
			Threat     entry  `json:"threat"`
		} `json:"matches"`
	}
	if err := s.fetcher.PostJSON(ctx, s.lookup, http.Header{"X-Goog-Api-Key": {key}}, request, &answer); err != nil {
		return nil, fmt.Errorf("asking Safe Browsing: %w", err)
	}
	reported := make([]string, 0, len(answer.Matches))
	for _, match := range answer.Matches {
		reported = append(reported, match.Threat.URL)
	}
	return reported, nil
}
