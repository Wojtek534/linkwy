package handlers

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// Whole pages prove a custom drawing follows an object across its sidebar, heading, rows and open tabs.
func TestIconChoice_FormsRenderingAndFallback(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	cookie, otherCookie := signIn(t, c, owner), signIn(t, c, other)
	get := func(path string, who *http.Cookie) *tests.Response {
		request := tests.NewRequest(t, router, path).Host(serverHost)
		if who != nil {
			request.Cookie(who)
		}
		return request.Do()
	}
	send := func(path string, who *http.Cookie, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(who).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	files := map[string]string{"manifest.json": packManifest, "private-drawing.svg": packSetting}
	require.Equal(t, http.StatusSeeOther, uploadTheme(t, router, "/settings/appearance/icons/install", cookie, files).Code)
	search := get("/icon-choice?q=private", cookie)
	require.Equal(t, http.StatusOK, search.Code)
	assert.Equal(t, 1, search.Document().Find(`input[name="icon"][value="private-drawing"][data-pack="Outline"]`).Length())
	assert.Zero(t, get("/icon-choice?q=private", otherCookie).Document().Find(`input[value="private-drawing"]`).Length())
	assert.Zero(t, get("/icon-choice?q=doesnotmatch", cookie).Document().Find(`[data-part="option"] input[value!=""]`).Length())
	assert.Equal(t, http.StatusUnauthorized, get("/icon-choice?q=private", nil).Code)
	for _, path := range []string{"/catalog/new", "/tag/new"} {
		form := get(path, cookie)
		require.Equal(t, http.StatusOK, form.Code)
		assert.Equal(t, 1, form.Document().Find(`[data-iconpicker][data-folded] input[value="private-drawing"]`).Length())
		assert.Equal(t, 1, form.Document().Find(`input[name="icon"][value=""][checked]`).Length())
	}
	root, err := c.Repository.CatalogRepository.CreateCatalog(t.Context(), owner.ID, domain.CatalogParams{Name: "Root", Color: domain.ColorBlue})
	require.NoError(t, err)
	values := url.Values{"name": {"Movies"}, "color": {"blue"}, "parent": {root.UUID.String()}, "icon": {"private-drawing"}}
	created := send("/catalog", cookie, values)
	require.Equal(t, http.StatusSeeOther, created.Code, created.Body.String())
	catalogs, err := c.Repository.CatalogRepository.ListChildren(t.Context(), owner.ID, root.UUID)
	require.NoError(t, err)
	require.Len(t, catalogs, 1)
	catalog := catalogs[0]
	page := get(created.Header().Get("Location"), cookie)
	require.Equal(t, http.StatusOK, page.Code)
	assert.Equal(t, 1, page.Document().Find(`.lw-heading svg[data-icon="private-drawing"]`).Length())
	assert.Equal(t, 1, page.Document().Find(`.lw-sidebar a[href="/library/catalog/`+catalog.UUID.String()+`"] svg[data-icon="private-drawing"]`).Length())
	assert.Equal(t, "private-drawing", page.Document().Find(`nav#tabbar`).AttrOr("data-tab-icon", ""))
	assert.Equal(t, 1, get("/library", cookie).Document().Find(`nav#tabbar template[data-part="icons"] > [data-icon="private-drawing"]`).Length(), "a tab kept on another page can still draw the object's icon")
	parentPage := get("/library/catalog/"+root.UUID.String(), cookie)
	assert.Positive(t, parentPage.Document().Find(`[data-library] [data-type="catalog"] svg[data-icon="private-drawing"]`).Length())
	edit := "/catalog/" + catalog.UUID.String() + "/edit"
	assert.Equal(t, 1, get(edit, cookie).Document().Find(`input[value="private-drawing"][checked]`).Length())
	assert.Equal(t, http.StatusNotFound, get(edit, otherCookie).Code)
	assert.Equal(t, http.StatusNotFound, send("/catalog/"+catalog.UUID.String(), otherCookie, values).Code)
	// A missing drawing is legal stored metadata; every actual drawing falls back to the kind's icon.
	values.Set("icon", "uninstalled-drawing")
	require.Equal(t, http.StatusSeeOther, send("/catalog/"+catalog.UUID.String(), cookie, values).Code)
	page = get(created.Header().Get("Location"), cookie)
	require.Equal(t, http.StatusOK, page.Code)
	assert.Equal(t, 1, page.Document().Find(`.lw-heading svg[data-icon="catalog"]`).Length())
	values.Set("icon", "private-drawing")
	values.Set("icon_emoji", "🎬")
	require.Equal(t, http.StatusSeeOther, send("/catalog/"+catalog.UUID.String(), cookie, values).Code)
	page = get(created.Header().Get("Location"), cookie)
	assert.Equal(t, "🎬", page.Document().Find(`.lw-heading [data-emoji]`).Text())
	values.Set("icon_emoji", "🎬🎬")
	require.Equal(t, http.StatusUnprocessableEntity, send("/catalog/"+catalog.UUID.String(), cookie, values).Code)
	stored, err := c.Repository.CatalogRepository.GetCatalogByUUID(t.Context(), owner.ID, catalog.UUID)
	require.NoError(t, err)
	assert.Equal(t, "🎬", stored.Icon)
	tagValues := url.Values{"name": {"Study"}, "color": {"teal"}, "icon": {"private-drawing"}, "icon_emoji": {"🇵🇱"}}
	require.Equal(t, http.StatusSeeOther, send("/tag", cookie, tagValues).Code)
	tags, err := c.Repository.TagRepository.ListTags(t.Context(), owner.ID)
	require.NoError(t, err)
	require.Len(t, tags, 1)
	tag := tags[0]
	assert.Equal(t, "🇵🇱", tag.Icon)
	tagPage := get("/library/tag/"+tag.UUID.String(), cookie)
	assert.Equal(t, "🇵🇱", tagPage.Document().Find(`.lw-heading [data-emoji]`).Text())
	tagValues.Set("icon_emoji", "1️⃣")
	require.Equal(t, http.StatusSeeOther, send("/tag/"+tag.UUID.String(), cookie, tagValues).Code)
	tagValues.Set("icon_emoji", "🇵🇱🇫🇷")
	assert.Equal(t, http.StatusUnprocessableEntity, send("/tag/"+tag.UUID.String(), cookie, tagValues).Code)
	assert.Equal(t, http.StatusNotFound, get("/tag/"+tag.UUID.String()+"/edit", otherCookie).Code)
	assert.Equal(t, http.StatusNotFound, send("/tag/"+tag.UUID.String(), otherCookie, tagValues).Code)
	// Default creation, drawing selection and removal work with ordinary form posts, without JavaScript.
	require.Equal(t, http.StatusSeeOther, send("/settings/appearance/icons/Outline/remove", cookie, url.Values{"confirmed": {"1"}}).Code)
	tagValues.Set("icon_emoji", "")
	tagValues.Set("icon", "private-drawing")
	require.Equal(t, http.StatusSeeOther, send("/tag/"+tag.UUID.String(), cookie, tagValues).Code)
	tagPage = get("/library/tag/"+tag.UUID.String(), cookie)
	require.Equal(t, http.StatusOK, tagPage.Code)
	assert.Equal(t, 1, tagPage.Document().Find(`.lw-heading svg[data-icon="tag"]`).Length())
	roots, err := c.Repository.CatalogRepository.ListChildren(t.Context(), owner.ID, uuid.Nil)
	require.NoError(t, err)
	require.Len(t, roots, 1)
	assert.Empty(t, roots[0].Icon)
}

// Packs may carry longer names for interface drawings; object pickers must obey the schema's own limit.
func TestIconChoice_FiltersUnstorableDrawings(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	cookie := signIn(t, c, owner)
	valid, tooLong := strings.Repeat("a", 100), strings.Repeat("a", 101)
	files := map[string]string{"manifest.json": `{"name":"Boundary","version":"1"}`, valid + ".svg": packSetting, tooLong + ".svg": packSetting}
	require.Equal(t, http.StatusSeeOther, uploadTheme(t, router, "/settings/appearance/icons/install", cookie, files).Code)
	for _, path := range []string{"/catalog/new", "/tag/new", "/icon-choice?q=" + strings.Repeat("a", 90)} {
		response := tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
		require.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, 1, response.Document().Find(`input[name="icon"][value="`+valid+`"]`).Length(), path)
		assert.Zero(t, response.Document().Find(`input[name="icon"][value="`+tooLong+`"]`).Length(), path)
	}
	for _, path := range []string{"/catalog", "/tag"} {
		saved := tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{"name": {"Boundary"}, "color": {"blue"}, "icon": {valid}}).Do()
		require.Equal(t, http.StatusSeeOther, saved.Code, saved.Body.String())
	}
	_, _, icons := c.IconPacks.For(owner.UUID, "Boundary")
	assert.True(t, icons.Has(tooLong), "the object picker must not change the interface pack's drawing set")
}
