package handlers

import (
	"net/http"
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
