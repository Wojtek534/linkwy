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

const (
	packPage     = "/settings/services"
	packManifest = `{"name":"Outline","version":"1.0.0"}`
	packSetting  = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M3 3h18v18H3z" fill="none" stroke="currentColor"></path></svg>`
	packMark     = `d="M3 3h18v18H3z"`
)

// It serves the whole program over a temporary database and data folder: a pack folder put by hand into a
// user's data and named in the account's row changes that account's icons and no other's, on the same
// page; a drawing put there with a script in it is printed as its shapes alone; the pack removed, the
// account draws with Linkwy's own at its next request.
func TestIconPack_APageIsDrawnWithItsAccountsPack(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	ownerCookie, otherCookie := signIn(t, c, owner), signIn(t, c, other)
	settingOf := func(cookie *http.Cookie) string {
		response := tests.NewRequest(t, router, packPage).Host(serverHost).Cookie(cookie).Do()
		require.Equal(t, http.StatusOK, response.Code)
		drawing := response.Document().Find(`.lw-sidebar svg.lw-icon[data-icon="setting"]`).First()
		require.Equal(t, 1, drawing.Length(), "the sidebar's Settings carries its icon")
		html, err := drawing.Html()
		require.NoError(t, err)
		return html
	}
	linkwys := settingOf(otherCookie)
	assert.Equal(t, linkwys, settingOf(ownerCookie), "with no pack, every account draws with Linkwy's own")

	store, own := c.Appearance, c.Appearance.Own(owner.UUID)
	require.NoError(t, store.WriteFile(own, services.AppearanceIcons, []byte(packManifest), "Outline", services.ThemeManifest))
	require.NoError(t, store.WriteFile(own, services.AppearanceIcons, []byte(packSetting), "Outline", "setting.svg"))
	assert.Equal(t, linkwys, settingOf(ownerCookie), "a pack installed and not in use changes no icon of the interface")

	require.NoError(t, c.Repository.AppearanceRepository.SetIconPack(t.Context(), owner.ID, "Outline"))
	assert.Contains(t, settingOf(ownerCookie), packMark, "the account's pack draws its Settings")
	assert.Equal(t, linkwys, settingOf(otherCookie), "and no other account's, on the same page")
	require.NoError(t, c.Repository.AppearanceRepository.SetIconPack(t.Context(), other.ID, "Outline"))
	assert.Equal(t, linkwys, settingOf(otherCookie), "a pack named in a row whose user has no such pack is Linkwy's own")

	hostile := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" onload="alert(1)"><script>alert(2)</script><path d="M9 9h6"></path></svg>`
	require.NoError(t, store.WriteFile(own, services.AppearanceIcons, []byte(hostile), "Outline", "setting.svg"))
	page := tests.NewRequest(t, router, packPage).Host(serverHost).Cookie(ownerCookie).Do()
	assert.Contains(t, settingOf(ownerCookie), `d="M9 9h6"`, "a drawing changed on disk is drawn at the next request")
	assert.NotContains(t, page.Body.String(), "alert(", "and nothing but its shapes is printed")
	assert.Zero(t, page.Document().Find("svg script, svg[onload]").Length())

	require.NoError(t, c.IconPacks.Remove(own, "Outline"))
	assert.Equal(t, linkwys, settingOf(ownerCookie), "the pack removed, the account falls back at its next request")
}

// A real upload, account selection and confirmation exercise the guards and the signed readers together.
func TestIconPack_ManageAndIsolate(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	cookie, otherCookie := signIn(t, c, owner), signIn(t, c, other)
	send := func(path string, who *http.Cookie, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(who).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	files := map[string]string{"manifest.json": packManifest, "setting.svg": packSetting, "private-drawing.svg": packSetting}
	installed := uploadTheme(t, router, "/settings/appearance/icons/install", cookie, files)
	require.Equal(t, http.StatusSeeOther, installed.Code, installed.Body.String())
	require.Equal(t, "/settings/appearance", installed.Header().Get("Location"))
	page := tests.NewRequest(t, router, "/settings/appearance").Host(serverHost).Cookie(cookie).Do()
	require.Equal(t, http.StatusOK, page.Code, page.Body.String())
	assert.Contains(t, page.Body.String(), "Outline")
	require.Equal(t, http.StatusSeeOther, send("/settings/appearance/icons/pack", cookie, url.Values{"pack": {"Outline"}}).Code)
	changed := tests.NewRequest(t, router, packPage).Host(serverHost).Cookie(cookie).Do()
	assert.Contains(t, changed.Body.String(), packMark)
	unchanged := tests.NewRequest(t, router, packPage).Host(serverHost).Cookie(otherCookie).Do()
	assert.NotContains(t, unchanged.Body.String(), packMark)
	assert.Equal(t, http.StatusNotFound, send("/settings/appearance/icons/pack", otherCookie, url.Values{"pack": {"Outline"}}).Code)
	for _, confirmed := range []string{"", "1"} {
		assert.Equal(t, http.StatusNotFound, send("/settings/appearance/icons/Outline/remove", otherCookie, url.Values{"confirmed": {confirmed}}).Code)
	}
	assert.Equal(t, http.StatusUnprocessableEntity, uploadTheme(t, router, "/settings/appearance/icons/install", cookie, files).Code)
	refused := map[string]string{"manifest.json": `{"name":"Refused","version":"1"}`, "wrong.txt": "not an SVG"}
	assert.Equal(t, http.StatusUnprocessableEntity, uploadTheme(t, router, "/settings/appearance/icons/install", cookie, refused).Code)
	_, found := c.Appearance.Find(owner.UUID, services.AppearanceIcons, "Refused")
	assert.False(t, found)
	confirm := send("/settings/appearance/icons/Outline/remove", cookie, url.Values{})
	require.Equal(t, http.StatusOK, confirm.Code)
	assert.Equal(t, 1, confirm.Document().Find(`input[name="confirmed"][value="1"]`).Length())
	assert.Len(t, c.IconPacks.List(owner.UUID), 1, "asking first removes nothing")
	require.Equal(t, http.StatusSeeOther, send("/settings/appearance/icons/Outline/remove", cookie, url.Values{"confirmed": {"1"}}).Code)
	fallback := tests.NewRequest(t, router, packPage).Host(serverHost).Cookie(cookie).Do()
	assert.NotContains(t, fallback.Body.String(), packMark)
	assert.Empty(t, c.IconPacks.List(owner.UUID))
	selected := tests.NewRequest(t, router, "/settings/appearance").Host(serverHost).Cookie(cookie).Do()
	assert.Equal(t, "linkwy", selected.Document().Find(`select[name="pack"] option[selected]`).AttrOr("value", ""))
	kept, err := c.Repository.AppearanceRepository.GetAppearance(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultIconPack, kept.IconPack, "the removed pack's name leaves the account's row")
	require.Equal(t, http.StatusSeeOther, uploadTheme(t, router, "/settings/appearance/icons/install", cookie, files).Code)
	again := tests.NewRequest(t, router, packPage).Host(serverHost).Cookie(cookie).Do()
	assert.NotContains(t, again.Body.String(), packMark, "a pack of that name installed later is not in use until it is chosen")
	assert.Equal(t, http.StatusNotFound, send("/settings/appearance/icons/linkwy/remove", cookie, url.Values{"confirmed": {"1"}}).Code)
	forged := tests.NewRequest(t, router, "/settings/appearance/icons/pack").Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", "cross-site").Post(url.Values{"pack": {"linkwy"}}).Do()
	assert.Equal(t, http.StatusForbidden, forged.Code)
	for _, path := range []string{"/settings/appearance/icons/pack", "/settings/appearance/icons/install", "/settings/appearance/icons/Outline/remove"} {
		response := tests.NewRequest(t, router, path).Host(serverHost).Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{}).Do()
		assert.Equal(t, http.StatusUnauthorized, response.Code, path)
	}
}

// Shared packs are installed and removed by admins, and selectable by members without granting file writes.
func TestIconPack_SharedAdminRoutes(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	admin, err := c.ORM.User.Create().SetEmail("admin@example.com").SetUserRole(domain.UserRoleAdmin).Save(t.Context())
	require.NoError(t, err)
	member, err := c.ORM.User.Create().SetEmail("member@example.com").Save(t.Context())
	require.NoError(t, err)
	adminCookie, memberCookie := signIn(t, c, admin), signIn(t, c, member)
	send := func(path string, who *http.Cookie, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(who).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	files := map[string]string{"manifest.json": packManifest, "setting.svg": packSetting}
	assert.Equal(t, http.StatusForbidden, uploadTheme(t, router, "/admin/appearance/icons/install", memberCookie, files).Code)
	installed := uploadTheme(t, router, "/admin/appearance/icons/install", adminCookie, files)
	require.Equal(t, http.StatusSeeOther, installed.Code, installed.Body.String())
	assert.Equal(t, "/admin/appearance/icons", installed.Header().Get("Location"))
	assert.Equal(t, http.StatusForbidden, tests.NewRequest(t, router, "/admin/appearance/icons").Host(serverHost).Cookie(memberCookie).Do().Code)
	assert.Equal(t, http.StatusOK, tests.NewRequest(t, router, "/admin/appearance/icons").Host(serverHost).Cookie(adminCookie).Do().Code)
	assert.Equal(t, http.StatusSeeOther, send("/settings/appearance/icons/pack", memberCookie, url.Values{"pack": {"Outline"}}).Code)
	assert.Equal(t, http.StatusNotFound, send("/settings/appearance/icons/Outline/remove", memberCookie, url.Values{"confirmed": {"1"}}).Code)
	for _, path := range []string{"/admin/appearance/icons/pack", "/admin/appearance/icons/Outline/remove"} {
		assert.Equal(t, http.StatusForbidden, send(path, memberCookie, url.Values{"pack": {"Outline"}, "confirmed": {"1"}}).Code)
	}
	require.Equal(t, http.StatusOK, send("/admin/appearance/icons/Outline/remove", adminCookie, url.Values{}).Code)
	require.Equal(t, http.StatusSeeOther, send("/admin/appearance/icons/pack", adminCookie, url.Values{"pack": {"Outline"}}).Code)
	private := map[string]string{"manifest.json": `{"name":"Private","version":"1"}`, "private-drawing.svg": packSetting}
	require.Equal(t, http.StatusSeeOther, uploadTheme(t, router, "/settings/appearance/icons/install", memberCookie, private).Code)
	assert.Equal(t, http.StatusNotFound, send("/admin/appearance/icons/Private/remove", adminCookie, url.Values{"confirmed": {"1"}}).Code)
	personal := map[string]string{"manifest.json": `{"name":"Personal","version":"1"}`, "setting.svg": packSetting}
	require.Equal(t, http.StatusSeeOther, uploadTheme(t, router, "/settings/appearance/icons/install", adminCookie, personal).Code)
	require.Equal(t, http.StatusSeeOther, send("/settings/appearance/icons/pack", adminCookie, url.Values{"pack": {"Personal"}}).Code)
	sharedPage := tests.NewRequest(t, router, "/admin/appearance/icons").Host(serverHost).Cookie(adminCookie).Do()
	assert.NotContains(t, sharedPage.Body.String(), ">Private<")
	assert.Equal(t, "Personal", sharedPage.Document().Find(`select[name="pack"] option[selected]`).AttrOr("value", ""), "shared management still names the admin's actual account pack")
	assert.NotContains(t, sharedPage.Document().Find("table").Text(), "Personal", "the shared file list excludes personal files")
	require.Equal(t, http.StatusSeeOther, send("/admin/appearance/icons/Outline/remove", adminCookie, url.Values{"confirmed": {"1"}}).Code)
	sharedPage = tests.NewRequest(t, router, packPage).Host(serverHost).Cookie(memberCookie).Do()
	assert.NotContains(t, sharedPage.Body.String(), packMark)
	assert.Len(t, c.IconPacks.List(member.UUID), 1, "removing shared leaves private packs intact")
}
