package handlers

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// It needs the database: every identifier-bearing theme action excludes another user's private files.
func TestAppearanceThemes_AnotherUsersThemeIsNotFound(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	service := services.NewThemes(c.Appearance, false)
	_, err = service.Create(t.Context(), owner.UUID, "Private")
	require.NoError(t, err)
	cookie := signIn(t, c, other)
	get := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	send := func(path string, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	for _, path := range []string{"/settings/appearance/themes/Private/edit", "/appearance/theme/Private/theme.css", "/appearance/theme/Private/manifest.json"} {
		assert.Equal(t, http.StatusNotFound, get(path).Code, path)
	}
	for _, path := range []string{"/settings/appearance/themes/Private/save", "/settings/appearance/themes/Private/remove"} {
		for _, confirmed := range []string{"", "1"} {
			response := send(path, url.Values{"content": {".taken {}"}, "version": {"any"}, "confirmed": {confirmed}})
			assert.Equal(t, http.StatusNotFound, response.Code, path)
		}
	}
	assert.Equal(t, http.StatusNotFound, send("/settings/appearance/theme", url.Values{"theme": {"Private"}}).Code)
	assert.NotContains(t, get("/settings/appearance/themes").Body.String(), ">Private<")
	_, _, _, err = service.Source(t.Context(), owner.UUID, "Private")
	require.NoError(t, err, "the owner's source was left in place")
	kept, err := c.Repository.AppearanceRepository.GetAppearance(t.Context(), other.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultTheme, kept.Theme)
	// The same name can be created independently by another account.
	_, err = service.Create(t.Context(), other.UUID, "Private")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, get("/settings/appearance/themes/Private/edit").Code)
	require.NoError(t, service.Remove(t.Context(), other.UUID, "Private"))
	_, _, _, err = service.Source(t.Context(), owner.UUID, "Private")
	require.NoError(t, err)
}

// It needs the database: only an admin installs or removes shared themes; users can read but never edit them.
func TestAppearanceThemes_AdminInstallAndMemberReadOnly(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	admin, err := c.ORM.User.Create().SetEmail("admin@example.com").SetUserRole(domain.UserRoleAdmin).Save(t.Context())
	require.NoError(t, err)
	member, err := c.ORM.User.Create().SetEmail("member@example.com").Save(t.Context())
	require.NoError(t, err)
	adminCookie, memberCookie := signIn(t, c, admin), signIn(t, c, member)
	get := func(path string, cookie *http.Cookie) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	send := func(path string, cookie *http.Cookie, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	assert.Equal(t, http.StatusForbidden, get("/admin/appearance/themes", memberCookie).Code)
	assert.Equal(t, http.StatusForbidden, uploadTheme(t, router, "/admin/appearance/themes/install", memberCookie, archiveTheme("Shared", ".theme-dark {}")).Code)
	installed := uploadTheme(t, router, "/admin/appearance/themes/install", adminCookie, archiveTheme("Shared", ".theme-dark { --color-content: #abcdef; }"))
	require.Equal(t, http.StatusSeeOther, installed.Code, installed.Body.String())
	assert.Equal(t, "/admin/appearance/themes", installed.Header().Get("Location"))
	assert.Contains(t, get("/admin/appearance/themes", adminCookie).Body.String(), "Shared")
	scope, ok := c.Appearance.Find(member.UUID, services.AppearanceThemes, "Shared")
	assert.True(t, ok)
	assert.True(t, scope.Shared())
	readonly := get("/settings/appearance/themes/Shared/edit", memberCookie)
	require.Equal(t, http.StatusOK, readonly.Code)
	assert.Equal(t, 1, readonly.Document().Find("textarea[readonly]").Length())
	assert.Equal(t, 0, readonly.Document().Find("form[data-note-save]").Length())
	assert.Equal(t, http.StatusSeeOther, send("/settings/appearance/theme", memberCookie, url.Values{"theme": {"Shared"}}).Code)
	for _, path := range []string{"/settings/appearance/themes/Shared/save", "/settings/appearance/themes/Shared/remove"} {
		assert.Equal(t, http.StatusNotFound, send(path, memberCookie, url.Values{"confirmed": {"1"}, "content": {".taken {}"}}).Code)
	}
	assert.Equal(t, http.StatusForbidden, send("/admin/appearance/themes/Shared/remove", memberCookie, url.Values{"confirmed": {"1"}}).Code)
	require.Equal(t, http.StatusOK, send("/admin/appearance/themes/Shared/remove", adminCookie, url.Values{}).Code)
	assert.Equal(t, http.StatusOK, get("/appearance/theme/Shared/theme.css", memberCookie).Code)
	require.Equal(t, http.StatusSeeOther, send("/admin/appearance/themes/Shared/remove", adminCookie, url.Values{"confirmed": {"1"}}).Code)
	assert.Equal(t, http.StatusNotFound, get("/appearance/theme/Shared/theme.css", memberCookie).Code)
	// An admin's shared list and remove route cannot reach a member's private theme.
	_, err = services.NewThemes(c.Appearance, false).Create(t.Context(), member.UUID, "Private")
	require.NoError(t, err)
	assert.NotContains(t, get("/admin/appearance/themes", adminCookie).Body.String(), ">Private<")
	assert.Equal(t, http.StatusNotFound, send("/admin/appearance/themes/Private/remove", adminCookie, url.Values{"confirmed": {"1"}}).Code)
	forged := tests.NewRequest(t, router, "/settings/appearance/quick/reset").Host(serverHost).Cookie(memberCookie).Header("Sec-Fetch-Site", "cross-site").Post(url.Values{}).Do()
	assert.Equal(t, http.StatusForbidden, forged.Code)
}
