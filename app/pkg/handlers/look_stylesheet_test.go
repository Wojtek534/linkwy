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

// A folder timestamp may stay fixed while CSS changes; the browser's immutable URL must still move.
func TestLook_StylesheetContentAndAssetsInvalidateThemeURL(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	cookie := signIn(t, c, owner)
	themes := services.NewThemes(c.Appearance, false)
	_, err = themes.Create(t.Context(), owner.UUID, "Live")
	require.NoError(t, err)
	_, _, version, err := themes.Source(t.Context(), owner.UUID, "Live")
	require.NoError(t, err)
	version, err = themes.Save(t.Context(), owner.UUID, "Live", version, ".theme-dark { --review-state: before; }")
	require.NoError(t, err)
	require.NoError(t, c.Repository.AppearanceRepository.SetTheme(t.Context(), owner.ID, "Live"))
	scope := c.Appearance.Own(owner.UUID)
	folder := filepath.Join(c.Appearance.Dir(scope, services.AppearanceThemes), "Live")
	future := time.Now().Add(time.Hour)
	require.NoError(t, os.Chtimes(filepath.Join(folder, services.ThemeManifest), future, future))
	packageStamp, err := c.Appearance.Stamp(scope, services.AppearanceThemes, "Live")
	require.NoError(t, err)
	get := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	look := func() (string, string) {
		response := get("/appearance/stamp")
		require.Equal(t, http.StatusOK, response.Code)
		var result struct {
			Stamp string   `json:"stamp"`
			Links []string `json:"links"`
		}
		require.NoError(t, json.Unmarshal(response.Body.Bytes(), &result))
		require.Len(t, result.Links, 1)
		return result.Stamp, result.Links[0]
	}
	before, urlBefore := look()
	page := get("/settings/services")
	assert.Equal(t, urlBefore, page.Document().Find("head link[data-appearance]").AttrOr("href", ""))
	swatchBefore := get("/settings/appearance/themes").Document().Find(`head link[href^="/appearance/swatches.css"]`).AttrOr("href", "")
	wanted := ".theme-dark { --review-state: after; }"
	saved := tests.NewRequest(t, router, "/settings/appearance/themes/Live/save").Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{"content": {wanted}, "version": {version}}).Do()
	require.Equal(t, http.StatusSeeOther, saved.Code)
	after, urlAfter := look()
	assert.NotEqual(t, before, after)
	assert.NotEqual(t, urlBefore, urlAfter)
	css := get(urlAfter)
	require.Equal(t, http.StatusOK, css.Code)
	assert.Equal(t, wanted, css.Body.String())
	assert.Equal(t, cacheStamped, css.Header().Get("Cache-Control"))
	unchanged, err := c.Appearance.Stamp(scope, services.AppearanceThemes, "Live")
	require.NoError(t, err)
	require.Equal(t, packageStamp, unchanged, "the folder's metadata stamp is still fixed by the future manifest")
	swatchAfter := get("/settings/appearance/themes").Document().Find(`head link[href^="/appearance/swatches.css"]`).AttrOr("href", "")
	require.NotEmpty(t, swatchBefore)
	assert.NotEqual(t, swatchBefore, swatchAfter)
	// Keep the existing package invalidation: changing an asset must move the CSS URL even when CSS is equal.
	require.NoError(t, c.Appearance.WriteFile(scope, services.AppearanceThemes, []byte("first"), "Live", "paper.png"))
	_, assetBefore := look()
	require.NoError(t, c.Appearance.WriteFile(scope, services.AppearanceThemes, []byte("other"), "Live", "paper.png"))
	changed := future.Add(time.Hour)
	require.NoError(t, os.Chtimes(filepath.Join(folder, "paper.png"), changed, changed))
	_, assetAfter := look()
	assert.NotEqual(t, assetBefore, assetAfter)
	assert.Equal(t, wanted, get(assetAfter).Body.String())
}
