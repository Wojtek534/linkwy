package handlers

import (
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

// Content limits must not lock owners out of disabling or deleting files changed by outside editors.
func TestAppearance_OversizedStylesheetsRemainManageable(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	cookie, otherCookie := signIn(t, c, owner), signIn(t, c, other)
	themes := services.NewThemes(c.Appearance, false)
	_, err = themes.Create(t.Context(), owner.UUID, "Oversize")
	require.NoError(t, err)
	snippets := services.NewSnippets(c.Appearance, c.Repository.AppearanceRepository, owner)
	for _, name := range []string{"Oversize", "Keep"} {
		file, err := snippets.Create(t.Context(), owner.ID, name)
		require.NoError(t, err)
		require.NoError(t, snippets.SetEnabled(t.Context(), owner.ID, file, true))
	}
	scope := c.Appearance.Own(owner.UUID)
	large := []byte(strings.Repeat("x", services.CSSMaxBytes+1))
	themeFile := filepath.Join(c.Appearance.Dir(scope, services.AppearanceThemes), "Oversize", services.ThemeStylesheet)
	snippetFile := filepath.Join(c.Appearance.Dir(scope, services.AppearanceSnippets), "Oversize.css")
	require.NoError(t, os.WriteFile(themeFile, large, 0600))
	require.NoError(t, os.WriteFile(snippetFile, large, 0600))
	get := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	send := func(path string, who *http.Cookie, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(who).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	manage := get("/settings/appearance/themes")
	require.Equal(t, http.StatusOK, manage.Code)
	assert.Contains(t, manage.Document().Find("table").Text(), "Oversize")
	for _, path := range []string{"/settings/appearance/themes/Oversize/edit", "/settings/appearance/snippets/Oversize.css/edit", "/appearance/theme/Oversize/theme.css", "/appearance/snippet/Oversize.css"} {
		assert.NotEqual(t, http.StatusOK, get(path).Code, path)
	}
	assert.Equal(t, http.StatusBadRequest, send("/settings/appearance/theme", cookie, url.Values{"theme": {"Oversize"}}).Code)
	assert.Equal(t, http.StatusUnprocessableEntity, send("/settings/appearance/snippets/Oversize.css/toggle", cookie, url.Values{"enabled": {"true"}}).Code)
	for _, path := range []string{"/settings/appearance/themes/Oversize/remove", "/settings/appearance/snippets/Oversize.css/remove", "/settings/appearance/snippets/Oversize.css/toggle"} {
		assert.Equal(t, http.StatusNotFound, send(path, otherCookie, url.Values{"confirmed": {"1"}}).Code, path)
	}
	require.Equal(t, http.StatusSeeOther, send("/settings/appearance/snippets/Oversize.css/toggle", cookie, url.Values{}).Code)
	kept, err := c.Repository.AppearanceRepository.GetAppearance(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"Keep.css"}, kept.Snippets)
	require.NoError(t, c.Repository.AppearanceRepository.SetSnippets(t.Context(), owner.ID, []string{"Oversize.css", "Keep.css"}))
	for _, path := range []string{"/settings/appearance/themes/Oversize/remove", "/settings/appearance/snippets/Oversize.css/remove"} {
		require.Equal(t, http.StatusOK, send(path, cookie, url.Values{}).Code, path)
		require.Equal(t, http.StatusSeeOther, send(path, cookie, url.Values{"confirmed": {"1"}}).Code, path)
	}
	kept, err = c.Repository.AppearanceRepository.GetAppearance(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"Keep.css"}, kept.Snippets)
	assert.Equal(t, domain.DefaultTheme, kept.Theme)
	_, err = os.Stat(themeFile)
	require.ErrorIs(t, err, os.ErrNotExist)
	_, err = os.Stat(snippetFile)
	require.ErrorIs(t, err, os.ErrNotExist)
	_, err = themes.Create(t.Context(), owner.UUID, "Oversize")
	require.NoError(t, err, "removal releases the formerly unreadable theme's name")
}
