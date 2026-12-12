package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// sameOrigin is the word a browser sends with a form of the app's own page, which is what lets a POST through.
const sameOrigin = "same-origin"

// post sends a form to the desktop edition as the app's own page sends it.
func post(t *testing.T, router http.Handler, path string, values url.Values) *tests.Response {
	t.Helper()
	return tests.NewRequest(t, router, path).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
}

// newLink saves a link of the user's as a fetch left it: named, of a site, and no longer waiting.
func newLink(t *testing.T, c *services.Container, owner *ent.User, title, address string) *ent.Document {
	t.Helper()
	site := domain.SiteOf(address)
	link, err := c.ORM.Document.Create().SetUser(owner).SetDocumentType(domain.DocumentTypeLink).
		SetTitle(title).SetURL(address).SetDomain(site).SetDocumentState(domain.DocumentStateActive).Save(t.Context())
	require.NoError(t, err)
	return link
}

// It needs the database: a link is saved from its address alone and its page waits for the fetch; an address
// that is none, or is saved already, comes back beside its field with what was typed.
func TestLink_IsSavedFromItsAddress(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)

	panel := tests.NewRequest(t, router, "/link/new").Header("X-Linkwy-Dialog", "1").Do().Document()
	require.Equal(t, 1, panel.Find("dialog[data-side-panel] form[action='/link'] input[name=address]").Length())
	require.Equal(t, 2, panel.Find("dialog[data-side-panel] select").Length())
	form := tests.NewRequest(t, router, "/link/new").Do().Document().Find(`main form.lw-form[method="post"][action="/link"]`)
	require.Equal(t, 1, form.Length())
	assert.Equal(t, "url", form.Find("#field-address").AttrOr("type", ""))
	assert.Equal(t, "/library", form.Find(`a[href="/library"]`).AttrOr("href", ""), "the form can be left")

	saved := post(t, router, "/link", url.Values{"address": {"go.dev/blog/#top"}})
	require.Equal(t, http.StatusSeeOther, saved.Code)
	link, err := c.ORM.Document.Query().Where(document.UserID(c.LocalUser.ID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "/link/"+link.UUID.String(), saved.Header().Get("Location"))
	assert.Equal(t, "https://go.dev/blog/", link.URL, "the address is kept as it was normalized")
	assert.Equal(t, "go.dev", link.Domain)
	assert.Equal(t, domain.DocumentStateProcessing, link.DocumentState)

	page := tests.NewRequest(t, router, saved.Header().Get("Location")).Do().Document()
	assert.Equal(t, "https://go.dev/blog/", page.Find("h1").Text(), "a link with no title yet is named by its address")
	assert.Equal(t, []string{"Fetching its page"}, texts(page.Find(`main .lw-message [data-part="title"]`)))
	assert.Equal(t, "3", page.Find("main .lw-message").AttrOr("data-reload", ""), "a waiting link's page looks again by itself")
	assert.Equal(t, 1, page.Find(`main dl.lw-keyvalue[data-width="measure"]`).Length(), "a value stands near its name")

	cases := []struct {
		name    string
		address string
		want    string
	}{
		{name: "nothing", address: "", want: "Address is needed."},
		{name: "no address", address: "not an address", want: "Enter a web address, as https://example.com."},
		{name: "another scheme", address: "ftp://go.dev/", want: "Enter a web address, as https://example.com."},
		{name: "saved already", address: "https://GO.dev/blog/", want: "This address is already saved."},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			response := post(t, router, "/link", url.Values{"address": {tt.address}})
			require.Equal(t, http.StatusUnprocessableEntity, response.Code)
			again := response.Document().Find("main form.lw-form")
			assert.Equal(t, tt.address, again.Find("#field-address").AttrOr("value", ""))
			assert.Equal(t, tt.want, again.Find("#field-address-error span").Text())
		})
	}
	count, err := c.ORM.Document.Query().Count(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, count, "nothing that was refused was saved")
}

// It needs the database: a link's page says what is known of it and leads to what is done with it — its edit,
// which keeps what its user writes, the fetch again, the record of its use, and its delete, which asks first.
func TestLink_PageAndWhatIsDoneWithIt(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	link := newLink(t, c, c.LocalUser, "The Go Blog", "https://go.dev/blog/")
	own := "/link/" + link.UUID.String()

	page := tests.NewRequest(t, router, own).Do().Document()
	assertFrame(t, page, "The Go Blog")
	opens := page.Find(`main a[href="https://go.dev/blog/"][target="_blank"][rel="noopener noreferrer"]`)
	require.Equal(t, 1, opens.Length())
	assert.Equal(t, own+"/used", opens.AttrOr("data-used", ""))
	assert.NotEmpty(t, opens.AttrOr("data-used-token", ""))
	assert.Zero(t, page.Find("main .lw-message").Length(), "a fetched link waits for nothing")
	assert.Equal(t, 1, page.Find(`main a[href="`+own+`/edit"]`).Length())
	assert.Equal(t, 1, page.Find(`main form[method="post"][action="`+own+`/refetch"]`).Length())
	assert.Equal(t, 1, page.Find(`main form[method="post"][action="`+own+`/delete"]`).Length())

	t.Run("the pane", func(t *testing.T) {
		response := tests.NewRequest(t, router, own+"/pane").Do()
		require.Equal(t, http.StatusOK, response.Code)
		pane := response.Document().Find("aside.lw-pane")
		require.Equal(t, 1, pane.Length())
		assert.Zero(t, response.Document().Find("html > head > title").Length(), "the pane is a part, not a page")
		assert.Equal(t, own+"/used", pane.Find(`a[data-part="site"][href="https://go.dev/blog/"]`).AttrOr("data-used", ""))
		assert.Equal(t, 1, pane.Find(`[data-menu] form[action="`+own+`/delete"]`).Length())
	})

	t.Run("the edit", func(t *testing.T) {
		editor := tests.NewRequest(t, router, own+"/edit").Header("X-Linkwy-Dialog", "1").Do().Document()
		require.Equal(t, 1, editor.Find("dialog[data-side-panel] input[name=title]").Length())
		form := tests.NewRequest(t, router, own+"/edit").Do().Document().Find(`main form.lw-form[action="` + own + `"]`)
		require.Equal(t, 1, form.Length())
		assert.Equal(t, "The Go Blog", form.Find("#field-title").AttrOr("value", ""))

		long := post(t, router, own, url.Values{"title": {strings.Repeat("a", 251)}})
		require.Equal(t, http.StatusUnprocessableEntity, long.Code)
		assert.NotEmpty(t, long.Document().Find("#field-title-error span").Text())

		saved := post(t, router, own, url.Values{"title": {"Go's blog"}, "description": {"News of the language."}})
		require.Equal(t, http.StatusSeeOther, saved.Code)
		assert.Equal(t, own, saved.Header().Get("Location"))
		after := c.ORM.Document.GetX(t.Context(), link.ID)
		assert.Equal(t, "Go's blog", after.Title)
		assert.Equal(t, "News of the language.", after.Description)
		assert.True(t, after.HasDocumentChanged, "a later fetch leaves what its user wrote")
	})

	t.Run("its use is recorded", func(t *testing.T) {
		response := post(t, router, own+"/used", nil)
		require.Equal(t, http.StatusNoContent, response.Code)
		assert.NotNil(t, c.ORM.Document.GetX(t.Context(), link.ID).LastUsedAt)
	})

	t.Run("the fetch again", func(t *testing.T) {
		response := post(t, router, own+"/refetch", nil)
		require.Equal(t, http.StatusSeeOther, response.Code)
		assert.Equal(t, own, response.Header().Get("Location"))
		assert.Equal(t, domain.DocumentStateProcessing, c.ORM.Document.GetX(t.Context(), link.ID).DocumentState)
	})

	t.Run("delete immediately offers recovery", func(t *testing.T) {
		done := post(t, router, own+"/delete", nil)
		require.Equal(t, http.StatusSeeOther, done.Code)
		landing := tests.NewRequest(t, router, done.Header().Get("Location")).Do().Document()
		assert.Contains(t, landing.Find("[data-toast]").Text(), "moved to the Trash")
		deleted := tests.NewRequest(t, router, own).Do()
		require.Equal(t, http.StatusOK, deleted.Code)
		assert.Contains(t, deleted.Body.String(), "Restore")
	})
}

// It needs the database: a list shows its counts, its rows in the order its address names, a page at a time,
// and takes an action on the rows ticked — which comes back only to an address of this app.
func TestLibrary_ListsSortsPagesAndActsOnRows(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	names := func(path string) []string {
		response := tests.NewRequest(t, router, path).Do()
		require.Equal(t, http.StatusOK, response.Code, path)
		return texts(response.Document().Find(`main [data-library] [data-row] [data-part="name"]`))
	}
	beta := newLink(t, c, c.LocalUser, "Beta", "https://b.example/")
	alpha := newLink(t, c, c.LocalUser, "Alpha", "https://c.example/")
	_, err := c.ORM.Document.Create().SetUser(c.LocalUser).SetDocumentType(domain.DocumentTypeNote).SetTitle("Gamma").Save(t.Context())
	require.NoError(t, err)

	page := tests.NewRequest(t, router, "/library").Do().Document()
	assert.Equal(t, "3 | 2 links | 1 note", strings.TrimSpace(page.Find(`main .lw-heading [data-part="count"]`).Text()))
	assert.Equal(t, []string{"Gamma", "Alpha", "Beta"}, names("/library"), "the newest stands first")
	assert.Equal(t, []string{"Beta", "Alpha", "Gamma"}, names("/library?sort=oldest"))
	assert.Equal(t, []string{"Alpha", "Beta", "Gamma"}, names("/library?sort=name"))
	assert.Equal(t, []string{"Alpha", "Beta"}, names("/library?type=link&sort=name"))
	assert.Equal(t, http.StatusBadRequest, tests.NewRequest(t, router, "/library?sort=size").Do().Code)
	row := page.Find(`main [data-row][data-id="` + beta.UUID.String() + `"]`)
	assert.Equal(t, "/link/"+beta.UUID.String()+"/pane?back=%2Flibrary", row.AttrOr("data-pane", ""))
	assert.Equal(t, beta.UUID.String(), row.Find(`input[type="checkbox"][name="item"]`).AttrOr("value", ""))
	bulk := page.Find(`main .lw-heading form[data-bulk][method="post"]`).Map(func(_ int, form *goquery.Selection) string {
		return form.AttrOr("action", "")
	})
	assert.Equal(t, []string{"/library/bulk?action=add-workpod", "/library/bulk?action=add-catalog", "/library/bulk?action=remove-catalog", "/library/bulk?action=add-tag", "/library/bulk?action=remove-tag", "/library/bulk?action=refetch", "/library/bulk?action=delete"}, bulk)

	t.Run("a page at a time", func(t *testing.T) {
		for i := range domain.DocumentPageSize {
			newLink(t, c, c.LocalUser, fmt.Sprintf("Filler %02d", i), fmt.Sprintf("https://filler.example/%d", i))
		}
		assert.Len(t, names("/library?sort=oldest"), domain.DocumentPageSize)
		assert.Len(t, names("/library?sort=oldest&page=2"), 3)
		first := tests.NewRequest(t, router, "/library?sort=oldest").Do().Document()
		assert.Equal(t, 1, first.Find(`main a[href="/library?page=2&sort=oldest"]`).Length(), "the next page keeps the order")
	})

	t.Run("an action on the ticked rows", func(t *testing.T) {
		ticked := url.Values{"item": {alpha.UUID.String(), beta.UUID.String()}, "back": {"/library?sort=name"}}
		again := post(t, router, "/library/bulk?action=refetch", ticked)
		require.Equal(t, http.StatusSeeOther, again.Code)
		assert.Equal(t, "/library?sort=name", param(again.Header().Get("Location"), "result", ""))
		assert.Equal(t, domain.DocumentStateProcessing, c.ORM.Document.GetX(t.Context(), alpha.ID).DocumentState)

		require.Equal(t, http.StatusBadRequest, tests.NewRequest(t, router, "/library/bulk?action=delete&"+ticked.Encode()).Do().Code)
		assert.Nil(t, c.ORM.Document.GetX(t.Context(), alpha.ID).DeletedAt)
		done := post(t, router, "/library/bulk?action=delete", ticked)
		require.Equal(t, http.StatusSeeOther, done.Code)
		assert.NotNil(t, c.ORM.Document.GetX(t.Context(), alpha.ID).DeletedAt)
		assert.NotNil(t, c.ORM.Document.GetX(t.Context(), beta.ID).DeletedAt)
		location := done.Header().Get("Location")
		assert.Equal(t, "/library?sort=name", param(location, "result", ""))
		landing := tests.NewRequest(t, router, location).Do().Document()
		assert.Contains(t, landing.Find("[data-toast]").Text(), "2 items moved")
		undo := landing.Find("[data-toast] form").AttrOr("action", "")
		require.NotEmpty(t, undo)
		require.Equal(t, http.StatusSeeOther, post(t, router, undo, nil).Code)
		assert.Nil(t, c.ORM.Document.GetX(t.Context(), alpha.ID).DeletedAt)
		assert.Nil(t, c.ORM.Document.GetX(t.Context(), beta.ID).DeletedAt)
	})

	t.Run("what an action refuses", func(t *testing.T) {
		one := url.Values{"item": {alpha.UUID.String()}}
		assert.Equal(t, http.StatusBadRequest, post(t, router, "/library/bulk?action=burn", one).Code)
		assert.Equal(t, http.StatusBadRequest, post(t, router, "/library/bulk?action=refetch", url.Values{"item": {"7"}}).Code)
		for _, elsewhere := range []string{"https://evil.example/", "//evil.example/", `/\evil.example`, "library"} {
			one.Set("back", elsewhere)
			assert.Equal(t, "/library", param(post(t, router, "/library/bulk?action=refetch", one).Header().Get("Location"), "result", ""), "back to %s", elsewhere)
		}
		assert.Equal(t, http.StatusSeeOther, post(t, router, "/library/bulk?action=delete", nil).Code, "nothing ticked does nothing")
	})
}

// It needs the database: an icon is served as the type its bytes were found to be, under a policy that lets it
// run nothing, and a row shows the icon of its link's site.
func TestIcon_IsServedAsWhatItIs(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	newLink(t, c, c.LocalUser, "The Go Blog", "https://go.dev/blog/")
	png := []byte("\x89PNG\r\n\x1a\n-not-a-whole-picture-")
	require.NoError(t, c.Repository.SiteRepository.SaveIcon(t.Context(), "go.dev", "png", "image/png", png))

	icon := tests.NewRequest(t, router, "/library").Do().Document().Find(`main [data-row] img[src^="/icon/"]`)
	require.Equal(t, 1, icon.Length())
	response := tests.NewRequest(t, router, icon.AttrOr("src", "")).Do()
	require.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, "image/png", response.Header().Get("Content-Type"))
	assert.Equal(t, "nosniff", response.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "default-src 'none'; sandbox", response.Header().Get("Content-Security-Policy"))
	assert.Equal(t, png, response.Body.Bytes())
	assert.Equal(t, http.StatusNotFound, tests.NewRequest(t, router, "/icon/00000000-0000-4000-8000-000000000000").Do().Code)
	assert.Equal(t, http.StatusNotFound, tests.NewRequest(t, router, "/icon/none").Do().Code)
}

// It needs the database: the Services page keeps the switch and seals the key, which no page ever prints.
func TestServices_KeepsTheKeySealed(t *testing.T) {
	const key = "AIzaSy-a-key-of-the-test"
	router, c, _ := newRouter(t, domain.EditionDesktop)
	setting := func() *ent.UserSetting {
		kept, err := c.Repository.UserSettingRepository.GetUserSetting(t.Context(), c.LocalUser.ID)
		require.NoError(t, err)
		return kept
	}
	page := func() *tests.Response { return tests.NewRequest(t, router, "/settings/services").Do() }

	assert.Contains(t, page().Body.String(), "No key is kept")
	assert.Zero(t, page().Document().Find(`input[name="remove_key"]`).Length(), "with no key kept there is none to remove")
	saved := post(t, router, "/settings/services", url.Values{"use_icon_service": {"true"}, "safe_browsing_key": {" " + key + " "}})
	require.Equal(t, http.StatusSeeOther, saved.Code)
	assert.Equal(t, "/settings/services", saved.Header().Get("Location"))
	kept := setting()
	assert.True(t, kept.UseIconService)
	assert.NotContains(t, string(kept.SafeBrowsingKey), key, "the key is stored sealed")
	opened, err := c.Secrets.Open(kept.SafeBrowsingKey)
	require.NoError(t, err)
	assert.Equal(t, key, opened)

	after := page()
	assert.Contains(t, after.Body.String(), "A key is kept")
	assert.Equal(t, 1, after.Document().Find(`input[type="checkbox"][name="remove_key"]`).Length())
	assert.NotContains(t, after.Body.String(), key, "the page never prints the key")
	assert.Empty(t, after.Document().Find("#field-safe_browsing_key").AttrOr("value", ""))
	_, on := after.Document().Find(`input[name="use_icon_service"]`).Attr("checked")
	assert.True(t, on)

	// Saved with the key's field left empty, the key stays; with its removal ticked, it goes.
	require.Equal(t, http.StatusSeeOther, post(t, router, "/settings/services", url.Values{}).Code)
	assert.False(t, setting().UseIconService)
	assert.NotEmpty(t, setting().SafeBrowsingKey)
	require.Equal(t, http.StatusSeeOther, post(t, router, "/settings/services", url.Values{"remove_key": {"true"}}).Code)
	assert.Empty(t, setting().SafeBrowsingKey)
}

// A read failure after a successful transaction cannot turn a durable save into a reported failure.
func TestLink_CommittedSaveDoesNotRequireAnotherRead(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	reads := 0
	c.ORM.Document.Intercept(ent.InterceptFunc(func(ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(context.Context, ent.Query) (ent.Value, error) {
			reads++
			return nil, errors.New("forced ordinary document read failure")
		})
	}))
	values := url.Values{"address": {"https://example.com/committed"}}
	response := post(t, router, "/link", values)
	require.Equal(t, http.StatusSeeOther, response.Code, response.Body.String())
	assert.Zero(t, reads, "save success must not depend on a second lookup")
	var documents, jobs int
	require.NoError(t, c.Database.DB.QueryRowContext(t.Context(), "SELECT count(*) FROM documents").Scan(&documents))
	require.NoError(t, c.Database.DB.QueryRowContext(t.Context(), "SELECT count(*) FROM backlite_tasks WHERE queue='link.fetch'").Scan(&jobs))
	assert.Equal(t, 1, documents)
	assert.Equal(t, 1, jobs)
	location := response.Header().Get("Location")
	id, err := uuid.Parse(strings.TrimPrefix(location, "/link/"))
	require.NoError(t, err)
	// Prove the fault remains armed; the create route deliberately does not need this read.
	_, err = c.Repository.DocumentRepository.GetDocumentByUUID(t.Context(), c.LocalUser.ID, id, domain.DocumentTypeLink)
	require.ErrorContains(t, err, "forced ordinary document read failure")
	assert.Equal(t, 1, reads)
	duplicate := post(t, router, "/link", values)
	assert.Equal(t, http.StatusUnprocessableEntity, duplicate.Code)
	assert.Contains(t, duplicate.Body.String(), "already saved")
}

// Read uses the owned document and the note sanitiser, including every state of the fetch.
func TestLink_ReadViews(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	link := newLink(t, c, c.LocalUser, "Kept article", "https://article.example/")
	own := "/link/" + link.UUID.String()
	for _, path := range []string{own, own + "?view=read"} {
		doc := tests.NewRequest(t, router, path).Do().Document()
		assert.Equal(t, []string{"Details", "Read"}, texts(doc.Find(".lw-heading .lw-tabs a")))
		assert.Equal(t, []string{"Add to workpod", "Add to catalog"}, texts(doc.Find(`.lw-heading .lw-tabs + [data-part="actions"] > a`)))
	}
	for _, path := range []string{own + "/pane?tab=read", own + "?view=read"} {
		response := tests.NewRequest(t, router, path).Do()
		require.Equal(t, http.StatusOK, response.Code)
		if path == own+"?view=read" {
			assert.Contains(t, response.Body.String(), "No saved copy yet")
		} else {
			assert.Contains(t, response.Body.String(), "No copy of this page is kept")
		}
		assert.Equal(t, own+"/refetch?view=read", response.Document().Find(`[data-part="reading"] form`).AttrOr("action", ""))
	}
	require.NoError(t, c.Repository.DocumentRepository.SetPageCopy(t.Context(), c.LocalUser.ID, link.UUID, "## A heading\n\n**Kept words**\n\n<script>alert(1)</script>\n\n![pixel](https://article.example/pixel)"))
	for _, path := range []string{own + "/pane?tab=read", own + "?view=read", own + "?view=read&part=read"} {
		response := tests.NewRequest(t, router, path).Do()
		require.Equal(t, http.StatusOK, response.Code)
		reading := response.Document().Find(".lw-markdown")
		assert.Equal(t, "Kept words", reading.Find("strong").Text())
		assert.Contains(t, reading.Text(), "<script>alert(1)</script>")
		assert.Zero(t, reading.Find("script, img").Length())
		if path == own+"?view=read&part=read" {
			assert.Empty(t, response.Document().Find(".lw-tabs").Nodes, "polling replaces only the reading content")
		} else {
			assert.Equal(t, "Read", response.Document().Find(`.lw-tabs [aria-current="page"] [data-part="label"]`).Text())
		}
	}
	for _, tab := range []string{"", "details", "invalid"} {
		response := tests.NewRequest(t, router, own+"/pane?tab="+tab).Do()
		assert.Equal(t, "Details", response.Document().Find(`.lw-tabs [aria-current="page"] [data-part="label"]`).Text())
		assert.Zero(t, response.Document().Find(".lw-markdown").Length())
	}
	c.ORM.Document.UpdateOneID(link.ID).SetDocumentState(domain.DocumentStateProcessing).SaveX(t.Context())
	for _, path := range []string{own + "/pane?tab=read", own + "?view=read"} {
		response := tests.NewRequest(t, router, path).Do()
		assert.Equal(t, 1, response.Document().Find(".lw-loading").Length())
		assert.Equal(t, 1, response.Document().Find(`[data-pane-item][hx-get]`).Length())
	}
	stopped := tests.NewRequest(t, router, own+"/pane?tab=read&attempt=8").Do()
	assert.Zero(t, stopped.Document().Find(`[data-pane-item][hx-get]`).Length())
	c.ORM.Document.UpdateOneID(link.ID).SetDocumentState(domain.DocumentStateActive).SaveX(t.Context())
	response := tests.NewRequest(t, router, own+"/pane?tab=read").Do()
	assert.Equal(t, "Kept words", response.Document().Find(".lw-markdown strong").Text(), "a failed fetch leaves the copy readable")
	assert.Equal(t, own+"?view=read", post(t, router, own+"/refetch?view=read", nil).Header().Get("Location"))
}
