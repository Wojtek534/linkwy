package handlers

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// seeded is a small library of one user: the objects the shell's addresses name.
type seeded struct {
	root, child, trashed *ent.Catalog
	tag                  *ent.Tag
	workspace            *ent.Workspace
	onBoard, loose       *ent.Workpod
	link, note           *ent.Document
}

// seed makes the library of the user: a catalog under a catalog and one in the Trash, a tag, a workspace with
// a workpod on its board, a workpod on none, a link and a note.
func seed(t *testing.T, c *services.Container, owner *ent.User) seeded {
	t.Helper()
	ctx := t.Context()
	var s seeded
	var err error
	s.root, err = c.ORM.Catalog.Create().SetUser(owner).SetName("Movies").SetColor(domain.ColorRed).Save(ctx)
	require.NoError(t, err)
	s.child, err = c.ORM.Catalog.Create().SetUser(owner).SetName("Documentaries").SetParent(s.root).SetLevel(1).Save(ctx)
	require.NoError(t, err)
	s.trashed, err = c.ORM.Catalog.Create().SetUser(owner).SetName("Old").SetCatalogState(domain.CatalogStateDeleted).Save(ctx)
	require.NoError(t, err)
	s.tag, err = c.ORM.Tag.Create().SetUser(owner).SetName("Reading").SetColor(domain.ColorBlue).Save(ctx)
	require.NoError(t, err)
	s.workspace, err = c.ORM.Workspace.Create().SetUser(owner).SetName("Work").Save(ctx)
	require.NoError(t, err)
	s.onBoard, err = c.ORM.Workpod.Create().SetUser(owner).SetName("Release").Save(ctx)
	require.NoError(t, err)
	require.NoError(t, c.ORM.WorkpodToWorkspace.Create().SetWorkpod(s.onBoard).SetWorkspace(s.workspace).Exec(ctx))
	s.loose, err = c.ORM.Workpod.Create().SetUser(owner).Save(ctx)
	require.NoError(t, err)
	s.link, err = c.ORM.Document.Create().SetUser(owner).SetDocumentType(domain.DocumentTypeLink).SetTitle("The Go Blog").SetURL("https://go.dev/blog/").Save(ctx)
	require.NoError(t, err)
	s.note, err = c.ORM.Document.Create().SetUser(owner).SetDocumentType(domain.DocumentTypeNote).SetTitle("Ideas").Save(ctx)
	require.NoError(t, err)
	return s
}

// texts returns the text of each element the selection holds, trimmed, or nil where it holds none.
func texts(selection *goquery.Selection) []string {
	if selection.Length() == 0 {
		return nil
	}
	return selection.Map(func(_ int, element *goquery.Selection) string { return strings.TrimSpace(element.Text()) })
}

// assertFrame checks what every page of the app must carry, whatever it shows: one H1 that the title repeats,
// the word to crawlers, the landmarks with their names, a label on every input, the line of the site's pages,
// and nothing inline. It returns the page's own addresses that its links lead to.
func assertFrame(t *testing.T, document *goquery.Document, wantTitle string) []string {
	t.Helper()
	assert.Equal(t, []string{wantTitle}, texts(document.Find("h1")), "one H1 a page, and it names the page")
	assert.Equal(t, 1, document.Find("main h1").Length(), "the H1 stands in the main content")
	assert.Equal(t, wantTitle+" | Linkwy", document.Find("title").Text())
	assert.Equal(t, "en", document.Find("html").AttrOr("lang", ""))
	assert.Equal(t, "noindex", document.Find(`meta[name="robots"]`).AttrOr("content", ""))

	assert.Equal(t, 1, document.Find("main#main").Length())
	assert.Equal(t, "#main", document.Find("body a").First().AttrOr("href", ""), "the first link skips to the content")
	assert.Equal(t, 1, document.Find("aside[aria-label]").Length(), "the sidebar is named")
	assert.Equal(t, 1, document.Find("footer").Length())
	assert.NotZero(t, document.Find("nav").Length())
	assert.Zero(t, document.Find("nav:not([aria-label])").Length(), "every navigation is named")
	document.Find("input:not([type=hidden]), select, textarea").Each(func(_ int, control *goquery.Selection) {
		id := control.AttrOr("id", "")
		labelled := control.AttrOr("aria-label", "") != "" || control.Closest("label").Length() > 0 ||
			(id != "" && document.Find(`label[for="`+id+`"]`).Length() > 0)
		assert.True(t, labelled, "the input %q has no label", id)
	})

	site := document.Find("footer nav a")
	assert.Equal(t, []string{"About", "Contact", "Disclaimer", "Terms of Service", "Privacy Policy"}, texts(site))
	site.Each(func(_ int, link *goquery.Selection) {
		assert.True(t, strings.HasPrefix(link.AttrOr("href", ""), "https://linkwy.com/"))
	})
	assert.Zero(t, document.Find("script:not([src]), script:not([nonce]), style, [style]").Length(), "nothing inline")

	var own []string
	document.Find(`a[href^="/"]`).Each(func(_ int, link *goquery.Selection) {
		own = append(own, link.AttrOr("href", ""))
	})
	return own
}

// It needs the database: every address of the page map must answer as its frame — its heading, its place
// marked in the sidebar, the words that say what belongs here — and every link of every page must lead to a
// page, with no redirect on the way.
func TestShell_EveryAddressAnswers(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	s := seed(t, c, c.LocalUser)
	catalog, tag := "/library/catalog/"+s.child.UUID.String(), "/library/tag/"+s.tag.UUID.String()

	pages := []struct {
		path        string
		wantTitle   string
		wantCurrent string   // the sidebar's marked place; empty where the page is no place of it
		wantTrail   []string // the trail above the title; nil where the page has no parent
		wantTab     string   // the open tab; empty where the page has one view
		wantWords   string   // the title of what the body says
		wantSource  string   // the source of the list of links and notes; empty where the page lists none
		wantRows    []string // the names of the rows of that list, in its order; nil where it is empty
	}{
		{path: "/dashboard", wantTitle: "Dashboard", wantCurrent: "Dashboard"},
		{path: "/library", wantTitle: "All items", wantCurrent: "All items", wantRows: []string{"Ideas", "The Go Blog"}, wantSource: "all"},
		{path: "/library?type=link", wantTitle: "Links", wantCurrent: "Links", wantRows: []string{"The Go Blog"}, wantSource: "links"},
		{path: "/library?type=note", wantTitle: "Notes", wantCurrent: "Notes", wantRows: []string{"Ideas"}, wantSource: "notes"},
		{path: "/library?without_tags=1", wantTitle: "Without tags", wantCurrent: "Without tags", wantRows: []string{"Ideas", "The Go Blog"}, wantSource: "without-tags"},
		{path: "/library?without_tags=1&type=note", wantTitle: "Without tags", wantCurrent: "Without tags", wantRows: []string{"Ideas", "The Go Blog"}, wantSource: "without-tags"},
		{path: "/library/recently-used", wantTitle: "Recently used", wantCurrent: "Recently used", wantSource: "recent-used", wantWords: "No recently used links"},
		{path: "/library/recently-added", wantTitle: "Recently added", wantCurrent: "Recently added", wantSource: "recent-added", wantRows: []string{"Ideas", "The Go Blog"}},
		{path: "/library/unsorted", wantTitle: "Unsorted", wantCurrent: "Unsorted", wantRows: []string{"Ideas", "The Go Blog"}, wantSource: "unsorted"},
		{path: "/library/trash", wantTitle: "Trash", wantCurrent: "Trash", wantWords: "The Trash is empty"},
		{path: "/library/catalog/" + s.root.UUID.String(), wantTitle: "Movies", wantCurrent: "Movies", wantTrail: []string{"All catalogs", "Movies"}, wantTab: "Items", wantRows: []string{"Documentaries"}, wantSource: "catalog-" + s.root.UUID.String()},
		{path: catalog, wantTitle: "Documentaries", wantCurrent: "Documentaries", wantTrail: []string{"All catalogs", "Movies", "Documentaries"}, wantTab: "Items", wantWords: "No items in this catalog yet", wantSource: "catalog-" + s.child.UUID.String()},
		{path: catalog + "?tab=rules", wantTitle: "Documentaries", wantCurrent: "Documentaries", wantTrail: []string{"All catalogs", "Movies", "Documentaries"}, wantTab: "Rules", wantWords: "No rules yet"},
		{path: tag, wantTitle: "Reading", wantCurrent: "Reading", wantTrail: []string{"All items", "Reading"}, wantTab: "Items", wantWords: "Nothing carries this tag yet", wantSource: "tag-" + s.tag.UUID.String()},
		{path: tag + "?tab=rules", wantTitle: "Reading", wantCurrent: "Reading", wantTrail: []string{"All items", "Reading"}, wantTab: "Rules", wantWords: "No rules yet"},
		{path: "/link/" + s.link.UUID.String(), wantTitle: "The Go Blog", wantTrail: []string{"All items", "The Go Blog"}, wantTab: "Details"},
		{path: "/note/" + s.note.UUID.String(), wantTitle: "Ideas", wantTrail: []string{"All items", "Ideas"}},
		{path: "/link/new", wantTitle: "New link"},
		{path: "/note/new", wantTitle: "New note"},
		{path: "/catalog/new", wantTitle: "New catalog"},
		{path: "/workpod/new", wantTitle: "New workpod"},
		{path: "/workspace/new", wantTitle: "New workspace"},
		{path: "/workspace/" + s.workspace.UUID.String(), wantTitle: "Work", wantCurrent: "Work"},
		{path: "/workpod", wantTitle: "All workpods", wantCurrent: "All workpods"},
		{path: "/workpod/" + s.onBoard.UUID.String(), wantTitle: "Release", wantCurrent: "Release", wantTrail: []string{"All workpods", "Release"}, wantWords: "No items in this workpod yet", wantSource: "workpod-" + s.onBoard.UUID.String()},
		{path: "/workpod/" + s.loose.UUID.String(), wantTitle: "Untitled workpod", wantTrail: []string{"All workpods", "Untitled workpod"}, wantWords: "No items in this workpod yet", wantSource: "workpod-" + s.loose.UUID.String()},
		{path: "/settings/account", wantTitle: "Settings", wantCurrent: "Settings", wantTab: "Account"},
		{path: "/settings/appearance", wantTitle: "Appearance", wantCurrent: "Settings", wantTab: "Appearance"},
		{path: "/settings/tags", wantTitle: "Tags", wantCurrent: "Settings", wantTab: "Tags"},
		{path: "/settings/rules", wantTitle: "Rules", wantCurrent: "Settings", wantTab: "Rules", wantWords: "No rules yet"},
		{path: "/settings/import-export", wantTitle: "Import & export", wantWords: "No backups yet", wantCurrent: "Settings", wantTab: "Import & export"},
		{path: "/settings/services", wantTitle: "Services", wantCurrent: "Settings", wantTab: "Services"},
		{path: "/settings/api-keys", wantTitle: "API keys", wantCurrent: "Settings", wantTab: "API keys", wantWords: "No API keys yet"},
		{path: "/admin/trusted-domain", wantTitle: "Trusted domains", wantCurrent: "Trusted domains", wantWords: "No changes to the trusted sites"},
		{path: "/admin/task", wantTitle: "Tasks", wantCurrent: "Tasks", wantTab: "Running", wantWords: "No running tasks"},
	}
	linked := map[string]bool{}
	for _, tt := range pages {
		t.Run(tt.path, func(t *testing.T) {
			response := tests.NewRequest(t, router, tt.path).Do()
			require.Equal(t, http.StatusOK, response.Code)
			document := response.Document()
			for _, address := range assertFrame(t, document, tt.wantTitle) {
				linked[address] = true
			}

			var current []string
			if tt.wantCurrent != "" {
				current = []string{tt.wantCurrent}
			}
			marked := document.Find(`.lw-sidebar [aria-current="page"] [data-part="label"]`)
			assert.Equal(t, current, texts(marked), "the sidebar marks the open page's place, and no other")
			assert.Equal(t, tt.wantTrail, texts(document.Find(`main nav[aria-label="Breadcrumb"] li`)))
			assert.Equal(t, tt.wantTrail == nil, document.Find(`main nav[aria-label="Breadcrumb"]`).Length() == 0)
			if tt.wantTrail != nil {
				assert.Equal(t, tt.wantTitle, strings.TrimSpace(document.Find(`main nav[aria-label="Breadcrumb"] [aria-current="page"]`).Text()), "the trail ends on the page, which is no link")
			}
			if tt.wantTab == "" {
				assert.Zero(t, document.Find("main .lw-tabs").Length())
			} else {
				assert.Equal(t, []string{tt.wantTab}, texts(document.Find(`main .lw-tabs [aria-current="page"] [data-part="label"]`)))
				// A catalog's and a tag's views are a segmented control on the heading's row; Settings keeps its
				// tabs under the heading.
				segmented := document.Find(`main .lw-heading [data-part="actions"] nav.lw-tabs[data-variant="segmented"]`)
				assert.Equal(t, strings.HasPrefix(tt.path, "/library/"), segmented.Length() == 1, "the views stand on the heading's row")
			}
			// Every page of the app opens under the tab bar, which the script draws from what the browser keeps:
			// the server gives it the open page's title, and the title bar the list of the tabs at phone width.
			// The admin area has neither.
			open := document.Find(`.lw-shell > [data-part="column"] > nav#tabbar.lw-tabbar[data-tabbar][aria-label="Open tabs"][hidden] + main`)
			phone := document.Find(`.lw-titlebar details.lw-dropdown[data-part="tabs"][data-tabbar-menu="tabbar"][hidden]`)
			if strings.HasPrefix(tt.path, "/admin/") {
				assert.Zero(t, document.Find(".lw-tabbar, [data-tabbar-menu]").Length())
			} else {
				require.Equal(t, 1, open.Prev().Length())
				assert.Equal(t, tt.wantTitle, open.Prev().AttrOr("data-tab-title", ""))
				assert.Equal(t, "/library", open.Prev().Find(`a[data-part="new"][aria-label="New tab"]`).AttrOr("href", ""))
				assert.Zero(t, open.Prev().Find(`ul[data-part="tabs"] > li`).Length(), "the server prints no tab")
				assert.Equal(t, 1, phone.Length())
			}
			if tt.path == "/dashboard" {
				assert.Equal(t, 2, document.Find("main .lw-panel").Length())
				return
			}
			if tt.wantWords == "" {
				assert.Zero(t, document.Find("main .lw-emptystate").Length())
			} else {
				assert.Equal(t, []string{tt.wantWords}, texts(document.Find(`main .lw-emptystate [data-part="title"]`)))
			}
			// A page that lists links and notes has the list of its source, the bar that sets the list's display
			// and shows the pane. Other pages can still open a task in the empty column.
			list := document.Find(`main section.lw-library[data-library][data-mode="headlines"]`)
			if tt.wantSource == "" {
				assert.Zero(t, list.Length()+document.Find(".lw-librarybar").Length())
				assert.Equal(t, !strings.HasPrefix(tt.path, "/admin/"), document.Find("#pane[data-pane][hidden] > [data-pane-region]:empty").Length() == 1)
				return
			}
			require.Equal(t, 1, list.Length())
			assert.Equal(t, tt.wantSource, list.AttrOr("data-source", ""))
			assert.Equal(t, tt.wantTitle, list.AttrOr("aria-label", ""))
			assert.Equal(t, tt.wantRows, texts(list.Find(`[data-row] [data-part="name"]`)))
			assert.Equal(t, "#pane-region", list.AttrOr("data-pane-target", ""))
			bar := document.Find(`main .lw-librarybar[data-library-bar="` + list.AttrOr("id", "") + `"]`)
			assert.Equal(t, []string{"Headlines", "List", "Cards"}, texts(bar.Find(`[data-part="mode"]`)))
			assert.Equal(t, "headlines", bar.Find("input[checked]").AttrOr("value", ""))
			destination := bar.Find(`[data-destination="pane"][role="radiogroup"]`)
			assert.Equal(t, []string{"Pane", "Page"}, texts(destination.Find("label")))
			assert.Equal(t, "pane", destination.Find(`input[checked][aria-controls="pane"]`).AttrOr("value", ""))
			column := document.Find(`.lw-shell > #pane[data-pane][hidden]`)
			require.Equal(t, 1, column.Length(), "the pane's column stands beside the page, shut")
			assert.Equal(t, 1, column.Find(`#pane-region[data-pane-region]:empty`).Length())
			assert.Equal(t, "Select an item to see its details.", strings.TrimSpace(column.Find("p").Text()))
		})
	}

	t.Run("every link of every page leads to a page", func(t *testing.T) {
		require.NotEmpty(t, linked)
		var asked []string
		for address := range linked {
			if strings.HasPrefix(address, "/static/") {
				continue
			}
			// Each is asked from a sender of its own: a list links every order it has, more than one sender may ask at once.
			sender := fmt.Sprintf("192.0.2.%d:1234", len(asked)%250+2)
			asked = append(asked, address)
			assert.Equal(t, http.StatusOK, tests.NewRequest(t, router, address).From(sender).Do().Code, "the link to %s", address)
		}
		for _, want := range []string{"/dashboard", "/library", "/library/unsorted", "/library/trash", "/library?type=link", "/library?type=note", "/library?without_tags=1", "/workpod", "/settings/account", "/settings/import-export", "/admin/task", "/link/new", "/note/new", "/catalog/new", "/workpod/new", "/workspace/new", catalog, tag, catalog + "?tab=rules"} {
			found := linked[want]
			if strings.HasSuffix(want, "/new") {
				for path := range linked {
					if strings.HasPrefix(path, want+"?add=1&") {
						found = true
						break
					}
				}
			}
			assert.True(t, found, "no page links %s", want)
		}
	})

	t.Run("the tab bar carries what the script draws a tab from", func(t *testing.T) {
		bar := tests.NewRequest(t, router, tag).Do().Document().Find("nav#tabbar")
		require.Equal(t, 1, bar.Length())
		assert.Equal(t, "tag", bar.AttrOr("data-tab-icon", ""))
		assert.Equal(t, "blue", bar.AttrOr("data-tab-color", ""))
		assert.Equal(t, 1, bar.Find(`template[data-part="template"]`).Length(), "the tab the script copies")
		icons := bar.Find(`template[data-part="icons"] > [data-part="icon"]`).Map(func(_ int, icon *goquery.Selection) string {
			return icon.AttrOr("data-icon", "")
		})
		assert.Equal(t, []string{"catalog", "tag", "workspace", "workpod", "link", "note"}, icons)
		_, ok := tests.NewRequest(t, router, "/settings/account").Do().Document().Find("nav#tabbar").Attr("data-tab-icon")
		assert.False(t, ok, "a page with no icon gives none")
	})

	t.Run("an empty catalog or tag leads to its rules", func(t *testing.T) {
		for _, place := range []string{catalog, tag} {
			action := tests.NewRequest(t, router, place).Do().Document().Find(`main .lw-emptystate [data-part="action"] a.lw-button[data-variant="neutral"][href]`)
			assert.Equal(t, []string{"Add a rule " + place + "?tab=rules"}, action.Map(func(_ int, link *goquery.Selection) string {
				return strings.TrimSpace(link.Text()) + " " + link.AttrOr("href", "")
			}))
		}
	})

	t.Run("the level of the open catalog stands open, and no other", func(t *testing.T) {
		document := tests.NewRequest(t, router, catalog).Do().Document()
		level := document.Find("#catalog-" + s.root.UUID.String() + "-children")
		require.Equal(t, 1, level.Length())
		_, hidden := level.Attr("hidden")
		assert.False(t, hidden)
		board := document.Find("#workspace-" + s.workspace.UUID.String() + "-children")
		require.Equal(t, 1, board.Length())
		_, hidden = board.Attr("hidden")
		assert.True(t, hidden)
		assert.Zero(t, document.Find(`.lw-sidebar a[href="/library/catalog/`+s.trashed.UUID.String()+`"]`).Length(), "what waits in the Trash is no place")
	})

	t.Run("the Add menu and the phone's frame", func(t *testing.T) {
		things := []string{"New link /link/new", "New note /note/new", "New catalog /catalog/new", "New workpod /workpod/new", "New workspace /workspace/new", "New tag /tag/new", "Import /import"}
		entries := func(menu *goquery.Selection) []string {
			return menu.Find("a").Map(func(_ int, link *goquery.Selection) string {
				href, err := url.Parse(link.AttrOr("href", ""))
				require.NoError(t, err)
				if href.Path != "/import" {
					assert.Equal(t, catalog, href.Query().Get("back"))
					assert.Equal(t, "1", href.Query().Get("add"))
					if href.Path == "/link/new" || href.Path == "/note/new" {
						assert.Equal(t, s.child.UUID.String(), href.Query().Get("catalog"))
					}
				}
				return strings.TrimSpace(link.Text()) + " " + href.Path
			})
		}
		document := tests.NewRequest(t, router, catalog).Do().Document()
		add := document.Find(`.lw-titlebar [data-part="add"] .lw-dropdown`)
		assert.Equal(t, "accent", add.Find("summary").AttrOr("data-variant", ""))
		assert.Equal(t, []string{"plus", "dropdown-arrow"}, add.Find(`summary > [data-part="icon"] svg`).Map(func(_ int, icon *goquery.Selection) string {
			return icon.AttrOr("data-icon", "")
		}), "Add keeps its plus beside its arrow, so the folded sidebar shows the plus")
		assert.Equal(t, things, entries(add))

		// The title bar opens the sidebar as a drawer, which its own button closes; the bar at the foot leads to
		// Library and the Dashboard, makes things, and opens the drawer on the two groups that stand in it.
		assert.Equal(t, []string{"Dashboard", "All catalogs"}, texts(document.Find(`#sidebar [data-separator-after] [data-part="link"] [data-part="label"]`)))
		opener := document.Find(`.lw-shell > header button[data-drawer-open][aria-controls="sidebar"][aria-expanded="false"]`)
		assert.Equal(t, "Open the menu", opener.AttrOr("aria-label", ""))
		assert.Equal(t, 1, document.Find(`.lw-shell > header a[data-part="brand"][href="https://linkwy.com/"]`).Length())
		assert.Equal(t, "Close the menu", document.Find(`.lw-shell > #sidebar button[data-drawer-close]`).AttrOr("aria-label", ""))
		assert.Equal(t, 1, document.Find(`.lw-shell > [data-drawer-close]:not(button)`).Length(), "a press beside the drawer closes it")
		bar := document.Find(`.lw-shell > nav.lw-bottombar[aria-label="Phone navigation"]`)
		require.Equal(t, 1, bar.Length())
		places := bar.ChildrenFiltered(`a[data-part="item"]`).Map(func(_ int, link *goquery.Selection) string {
			return strings.TrimSpace(link.Text()) + " " + link.AttrOr("href", "")
		})
		assert.Equal(t, []string{"Library /library", "Dashboard /dashboard", "Catalogs /library/catalog", "Workspaces #sidebar-workspaces"}, places)
		assert.Equal(t, []string{"Catalogs"}, texts(bar.ChildrenFiltered(`a[aria-current="page"]`)), "a catalog keeps Catalogs active")
		assert.Equal(t, things, entries(bar.Find(`[data-part="add"] .lw-dropdown`)))
		for _, group := range []string{"#sidebar-catalogs", "#sidebar-workspaces"} {
			assert.Equal(t, 1, document.Find(".lw-sidebar section"+group).Length(), "the bar leads to %s, which the sidebar has", group)
		}

		// The admin area has its sidebar alone: the drawer, and no bar at the foot.
		area := tests.NewRequest(t, router, "/admin/task").Do().Document()
		assert.Equal(t, 1, area.Find(`.lw-shell > header button[data-drawer-open]`).Length())
		assert.Zero(t, area.Find(".lw-bottombar").Length())
		assert.Zero(t, area.Find(`.lw-titlebar [data-part="add"]`).Length())
	})

	t.Run("a link's page shows its address", func(t *testing.T) {
		document := tests.NewRequest(t, router, "/link/"+s.link.UUID.String()).Do().Document()
		assert.Equal(t, "noopener noreferrer", document.Find(`main a[href="https://go.dev/blog/"]`).AttrOr("rel", ""))
	})

	t.Run("what a user wrote is printed as text, and an address that runs a script as none", func(t *testing.T) {
		const markup = `<img src=x onerror=alert(1)>`
		hostile, err := c.ORM.Document.Create().SetUser(c.LocalUser).SetDocumentType(domain.DocumentTypeLink).SetTitle(markup).SetURL("javascript:alert(1)").Save(t.Context())
		require.NoError(t, err)
		require.NoError(t, c.ORM.Catalog.Create().SetUser(c.LocalUser).SetName(markup).Exec(t.Context()))
		response := tests.NewRequest(t, router, "/link/"+hostile.UUID.String()).Do()
		require.Equal(t, http.StatusOK, response.Code)
		document := response.Document()
		assert.Equal(t, markup, document.Find("h1").Text())
		assert.Zero(t, document.Find("main img, aside img").Length())
		assert.Zero(t, document.Find(`a[href^="javascript:"]`).Length())
		assert.NotContains(t, response.Body.String(), "<img src=x")
	})
}

// It needs the database: an address that leads on answers with where, one that names nothing of its user's
// with 404, and one that asks for a list or a view the page lacks with 400.
func TestShell_AddressesThatAreNoPage(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	s := seed(t, c, c.LocalUser)
	const nobody = "01a23273-7974-7250-a0ab-46e7adc23f98"

	answers := []struct {
		path         string
		wantStatus   int
		wantLocation string
	}{
		{path: "/", wantStatus: http.StatusFound, wantLocation: "/library"},
		{path: "/settings", wantStatus: http.StatusFound, wantLocation: "/settings/account"},
		{path: "/admin", wantStatus: http.StatusFound, wantLocation: "/admin/task"},
		{path: "/library/catalog/" + nobody, wantStatus: http.StatusNotFound},
		{path: "/library/catalog/not-a-uuid", wantStatus: http.StatusNotFound},
		{path: "/library/catalog/" + s.trashed.UUID.String(), wantStatus: http.StatusNotFound},
		{path: "/library/tag/" + nobody, wantStatus: http.StatusNotFound},
		{path: "/library/tag/" + s.root.UUID.String(), wantStatus: http.StatusNotFound},
		{path: "/link/" + nobody, wantStatus: http.StatusNotFound},
		{path: "/link/" + s.note.UUID.String(), wantStatus: http.StatusNotFound},
		{path: "/note/" + s.link.UUID.String(), wantStatus: http.StatusNotFound},
		{path: "/note/not-a-uuid", wantStatus: http.StatusNotFound},
		{path: "/workspace/" + nobody, wantStatus: http.StatusNotFound},
		{path: "/workpod/" + nobody, wantStatus: http.StatusNotFound},
		{path: "/workpod/" + s.workspace.UUID.String(), wantStatus: http.StatusNotFound},
		{path: "/settings/plan", wantStatus: http.StatusNotFound},
		{path: "/admin/user", wantStatus: http.StatusNotFound},
		{path: "/robots.txt", wantStatus: http.StatusNotFound},
		{path: "/library?type=header", wantStatus: http.StatusBadRequest},
		{path: "/library/catalog/" + s.root.UUID.String() + "?tab=items", wantStatus: http.StatusBadRequest},
		{path: "/library/tag/" + s.tag.UUID.String() + "?tab=settings", wantStatus: http.StatusBadRequest},
	}
	for _, tt := range answers {
		t.Run(tt.path, func(t *testing.T) {
			response := tests.NewRequest(t, router, tt.path).Do()
			assert.Equal(t, tt.wantStatus, response.Code)
			assert.Equal(t, tt.wantLocation, response.Header().Get("Location"))
			if tt.wantStatus >= http.StatusBadRequest {
				document := response.Document()
				assert.Equal(t, 1, document.Find("h1").Length())
				assert.Equal(t, "noindex", document.Find(`meta[name="robots"]`).AttrOr("content", ""))
			}
		})
	}

	missing := tests.NewRequest(t, router, "/no-such-page").Do().Document()
	assert.Equal(t, []string{"All items", "Dashboard"}, texts(missing.Find(`nav[aria-label="Ways on"] a`)), "a page that was not found shows the ways on")
	refused := tests.NewRequest(t, router, "/library?type=header").Do().Document()
	assert.Zero(t, refused.Find(`nav[aria-label="Ways on"]`).Length())
}

// It needs the database: on a server a library is its user's own, the admin area an administrator's, and no
// page anybody's to index.
func TestShell_OnAServer(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	member, err := c.ORM.User.Create().SetEmail("member@example.com").SetIsFirstLogin(false).Save(t.Context())
	require.NoError(t, err)
	admin := enrolledAdmin(t, c)
	memberCookie, adminCookie := signIn(t, c, member), signIn(t, c, admin)
	s := seed(t, c, admin)
	get := func(path string, cookie *http.Cookie) *tests.Response {
		request := tests.NewRequest(t, router, path).Host(serverHost)
		if cookie != nil {
			request.Cookie(cookie)
		}
		return request.Do()
	}

	robots := get("/robots.txt", nil)
	require.Equal(t, http.StatusOK, robots.Code, "a crawler is answered before anybody signs in")
	assert.Equal(t, "User-agent: *\nDisallow: /\n", robots.Body.String())
	assert.True(t, strings.HasPrefix(robots.Header().Get("Content-Type"), "text/plain"))

	for _, path := range []string{"/library", "/dashboard", "/settings/account", "/admin/task", "/workpod"} {
		assert.Equal(t, http.StatusUnauthorized, get(path, nil).Code, "%s without a session", path)
	}

	// The administrator: the whole area, the users' page among it, and the way in from the sidebar.
	users := get("/admin/user", adminCookie)
	require.Equal(t, http.StatusOK, users.Code)
	document := users.Document()
	assertFrame(t, document, "Users")
	assert.Equal(t, []string{"Back to the app", "Users", "Trusted domains", "Tasks"}, texts(document.Find(`.lw-sidebar [data-part="link"] [data-part="label"]`)))
	assert.Equal(t, []string{"Users"}, texts(document.Find(`.lw-sidebar [aria-current="page"] [data-part="label"]`)))
	assert.Equal(t, "admin", document.Find(".lw-sidebar").AttrOr("data-variant", ""))
	own := get("/library/catalog/"+s.child.UUID.String(), adminCookie)
	require.Equal(t, http.StatusOK, own.Code)
	assert.Equal(t, 1, own.Document().Find(`a[href="/admin/task"]`).Length())
	foot := own.Document().Find(`.lw-sidebar [data-part="foot"]`)
	assert.Equal(t, []string{"Settings", "Admin"}, texts(foot.Find(`[data-part="foot-row"] > a`)))
	assert.Equal(t, 1, foot.Find(`a[href="/settings/account"]`).Length())
	assert.Equal(t, 1, foot.Find(`form[action="/sign-out"]`).Length())

	// Another account: none of the area, no way in, and nothing of the administrator's library.
	for _, path := range []string{"/admin", "/admin/user", "/admin/trusted-domain", "/admin/task"} {
		assert.Equal(t, http.StatusForbidden, get(path, memberCookie).Code, "%s as a member", path)
	}
	library := get("/library", memberCookie)
	require.Equal(t, http.StatusOK, library.Code)
	document = library.Document()
	assertFrame(t, document, "All items")
	assert.Zero(t, document.Find(`a[href^="/admin"]`).Length())
	assert.Equal(t, 1, document.Find(`.lw-sidebar [data-part="foot"] a[href="/settings/account"]`).Length())
	assert.Equal(t, 1, document.Find(`.lw-sidebar [data-part="foot"] form[action="/sign-out"]`).Length())
	assert.Zero(t, document.Find(`.lw-sidebar [data-part="link"][href^="/library/catalog/"], .lw-sidebar [data-part="link"][href^="/library/tag/"], .lw-sidebar [data-part="link"][href^="/workspace/"]`).Length())
	for _, path := range []string{
		"/library/catalog/" + s.child.UUID.String(), "/library/tag/" + s.tag.UUID.String(), "/link/" + s.link.UUID.String(),
		"/note/" + s.note.UUID.String(), "/workspace/" + s.workspace.UUID.String(), "/workpod/" + s.onBoard.UUID.String(),
	} {
		assert.Equal(t, http.StatusNotFound, get(path, memberCookie).Code, "%s as another user", path)
	}
}

func TestFilterOf_ReadsTheQuery(t *testing.T) {
	cases := []struct {
		name   string
		query  string
		want   libraryFilter
		wantOK bool
	}{
		{name: "no query", query: "", want: filterAll, wantOK: true},
		{name: "links", query: "type=link", want: filterLinks, wantOK: true},
		{name: "notes", query: "type=note", want: filterNotes, wantOK: true},
		{name: "without tags", query: "without_tags=1", want: filterWithoutTags, wantOK: true},
		{name: "without tags before a type", query: "type=link&without_tags=1", want: filterWithoutTags, wantOK: true},
		{name: "a switch that is off", query: "without_tags=0", want: filterAll, wantOK: true},
		{name: "a header is no list", query: "type=header", wantOK: false},
		{name: "a type nobody has", query: "type=video", wantOK: false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			query, err := url.ParseQuery(tt.query)
			require.NoError(t, err)
			got, ok := filterOf(query)
			assert.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.want, got)
			if ok {
				assert.Equal(t, "/library"+map[bool]string{true: "?" + got.query, false: ""}[got.query != ""], got.address("/library"))
			}
		})
	}
}
