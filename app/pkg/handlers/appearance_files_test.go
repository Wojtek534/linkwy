package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// It needs the database and writes into a temporary data folder: a file of a look is served to the user
// whose look it is, under its own type and nothing a browser would run — and to nobody else.
func TestAppearanceFiles_ServeAUsersOwnAndTheSharedAlone(t *testing.T) {
	router, c, log := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	ownerCookie, otherCookie := signIn(t, c, owner), signIn(t, c, other)
	get := func(path string, cookie *http.Cookie) *tests.Response {
		request := tests.NewRequest(t, router, path).Host(serverHost)
		if cookie != nil {
			request.Cookie(cookie)
		}
		return request.Do()
	}
	store, own := c.Appearance, c.Appearance.Own(owner.UUID)
	for name, content := range map[string]string{
		services.ThemeStylesheet: ".theme-dark { --color-surface: #0f0f11; background: url(paper.png); }",
		"paper.png":              "\x89PNG\r\n\x1a\n",
		"mark.svg":               `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`,
		"page.html":              "<script>alert(1)</script>",
		"run.js":                 "alert(1)",
		"remote.css":             ".a { background: url(https://example.com/a.png); }",
		"import.css":             `@import "https://example.com/a.css";`,
	} {
		require.NoError(t, store.WriteFile(own, services.AppearanceThemes, []byte(content), "Private Theme", name))
	}
	require.NoError(t, store.WriteFile(store.Shared(), services.AppearanceThemes, []byte(".theme-light {}"), "Office", services.ThemeStylesheet))
	require.NoError(t, store.WriteFile(own, services.AppearanceSnippets, []byte(".lw-row { height: 2rem; }"), "wide.css"))
	require.NoError(t, store.WriteFile(own, services.AppearanceSnippets, []byte("plain"), "notes.txt"))
	require.NoError(t, store.WriteFile(store.Shared(), services.AppearanceSnippets, []byte(".a {}"), "admin.css"))

	sheet := get("/appearance/theme/Private%20Theme/theme.css", ownerCookie)
	require.Equal(t, http.StatusOK, sheet.Code)
	assert.Equal(t, typeCSS, sheet.Header().Get("Content-Type"))
	assert.Equal(t, "nosniff", sheet.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, cacheUnstamped, sheet.Header().Get("Cache-Control"))
	assert.Contains(t, sheet.Body.String(), "--color-surface")
	assert.Equal(t, cacheStamped, get("/appearance/theme/Private%20Theme/theme.css?v=abc", ownerCookie).Header().Get("Cache-Control"), "an address with its stamp may be kept")

	image := get("/appearance/theme/Private%20Theme/paper.png", ownerCookie)
	require.Equal(t, http.StatusOK, image.Code)
	assert.Equal(t, "image/png", image.Header().Get("Content-Type"))
	drawing := get("/appearance/theme/Private%20Theme/mark.svg", ownerCookie)
	require.Equal(t, http.StatusOK, drawing.Code)
	assert.Equal(t, typeSVG, drawing.Header().Get("Content-Type"))
	assert.Equal(t, policyIcon, drawing.Header().Get("Content-Security-Policy"), "an SVG is sent so that it can run nothing")

	snippet := get("/appearance/snippet/wide.css", ownerCookie)
	require.Equal(t, http.StatusOK, snippet.Code)
	assert.Equal(t, typeCSS, snippet.Header().Get("Content-Type"))
	assert.Equal(t, http.StatusOK, get("/appearance/theme/Office/theme.css", otherCookie).Code, "the installation's theme is every user's")

	notFound := []struct {
		name   string
		path   string
		cookie *http.Cookie
	}{
		{name: "another user's theme", path: "/appearance/theme/Private%20Theme/theme.css", cookie: otherCookie},
		{name: "another user's image", path: "/appearance/theme/Private%20Theme/paper.png", cookie: otherCookie},
		{name: "another user's snippet", path: "/appearance/snippet/wide.css", cookie: otherCookie},
		{name: "a snippet of the installation's folder", path: "/appearance/snippet/admin.css", cookie: otherCookie},
		{name: "a page in a theme's folder", path: "/appearance/theme/Private%20Theme/page.html", cookie: ownerCookie},
		{name: "a script in a theme's folder", path: "/appearance/theme/Private%20Theme/run.js", cookie: ownerCookie},
		{name: "a manifest, which no page loads", path: "/appearance/theme/Private%20Theme/manifest.json", cookie: ownerCookie},
		{name: "a stylesheet that reaches another host", path: "/appearance/theme/Private%20Theme/remote.css", cookie: ownerCookie},
		{name: "a stylesheet that imports", path: "/appearance/theme/Private%20Theme/import.css", cookie: ownerCookie},
		{name: "a file that is not there", path: "/appearance/theme/Private%20Theme/none.css", cookie: ownerCookie},
		{name: "a theme that is not there", path: "/appearance/theme/Nobody/theme.css", cookie: ownerCookie},
		{name: "a snippet that is no stylesheet", path: "/appearance/snippet/notes.txt", cookie: ownerCookie},
		{name: "a theme's name that climbs out", path: "/appearance/theme/..%2F..%2Fthemes%2FOffice/theme.css", cookie: ownerCookie},
		{name: "a file's name that climbs out", path: "/appearance/theme/Private%20Theme/..%2F..%2F..%2Flinkwy.key.css", cookie: ownerCookie},
		{name: "a snippet's name that climbs out", path: "/appearance/snippet/..%2F..%2Fsnippets%2Fadmin.css", cookie: ownerCookie},
		{name: "a name written in code twice", path: "/appearance/snippet/%252e%252e%252fadmin.css", cookie: ownerCookie},
	}
	for _, tt := range notFound {
		t.Run(tt.name, func(t *testing.T) {
			response := get(tt.path, tt.cookie)
			assert.Equal(t, http.StatusNotFound, response.Code)
			assert.Equal(t, "no-store", response.Header().Get("Cache-Control"), "a refusal was marked to be kept")
		})
	}
	assert.Contains(t, log.String(), "the scanner refuses it", "a stylesheet that was not served is in the log")
	assert.Equal(t, http.StatusUnauthorized, get("/appearance/theme/Office/theme.css", nil).Code, "nobody signed in")
	assert.Equal(t, http.StatusUnauthorized, get("/appearance/stamp", nil).Code)

	// A stylesheet that passed when it was kept and was changed on disk since is scanned again as it is served.
	path := filepath.Join(store.Dir(own, services.AppearanceSnippets), "wide.css")
	require.NoError(t, os.WriteFile(path, []byte(`.a { background: url("//example.com/a.png"); }`), 0o600))
	assert.Equal(t, http.StatusNotFound, get("/appearance/snippet/wide.css", ownerCookie).Code)
}

// lookPage is the page the look is read off: any page of the app carries it, and this one links no stylesheet
// of its own — Appearance itself adds the swatches of the installed themes, which are no part of a look.
const lookPage = "/settings/services"

// It needs the database and writes into a temporary data folder: a page links its user's look after the
// app's stylesheet — the theme, the quick settings, the snippets in their order — and nobody else's.
func TestAppearance_APageCarriesItsUsersLook(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	ownerCookie, otherCookie := signIn(t, c, owner), signIn(t, c, other)
	get := func(path string, cookie *http.Cookie) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	store, own := c.Appearance, c.Appearance.Own(owner.UUID)
	themeCSS := `.theme-light, .theme-dark { --font-interface: "Inter", "IBM Plex Sans", sans-serif; --font-text: var(--font-interface); --font-monospace: "IBM Plex Mono", "Lilex", monospace; }`
	require.NoError(t, store.WriteFile(own, services.AppearanceThemes, []byte(themeCSS), "Private Theme", services.ThemeStylesheet))
	for _, name := range []string{"wide.css", "compact.css", "off.css"} {
		require.NoError(t, store.WriteFile(own, services.AppearanceSnippets, []byte(".a {}"), name))
	}
	appearance := c.Repository.AppearanceRepository
	require.NoError(t, appearance.SetMode(t.Context(), owner.ID, domain.AppearanceModeDark))
	require.NoError(t, appearance.SetTheme(t.Context(), owner.ID, "Private Theme"))
	require.NoError(t, appearance.SetQuick(t.Context(), owner.ID, domain.AppearanceParams{AccentColor: "#3e5fdd", FontSize: 18, FontInterface: "Nunito Sans", FontText: "Source Sans 3", FontMonospace: "Fira Code"}))
	require.NoError(t, appearance.SetSnippets(t.Context(), owner.ID, []string{"wide.css", "gone.css", "compact.css", "notes.txt"}))

	linksOf := func(response *tests.Response) []string {
		return response.Document().Find("head link[data-appearance]").Map(func(_ int, link *goquery.Selection) string {
			href, _ := link.Attr("href")
			return href
		})
	}
	page := get(lookPage, ownerCookie)
	require.Equal(t, http.StatusOK, page.Code)
	links := linksOf(page)
	require.Len(t, links, 4, "the theme, the quick settings and the two snippets that stand")
	assert.Regexp(t, `^/appearance/theme/Private%20Theme/theme\.css\?v=.+`, links[0])
	assert.Regexp(t, `^/appearance/quick\.css\?v=[0-9a-f]{12}$`, links[1])
	assert.Regexp(t, `^/appearance/snippet/wide\.css\?v=.+`, links[2])
	assert.Regexp(t, `^/appearance/snippet/compact\.css\?v=.+`, links[3])
	html := page.Document().Find("html")
	assert.True(t, html.HasClass("theme-dark"), "the account's mode, before any script runs")
	assert.Equal(t, "dark", html.AttrOr("data-mode", ""))
	_, watched := html.Attr("data-appearance-watch")
	assert.False(t, watched, "a server's files do not change under a page")
	first := page.Document().Find(`head link[rel="stylesheet"]`).First()
	assert.Contains(t, first.AttrOr("href", ""), "css/app.css", "the app's own stylesheet stands first")
	for _, link := range links {
		assert.Equal(t, http.StatusOK, get(link, ownerCookie).Code, link)
		assert.Equal(t, cacheStamped, get(link, ownerCookie).Header().Get("Cache-Control"), link)
	}
	quick := get("/appearance/quick.css", ownerCookie)
	assert.Equal(t, themeCSS, get(links[0], ownerCookie).Body.String())
	assert.Equal(t, ".theme-light, .theme-dark {\n  --color-accent: #3e5fdd;\n  --color-focus: #3e5fdd;\n  --font-interface: \"Nunito Sans\", ui-sans-serif, system-ui, sans-serif;\n  --font-text: \"Source Sans 3\", ui-sans-serif, system-ui, sans-serif;\n  --font-monospace: \"Fira Code\", ui-monospace, monospace;\n}\n:root {\n  font-size: 18px;\n}\n", quick.Body.String(), "user font declarations use the theme's selectors and load after it")

	plain := get(lookPage, otherCookie)
	require.Equal(t, http.StatusOK, plain.Code)
	assert.Empty(t, linksOf(plain), "a user with no look of their own carries the app's stylesheet alone")
	assert.Equal(t, 1, plain.Document().Find(`head link[rel="stylesheet"]`).Length())
	assert.True(t, plain.Document().Find("html").HasClass("theme-light"))
	assert.Equal(t, "system", plain.Document().Find("html").AttrOr("data-mode", ""))
	assert.Empty(t, get("/appearance/quick.css", otherCookie).Body.String())

	var stamp struct {
		Stamp string   `json:"stamp"`
		Links []string `json:"links"`
	}
	require.NoError(t, json.Unmarshal(get("/appearance/stamp", ownerCookie).Body.Bytes(), &stamp))
	assert.Equal(t, links, stamp.Links)
	assert.Equal(t, html.AttrOr("data-appearance-stamp", stamp.Stamp), stamp.Stamp)
	require.NoError(t, store.WriteFile(own, services.AppearanceSnippets, []byte(".a {} .b {}"), "off.css"))
	require.NoError(t, appearance.SetSnippets(t.Context(), owner.ID, []string{"off.css"}))
	var moved struct {
		Stamp string   `json:"stamp"`
		Links []string `json:"links"`
	}
	require.NoError(t, json.Unmarshal(get("/appearance/stamp", ownerCookie).Body.Bytes(), &moved))
	assert.NotEqual(t, stamp.Stamp, moved.Stamp, "a change to the look moves its stamp")
	require.Len(t, moved.Links, 3)
	require.NoError(t, json.Unmarshal(get("/appearance/stamp", otherCookie).Body.Bytes(), &moved))
	assert.Empty(t, moved.Links)

	// An error's page stands in the bare layout, and carries its user's look too.
	missing := get("/link/00000000-0000-0000-0000-000000000000", ownerCookie)
	require.Equal(t, http.StatusNotFound, missing.Code)
	assert.True(t, missing.Document().Find("html").HasClass("theme-dark"))
	assert.Len(t, linksOf(missing), 3)
}

// It needs the database: on the desktop a page names where it asks whether a file changed under it.
func TestAppearance_TheDesktopsPageWatchesItsFiles(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	require.NoError(t, c.Appearance.WriteFile(c.Appearance.Shared(), services.AppearanceSnippets, []byte(".a {}"), "wide.css"))
	require.NoError(t, c.Repository.AppearanceRepository.SetSnippets(t.Context(), c.LocalUser.ID, []string{"wide.css"}))

	page := tests.NewRequest(t, router, lookPage).Do()
	require.Equal(t, http.StatusOK, page.Code)
	html := page.Document().Find("html")
	assert.Equal(t, "/appearance/stamp", html.AttrOr("data-appearance-watch", ""))
	assert.NotEmpty(t, html.AttrOr("data-appearance-stamp", ""))
	assert.Equal(t, 1, page.Document().Find("head link[data-appearance]").Length())
	assert.Equal(t, http.StatusOK, tests.NewRequest(t, router, "/appearance/snippet/wide.css").Do().Code, "the desktop's one user owns the installation's files")
}

// It needs the database and writes into a temporary data folder: the stylesheet of swatches colours the
// themes its user may use — their own and the installation's — from plain colours alone, and no other user's.
func TestAppearanceFiles_SwatchesAreOfTheUsersOwnThemes(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	get := func(path string, cookie *http.Cookie) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	store, own := c.Appearance, c.Appearance.Own(owner.UUID)
	// The colours are ones no shipped theme has, so the test holds whichever themes the program ships.
	require.NoError(t, store.WriteFile(own, services.AppearanceThemes, []byte(".theme-dark { --color-surface: #0a0b0c; --color-accent: var(--x); }"), "Private Theme", services.ThemeStylesheet))
	require.NoError(t, store.WriteFile(own, services.AppearanceThemes, []byte(".theme-dark { --color-surface: #bad000; background: url(//example.com/a.png); }"), "Remote", services.ThemeStylesheet))
	require.NoError(t, store.WriteFile(store.Shared(), services.AppearanceThemes, []byte(".theme-light { --color-surface: #fedcba; }"), "Office", services.ThemeStylesheet))
	// The owner's own theme of the installation's name stands before the installation's.
	require.NoError(t, store.WriteFile(own, services.AppearanceThemes, []byte(".theme-light { --color-surface: #abcdef; }"), "Office", services.ThemeStylesheet))

	mine := get("/appearance/swatches.css", signIn(t, c, owner))
	require.Equal(t, http.StatusOK, mine.Code)
	assert.Equal(t, typeCSS, mine.Header().Get("Content-Type"))
	assert.Contains(t, mine.Body.String(), ".theme-dark .lw-swatch[data-theme=\"Private Theme\"] {\n  --swatch-surface: #0a0b0c;\n}\n", "a value that is no plain colour is left out")
	assert.Contains(t, mine.Body.String(), ".theme-light .lw-swatch[data-theme=\"Office\"] {\n  --swatch-surface: #abcdef;\n}\n")
	assert.NotContains(t, mine.Body.String(), "#fedcba", "the installation's theme of the same name stands behind the user's own")
	assert.NotContains(t, mine.Body.String(), "Remote", "a theme the scanner refuses gives no swatch")
	assert.NotContains(t, mine.Body.String(), "#bad000")
	require.NoError(t, services.ScanCSS(mine.Body.String()))

	theirs := get("/appearance/swatches.css", signIn(t, c, other))
	require.Equal(t, http.StatusOK, theirs.Code)
	assert.Contains(t, theirs.Body.String(), ".theme-light .lw-swatch[data-theme=\"Office\"] {\n  --swatch-surface: #fedcba;\n}\n")
	assert.NotContains(t, theirs.Body.String(), "Private Theme", "another user's theme gives this one no swatch")
	assert.NotContains(t, theirs.Body.String(), "#abcdef")
	assert.Equal(t, http.StatusUnauthorized, tests.NewRequest(t, router, "/appearance/swatches.css").Host(serverHost).Do().Code)
}
