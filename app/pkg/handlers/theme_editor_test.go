package handlers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// It needs the database: creation selects the new theme, while versioned saves retain refused source.
func TestAppearanceThemes_CreateEditConflictAndRemove(t *testing.T) {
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
	created := send("/settings/appearance/themes", url.Values{"name": {"My theme"}}, false)
	require.Equal(t, http.StatusSeeOther, created.Code, created.Body.String())
	editorPath := created.Header().Get("Location")
	assert.Equal(t, "/settings/appearance/themes/My%20theme/edit", editorPath)
	page := get(editorPath)
	require.Equal(t, http.StatusOK, page.Code)
	assert.Equal(t, 1, page.Document().Find("h1").Length())
	assert.Equal(t, "My theme", page.Document().Find("h1").Text())
	assert.Equal(t, "My theme", page.Document().Find(`[aria-label="Breadcrumb"] [aria-current="page"]`).Text())
	assert.Equal(t, 0, page.Document().Find(`input[name="title"]`).Length())
	assert.Equal(t, "css", page.Document().Find("[data-editor]").AttrOr("data-language", ""))
	assert.NotEmpty(t, page.Document().Find(`form[data-note-save] input[name="_csrf"]`).AttrOr("value", ""))
	version := page.Document().Find(`input[name="version"]`).AttrOr("value", "")
	source := "\n.theme-dark { --color-surface: #112233; }\r\n"
	saved := send("/settings/appearance/themes/My%20theme/save", url.Values{"content": {source}, "version": {version}}, true)
	require.Equal(t, http.StatusOK, saved.Code, saved.Body.String())
	var result struct {
		Version string `json:"version"`
	}
	require.NoError(t, json.Unmarshal(saved.Body.Bytes(), &result))
	assert.NotEqual(t, version, result.Version)
	assert.Contains(t, get(editorPath).Document().Find("textarea").Text(), ".theme-dark")
	assert.Contains(t, get(editorPath).Document().Find("link[data-appearance]").AttrOr("href", ""), "My%20theme/theme.css")
	stale := send("/settings/appearance/themes/My%20theme/save", url.Values{"content": {".lost {}"}, "version": {version}}, true)
	assert.Equal(t, http.StatusConflict, stale.Code)
	refused := send("/settings/appearance/themes/My%20theme/save", url.Values{"content": {"\n@import 'https://example.com/a.css';"}, "version": {result.Version}}, false)
	assert.Equal(t, http.StatusUnprocessableEntity, refused.Code)
	assert.Contains(t, refused.Document().Find("[data-part=error]").Text(), "line 2")
	assert.Contains(t, refused.Document().Find("textarea").Text(), "@import")
	assert.Equal(t, "\n.theme-dark { --color-surface: #112233; }\n", get("/appearance/theme/My%20theme/theme.css").Body.String())
	remove := "/settings/appearance/themes/My%20theme/remove"
	confirm := send(remove, url.Values{}, false)
	require.Equal(t, http.StatusOK, confirm.Code)
	assert.Contains(t, confirm.Body.String(), "My theme")
	assert.Equal(t, "1", confirm.Document().Find(`input[name="confirmed"]`).AttrOr("value", ""))
	assert.Equal(t, http.StatusOK, get(editorPath).Code, "asking alone deletes nothing")
	require.Equal(t, http.StatusSeeOther, send(remove, url.Values{"confirmed": {"1"}}, false).Code)
	assert.Equal(t, http.StatusNotFound, get(editorPath).Code)
	kept, err := c.Repository.AppearanceRepository.GetAppearance(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultTheme, kept.Theme)
	builtin := get("/settings/appearance/themes/Linkwy/edit")
	assert.Equal(t, 1, builtin.Document().Find("textarea[readonly]").Length())
	assert.Equal(t, 0, builtin.Document().Find("form[data-note-save]").Length())
}

// A manifest dated ahead must not conceal a stylesheet change from two editors' conflict checks.
func TestAppearanceThemes_VersionUsesStylesheetBytes(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	cookie := signIn(t, c, owner)
	themes := services.NewThemes(c.Appearance, false)
	_, err = themes.Create(t.Context(), owner.UUID, "Two editors")
	require.NoError(t, err)
	scope := c.Appearance.Own(owner.UUID)
	future := time.Now().Add(time.Hour)
	manifest := filepath.Join(c.Appearance.Dir(scope, services.AppearanceThemes), "Two editors", services.ThemeManifest)
	require.NoError(t, os.Chtimes(manifest, future, future))
	stamp, err := c.Appearance.Stamp(scope, services.AppearanceThemes, "Two editors")
	require.NoError(t, err)
	version := func() string {
		response := tests.NewRequest(t, router, "/settings/appearance/themes/Two%20editors/edit").Host(serverHost).Cookie(cookie).Do()
		require.Equal(t, http.StatusOK, response.Code)
		return response.Document().Find(`input[name="version"]`).AttrOr("value", "")
	}
	first, second := version(), version()
	require.NotEmpty(t, first)
	require.Equal(t, first, second)
	save := func(version, source string) *tests.Response {
		return tests.NewRequest(t, router, "/settings/appearance/themes/Two%20editors/save").Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{"version": {version}, "content": {source}}).Do()
	}
	wanted := ".theme-dark { --color-surface: #112233; }\n"
	require.Equal(t, http.StatusSeeOther, save(first, wanted).Code)
	assert.NotEqual(t, first, version())
	assert.Equal(t, http.StatusConflict, save(second, ".overwritten {}\n").Code)
	_, kept, _, err := themes.Source(t.Context(), owner.UUID, "Two editors")
	require.NoError(t, err)
	assert.Equal(t, wanted, kept)
	after, err := c.Appearance.Stamp(scope, services.AppearanceThemes, "Two editors")
	require.NoError(t, err)
	assert.Equal(t, stamp, after, "the unchanged package stamp is separate from the editor version")
}
