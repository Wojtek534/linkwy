package handlers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// It needs the database and owned files: snippets load after the theme, in the chosen enabled order.
func TestSnippets_HTTPOrderSafeEditingAndRemoval(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	cookie := signIn(t, c, owner)
	get := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	send := func(path string, values url.Values, jsonReply bool) *tests.Response {
		request := tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin)
		if jsonReply {
			request.Header("Accept", "application/json")
		}
		return request.Post(values).Do()
	}
	create := func(name, source string) (string, string) {
		created := send("/settings/appearance/snippets", url.Values{"name": {name}}, false)
		require.Equal(t, http.StatusSeeOther, created.Code, created.Body.String())
		path := created.Header().Get("Location")
		page := get(path)
		require.Equal(t, http.StatusOK, page.Code)
		assert.Equal(t, 1, page.Document().Find("h1").Length())
		assert.Equal(t, "css", page.Document().Find("[data-editor]").AttrOr("data-language", ""))
		assert.NotEmpty(t, page.Document().Find(`input[name="_csrf"]`).AttrOr("value", ""))
		version := page.Document().Find(`input[name="version"]`).AttrOr("value", "")
		savePath := strings.TrimSuffix(path, "/edit") + "/save"
		saved := send(savePath, url.Values{"content": {source}, "version": {version}}, true)
		require.Equal(t, http.StatusOK, saved.Code, saved.Body.String())
		var result struct {
			Version string `json:"version"`
		}
		require.NoError(t, json.Unmarshal(saved.Body.Bytes(), &result))
		return path, result.Version
	}
	require.Equal(t, http.StatusSeeOther, send("/settings/appearance/theme", url.Values{"theme": {"Nord"}}, false).Code)
	wide, version := create("Wide", "\n.theme-dark { --color-accent: #aabbcc; }\n")
	compact, _ := create("Compact.css", ".theme-dark { --color-accent: #bbccdd; }")
	_, _ = create("Off", ".theme-dark { --color-accent: #ccddee; }")
	for _, name := range []string{"Wide.css", "Compact.css"} {
		require.Equal(t, http.StatusSeeOther, send("/settings/appearance/snippets/"+name+"/toggle", url.Values{"enabled": {"true"}}, false).Code)
	}
	links := get("/settings/appearance").Document().Find("link[data-appearance]")
	require.Equal(t, 3, links.Length())
	assert.Contains(t, links.Eq(0).AttrOr("href", ""), "/appearance/theme/Nord/theme.css?")
	assert.Contains(t, links.Eq(1).AttrOr("href", ""), "/appearance/snippet/Wide.css?")
	assert.Contains(t, links.Eq(2).AttrOr("href", ""), "/appearance/snippet/Compact.css?")
	require.Equal(t, http.StatusSeeOther, send("/settings/appearance/snippets/order?move=up&id=Compact.css", url.Values{}, false).Code)
	kept, err := c.Repository.AppearanceRepository.GetAppearance(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"Compact.css", "Wide.css"}, kept.Snippets)
	require.Equal(t, http.StatusSeeOther, send("/settings/appearance/snippets/order", url.Values{"order": {"Wide.css", "Off.css", "Compact.css"}}, false).Code)
	kept, err = c.Repository.AppearanceRepository.GetAppearance(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"Wide.css", "Compact.css"}, kept.Snippets)
	assert.Equal(t, http.StatusUnprocessableEntity, send("/settings/appearance/snippets/order", url.Values{"order": {"Wide.css", "Wide.css", "Compact.css"}}, false).Code)
	assert.Equal(t, http.StatusUnprocessableEntity, send("/settings/appearance/snippets/order", url.Values{"order": {"Wide.css"}}, false).Code)
	refused := send(strings.TrimSuffix(wide, "/edit")+"/save", url.Values{"content": {"\n.lw-row{background:url(//example.com/a.png)}"}, "version": {version}}, false)
	require.Equal(t, http.StatusUnprocessableEntity, refused.Code)
	assert.Contains(t, refused.Document().Find(`[data-part="error"]`).Text(), "line 2")
	assert.Contains(t, refused.Document().Find("textarea").Text(), "//example.com")
	assert.Equal(t, "\n.theme-dark { --color-accent: #aabbcc; }\n", get("/appearance/snippet/Wide.css").Body.String())
	tooLarge := send(strings.TrimSuffix(wide, "/edit")+"/save", url.Values{"content": {strings.Repeat("x", services.CSSMaxBytes+1)}, "version": {version}}, true)
	assert.Equal(t, http.StatusUnprocessableEntity, tooLarge.Code)
	stale := send(strings.TrimSuffix(wide, "/edit")+"/save", url.Values{"content": {".lost {}"}, "version": {"stale"}}, true)
	assert.Equal(t, http.StatusConflict, stale.Code)
	// The fallback save sends the same version and keeps source whitespace after browser newline normalization.
	plain := send(strings.TrimSuffix(wide, "/edit")+"/save", url.Values{"content": {"\n.theme-dark { --color-accent: #ddeeff; }\r\n"}, "version": {version}}, false)
	require.Equal(t, http.StatusSeeOther, plain.Code)
	assert.Equal(t, wide, plain.Header().Get("Location"))
	assert.Equal(t, "\n.theme-dark { --color-accent: #ddeeff; }\n", get("/appearance/snippet/Wide.css").Body.String())
	require.Equal(t, http.StatusSeeOther, send("/settings/appearance/snippets/Wide.css/toggle", url.Values{}, false).Code)
	assert.Zero(t, get("/settings/appearance").Document().Find(`head link[data-appearance][href^="/appearance/snippet/Wide.css"]`).Length())
	remove := strings.TrimSuffix(compact, "/edit") + "/remove"
	confirmation := send(remove, url.Values{}, false)
	require.Equal(t, http.StatusOK, confirmation.Code)
	assert.Equal(t, "1", confirmation.Document().Find(`input[name="confirmed"]`).AttrOr("value", ""))
	assert.Equal(t, http.StatusOK, get(compact).Code)
	require.Equal(t, http.StatusSeeOther, send(remove, url.Values{"confirmed": {"1"}}, false).Code)
	assert.Equal(t, http.StatusNotFound, get(compact).Code)
	kept, err = c.Repository.AppearanceRepository.GetAppearance(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Empty(t, kept.Snippets)
	require.NoError(t, c.Appearance.WriteFile(c.Appearance.Own(owner.UUID), services.AppearanceSnippets, []byte(".lw-row{}"), "Outside.css"))
	require.Equal(t, http.StatusSeeOther, send("/settings/appearance/reload", url.Values{}, false).Code)
	assert.Contains(t, get("/settings/appearance").Body.String(), "Outside.css")
	duplicate := send("/settings/appearance/snippets", url.Values{"name": {"Wide"}}, false)
	assert.Equal(t, http.StatusUnprocessableEntity, duplicate.Code)
	assert.Equal(t, "Wide", duplicate.Document().Find(`input[name="name"]`).AttrOr("value", ""))
}

// It needs the database: every snippet identifier is resolved inside the caller's own scope.
func TestSnippets_HTTPSecondUserCannotReadOrChangeFiles(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	mine := services.NewSnippets(c.Appearance, c.Repository.AppearanceRepository, owner)
	_, err = mine.Create(t.Context(), owner.ID, "Private")
	require.NoError(t, err)
	cookie := signIn(t, c, other)
	get := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	send := func(path string, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	for _, path := range []string{"/settings/appearance/snippets/Private.css/edit", "/appearance/snippet/Private.css"} {
		assert.Equal(t, http.StatusNotFound, get(path).Code, path)
	}
	for _, action := range []string{"save", "toggle", "remove"} {
		for _, confirmed := range []string{"", "1"} {
			path := "/settings/appearance/snippets/Private.css/" + action
			assert.Equal(t, http.StatusNotFound, send(path, url.Values{"content": {".taken{}"}, "version": {"stale"}, "enabled": {"true"}, "confirmed": {confirmed}}).Code, path)
		}
	}
	assert.Equal(t, http.StatusNotFound, send("/settings/appearance/snippets/order", url.Values{"order": {"Private.css"}}).Code)
	assert.Equal(t, http.StatusNotFound, send("/settings/appearance/snippets/order?move=up&id=Private.css", url.Values{}).Code)
	assert.NotContains(t, get("/settings/appearance").Body.String(), "Private.css")
	_, _, err = mine.Source(t.Context(), owner.ID, "Private.css")
	require.NoError(t, err)
	kept, err := c.Repository.AppearanceRepository.GetAppearance(t.Context(), other.ID)
	require.NoError(t, err)
	assert.Empty(t, kept.Snippets)
	forged := tests.NewRequest(t, router, "/settings/appearance/snippets").Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", "cross-site").Post(url.Values{"name": {"Forged"}}).Do()
	assert.Equal(t, http.StatusForbidden, forged.Code)
	assert.Equal(t, http.StatusUnauthorized, tests.NewRequest(t, router, "/settings/appearance/snippets/Private.css/edit").Host(serverHost).Do().Code)
}

// A timestamp-preserving external replacement still invalidates the version of the bytes an editor opened.
func TestSnippets_HTTPRejectsTimestampPreservingReplacement(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	cookie := signIn(t, c, owner)
	service := services.NewSnippets(c.Appearance, c.Repository.AppearanceRepository, owner)
	_, err = service.Create(t.Context(), owner.ID, "External")
	require.NoError(t, err)
	scope := c.Appearance.Own(owner.UUID)
	require.NoError(t, c.Appearance.WriteFile(scope, services.AppearanceSnippets, []byte(".old{}"), "External.css"))
	getVersion := func() string {
		response := tests.NewRequest(t, router, "/settings/appearance/snippets/External.css/edit").Host(serverHost).Cookie(cookie).Do()
		require.Equal(t, http.StatusOK, response.Code)
		return response.Document().Find(`input[name="version"]`).AttrOr("value", "")
	}
	require.NoError(t, service.SetEnabled(t.Context(), owner.ID, "External.css", true))
	cacheURL := func() string {
		return tests.NewRequest(t, router, "/settings/services").Host(serverHost).Cookie(cookie).Do().Document().Find(`head link[data-appearance][href^="/appearance/snippet/External.css"]`).AttrOr("href", "")
	}
	beforeURL := cacheURL()
	require.NotEmpty(t, beforeURL)
	version := getVersion()
	file := filepath.Join(c.Appearance.Dir(scope, services.AppearanceSnippets), "External.css")
	before, err := os.Stat(file)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(file, []byte(".new{}"), 0600))
	require.NoError(t, os.Chtimes(file, before.ModTime(), before.ModTime()))
	current, err := os.Stat(file)
	require.NoError(t, err)
	require.Equal(t, before.Size(), current.Size())
	require.Equal(t, before.ModTime(), current.ModTime())
	fresh := getVersion()
	assert.NotEqual(t, version, fresh)
	assert.NotEqual(t, beforeURL, cacheURL(), "the external replacement also invalidates its browser cache URL")
	response := tests.NewRequest(t, router, "/settings/appearance/snippets/External.css/save").Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{"content": {".bad{}"}, "version": {version}}).Do()
	assert.Equal(t, http.StatusConflict, response.Code)
	source, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, ".new{}", string(source))
	// A successful save returns the version of the bytes it wrote, which an unchanged reopening retains.
	saved, err := service.Save(t.Context(), owner.ID, "External.css", ".now{}", fresh)
	require.NoError(t, err)
	assert.Equal(t, saved, getVersion())
}
