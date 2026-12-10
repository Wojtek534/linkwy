package services

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// pngBytes opens as a PNG does, which is all the check of an icon's type reads.
const pngBytes = "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"

// newLinksContainer returns a desktop container whose links ask a test site in place of the web: every address
// is let through, and YouTube, Reddit and Safe Browsing are asked at the site.
func newLinksContainer(t *testing.T, site *httptest.Server) *Container {
	t.Helper()
	t.Setenv("LW_DATA_DIR", t.TempDir())
	t.Setenv("LW_EDITION", "desktop")
	c, err := NewContainer(t.Context(), "test")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, c.Shutdown(t.Context())) })
	open := newFetcher(func(netip.AddrPort) bool { return false })
	c.Links.metadata = &Metadata{fetcher: open, youTube: site.URL + "/oembed", reddit: site.URL}
	c.Links.icons.fetcher = open
	c.Links.security.fetcher = open
	c.Links.security.lookup = site.URL + "/safebrowsing"
	return c
}

// newTestSite returns a site with a page, an icon, and the three services a link's save may ask.
func newTestSite(t *testing.T) *httptest.Server {
	t.Helper()
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/article", "/harmful":
			_, _ = w.Write([]byte(`<html><head><title>An article</title><meta name="description" content="What it is about."><link rel="shortcut icon" href="/static/icon.png"></head><body><h1>Its heading</h1></body></html>`))
		case "/static/icon.png":
			_, _ = w.Write([]byte(pngBytes))
		case "/favicon.ico":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
		case "/plain":
			_, _ = w.Write([]byte(`<title>A plain page</title>`))
		case "/oembed":
			assert.Equal(t, "https://www.youtube.com/watch?v=abc", r.URL.Query().Get("url"))
			_, _ = w.Write([]byte(`{"title":"A talk","author_name":"A channel"}`))
		case "/r/golang/comments/abc.json":
			_, _ = w.Write([]byte(`[{"data":{"children":[{"data":{"title":"A post","subreddit":"golang","author":"gopher"}}]}}]`))
		case "/r/golang/about.json":
			_, _ = w.Write([]byte(`{"data":{"title":"The Go Programming Language","public_description":"Ask questions and post articles."}}`))
		case "/safebrowsing":
			assert.Equal(t, "the user's key", r.Header.Get("X-Goog-Api-Key"))
			assert.Empty(t, r.URL.RawQuery, "the key is in no address")
			body, _ := io.ReadAll(r.Body)
			switch {
			case strings.Contains(string(body), "/harmful"):
				_, _ = w.Write([]byte(`{"matches":[{"threatType":"MALWARE"}]}`))
			case strings.Contains(string(body), "/plain"):
				http.Error(w, "down", http.StatusServiceUnavailable)
			default:
				_, _ = w.Write([]byte(`{}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(site.Close)
	return site
}

// It needs the database: a link is saved at once, and its page and its site's icon are fetched in its task.
func TestLinks_SaveThenFetch(t *testing.T) {
	site := newTestSite(t)
	c := newLinksContainer(t, site)
	ctx, owner, documents := t.Context(), c.LocalUser.ID, c.Repository.DocumentRepository

	id, err := c.Links.Save(ctx, owner, site.URL+"/article#part", domain.DocumentSourceDefault)
	require.NoError(t, err)
	link, err := documents.GetDocumentByUUID(ctx, owner, id, domain.DocumentTypeLink)
	require.NoError(t, err)
	assert.Equal(t, site.URL+"/article", link.URL)
	assert.Equal(t, domain.DocumentStateProcessing, link.DocumentState)
	assert.False(t, link.IsTrusted)

	_, err = c.Links.Save(ctx, owner, site.URL+"/article", domain.DocumentSourceDefault)
	require.ErrorIs(t, err, domain.ErrLinkExists)
	_, err = c.Links.Save(ctx, owner, "not an address", domain.DocumentSourceDefault)
	require.ErrorIs(t, err, domain.ErrAddressInvalid)

	require.NoError(t, c.Links.fetch(ctx, linkFetch{UserID: owner, UUID: link.UUID}))
	fetched, err := documents.GetDocumentByUUID(ctx, owner, link.UUID, domain.DocumentTypeLink)
	require.NoError(t, err)
	assert.Equal(t, domain.DocumentStateActive, fetched.DocumentState)
	assert.Equal(t, "An article", fetched.Title)
	assert.Equal(t, "What it is about.", fetched.Description)
	assert.Equal(t, "Its heading", fetched.Header)

	icons, err := c.Repository.SiteRepository.IconsOf(ctx, []string{"127.0.0.1", "example.com"})
	require.NoError(t, err)
	require.Contains(t, icons, "127.0.0.1", "the icon the page names is kept for the site")
	icon, err := c.Repository.SiteRepository.GetIcon(ctx, icons["127.0.0.1"])
	require.NoError(t, err)
	assert.Equal(t, "image/png", icon.ContentType, "the type is what the bytes are")
	assert.Equal(t, pngBytes, string(icon.Edges.Binary.BinaryContent))

	missing, err := c.Links.Save(ctx, owner, site.URL+"/missing", domain.DocumentSourceDefault)
	require.NoError(t, err)
	require.Error(t, c.Links.fetch(ctx, linkFetch{UserID: owner, UUID: missing}), "a page that does not answer sends the task to be tried again")
	waited, err := documents.GetDocumentByUUID(ctx, owner, missing, domain.DocumentTypeLink)
	require.NoError(t, err)
	assert.Equal(t, domain.DocumentStateActive, waited.DocumentState, "and the link no longer waits")
	assert.Empty(t, waited.Title)

	require.NoError(t, c.Links.fetch(ctx, linkFetch{UserID: owner, UUID: uuid.New()}), "a link deleted meanwhile is passed over")
	queued, err := c.Links.Refetch(ctx, owner, []uuid.UUID{link.UUID, uuid.New()})
	require.NoError(t, err)
	assert.Equal(t, 1, queued)
}

// It needs the database: an icon that is a program's text is not kept, whatever type its site names.
func TestLinks_Fetch_KeepsNoIconThatIsNoPicture(t *testing.T) {
	site := newTestSite(t)
	c := newLinksContainer(t, site)
	ctx, owner := t.Context(), c.LocalUser.ID
	address := strings.Replace(site.URL, "127.0.0.1", "localhost", 1) + "/plain"

	id, err := c.Links.Save(ctx, owner, address, domain.DocumentSourceDefault)
	require.NoError(t, err)
	require.NoError(t, c.Links.fetch(ctx, linkFetch{UserID: owner, UUID: id}))
	has, err := c.Repository.SiteRepository.HasIcon(ctx, "localhost")
	require.NoError(t, err)
	assert.False(t, has)
}

// It needs the database: the user's Safe Browsing check refuses a reported address, and its key travels sealed.
func TestLinks_Save_AsksSafeBrowsingWithTheUsersKey(t *testing.T) {
	site := newTestSite(t)
	c := newLinksContainer(t, site)
	ctx, owner := t.Context(), c.LocalUser.ID
	sealed, err := c.Secrets.Seal("the user's key")
	require.NoError(t, err)
	require.NoError(t, c.Repository.UserSettingRepository.SetSafeBrowsingKey(ctx, owner, sealed))

	_, err = c.Links.Save(ctx, owner, site.URL+"/harmful", domain.DocumentSourceDefault)
	require.ErrorIs(t, err, ErrLinkBlocked)
	counts, err := c.Repository.DocumentRepository.CountDocuments(ctx, owner, domain.DocumentFilter{})
	require.NoError(t, err)
	assert.Zero(t, counts.Total(), "a blocked address is not saved")

	_, err = c.Links.Save(ctx, owner, site.URL+"/article", domain.DocumentSourceDefault)
	require.NoError(t, err, "an address that is not reported is saved")
	_, err = c.Links.Save(ctx, owner, site.URL+"/plain", domain.DocumentSourceDefault)
	require.NoError(t, err, "a check that could not be made does not stop the save")

	require.NoError(t, c.Repository.UserSettingRepository.SetSafeBrowsingKey(ctx, owner, nil))
	setting, err := c.Repository.UserSettingRepository.GetUserSetting(ctx, owner)
	require.NoError(t, err)
	assert.Empty(t, setting.SafeBrowsingKey)
}

// It needs the database: a site is trusted by the built-in list, a site above it, or a change made here.
func TestLinkSecurity_Trusted(t *testing.T) {
	c := newLinksContainer(t, newTestSite(t))
	ctx, security := t.Context(), c.Links.security
	require.NoError(t, c.ORM.TrustedDomain.Create().SetDomain("example.org").Exec(ctx))
	require.NoError(t, c.ORM.TrustedDomain.Create().SetDomain("wikipedia.org").SetDomainState(domain.TrustedDomainStateDeleted).Exec(ctx))

	tests := []struct {
		site string
		want bool
	}{
		{site: "github.com", want: true},
		{site: "gist.github.com", want: true},
		{site: "notgithub.com", want: false},
		{site: "github.com.example.net", want: false},
		{site: "example.org", want: true},
		{site: "en.wikipedia.org", want: false},
		{site: "localhost", want: false},
		{site: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.site, func(t *testing.T) {
			trusted, err := security.trusted(ctx, tt.site)
			require.NoError(t, err)
			assert.Equal(t, tt.want, trusted)
		})
	}
}

func TestMetadata_Describe_AsksThreeSitesAnotherWay(t *testing.T) {
	site := newTestSite(t)
	metadata := &Metadata{fetcher: newFetcher(func(netip.AddrPort) bool { return false }), youTube: site.URL + "/oembed", reddit: site.URL}
	tests := []struct {
		address string
		want    domain.LinkFacts
	}{
		{address: "https://www.youtube.com/watch?v=abc", want: domain.LinkFacts{Title: "A talk", Description: "A video by A channel on YouTube."}},
		{address: "https://www.reddit.com/r/golang/comments/abc/a_post/", want: domain.LinkFacts{Title: "A post", Description: "Posted in r/golang by u/gopher."}},
		{address: "https://old.reddit.com/r/golang/", want: domain.LinkFacts{Title: "r/golang — The Go Programming Language", Description: "Ask questions and post articles."}},
		{address: "https://www.reddit.com/", want: domain.LinkFacts{}},
		{address: "https://www.imdb.com/title/tt0091605/", want: domain.LinkFacts{Title: "IMDb title tt0091605"}},
		{address: site.URL + "/article", want: domain.LinkFacts{Title: "An article", Description: "What it is about.", Heading: "Its heading"}},
	}
	for _, tt := range tests {
		t.Run(tt.address, func(t *testing.T) {
			page, err := metadata.Describe(t.Context(), tt.address)
			require.NoError(t, err)
			assert.Equal(t, tt.want, page.Facts)
		})
	}
}

// It needs the database: save and refetch extract only already fetched bytes, preserving a prior copy
// after a non-article, parser refusal or failed request, including another user's attempted task.
func TestLinks_PageCopyLifecycle(t *testing.T) {
	body, err := os.ReadFile("testdata/page-copy/article.html")
	require.NoError(t, err)
	contentType := "text/html"
	status := http.StatusOK
	calls := 0
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/article" {
			http.NotFound(w, r)
			return
		}
		calls++
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	defer site.Close()
	c := newLinksContainer(t, site)
	ctx, id, repo := t.Context(), c.LocalUser.ID, c.Repository.DocumentRepository
	c.Links.documents = &observeCopyStore{DocumentRepository: repo, t: t}
	link, err := repo.CreateLink(ctx, id, domain.LinkCreateParams{Address: site.URL + "/article"})
	require.NoError(t, err)
	require.NoError(t, c.Links.fetch(ctx, linkFetch{UserID: id, UUID: link.UUID}))
	row, err := repo.GetDocumentByUUID(ctx, id, link.UUID, domain.DocumentTypeLink)
	require.NoError(t, err)
	require.Contains(t, row.Content, "observatory")
	assert.Equal(t, 1, calls, "extraction reuses the page response")
	original := row.Content
	body = []byte("<title>Home</title><nav>Home</nav>")
	require.NoError(t, c.Links.fetch(ctx, linkFetch{UserID: id, UUID: link.UUID}))
	body = []byte(strings.Repeat("<div>", 10000))
	require.NoError(t, c.Links.fetch(ctx, linkFetch{UserID: id, UUID: link.UUID}))
	status = http.StatusServiceUnavailable
	require.Error(t, c.Links.fetch(ctx, linkFetch{UserID: id, UUID: link.UUID}))
	row, err = repo.GetDocumentByUUID(ctx, id, link.UUID, domain.DocumentTypeLink)
	require.NoError(t, err)
	assert.Equal(t, original, row.Content)
	other, err := c.ORM.User.Create().SetEmail("another@example.com").Save(ctx)
	require.NoError(t, err)
	before := calls
	require.NoError(t, c.Links.fetch(ctx, linkFetch{UserID: other.ID, UUID: link.UUID}))
	assert.Equal(t, before, calls)
	status = http.StatusOK
	body, err = os.ReadFile("testdata/page-copy/windows1250.html")
	require.NoError(t, err)
	contentType = "text/html; charset=windows-1250"
	body = bytes.ReplaceAll(body, []byte(`<meta charset="windows-1250">`), nil)
	require.NoError(t, c.Links.fetch(ctx, linkFetch{UserID: id, UUID: link.UUID}))
	row, err = repo.GetDocumentByUUID(ctx, id, link.UUID, domain.DocumentTypeLink)
	require.NoError(t, err)
	assert.Contains(t, row.Content, "Zażółć gęślą jaźń")
	assert.NotEqual(t, original, row.Content)
}

// The first copy must reach storage before the pane can observe a completed fetch.
type observeCopyStore struct {
	adapter.DocumentRepository
	t *testing.T
}

func (s *observeCopyStore) SetPageCopy(ctx context.Context, userID int, id uuid.UUID, markdown string) error {
	record, err := s.GetDocumentByUUID(ctx, userID, id, domain.DocumentTypeLink)
	require.NoError(s.t, err)
	if record.Content == "" {
		assert.Equal(s.t, domain.DocumentStateProcessing, record.DocumentState)
	}
	return s.DocumentRepository.SetPageCopy(ctx, userID, id, markdown)
}
