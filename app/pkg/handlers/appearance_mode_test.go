package handlers

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// It needs the database: the mode chosen is the account's from the next request on, on any browser, and a
// second user's is left alone.
func TestAppearanceMode_KeepsTheModeForItsAccount(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	ownerCookie, otherCookie := signIn(t, c, owner), signIn(t, c, other)
	send := func(cookie *http.Cookie, mode, accept string) *tests.Response {
		request := tests.NewRequest(t, router, "/settings/appearance/mode").Host(serverHost).Header("Sec-Fetch-Site", sameOrigin).Header("Accept", accept).Post(url.Values{"mode": {mode}})
		if cookie != nil {
			request.Cookie(cookie)
		}
		return request.Do()
	}
	modeOf := func(userID int) domain.AppearanceMode {
		kept, err := c.Repository.AppearanceRepository.GetAppearance(t.Context(), userID)
		require.NoError(t, err)
		return kept.Mode
	}

	before := tests.NewRequest(t, router, "/settings/appearance").Host(serverHost).Cookie(ownerCookie).Do().Document()
	control := before.Find("[data-mode-control]")
	assert.Equal(t, "/settings/appearance/mode", control.AttrOr("data-mode-save", ""))
	assert.NotEmpty(t, control.AttrOr("data-mode-token", ""))
	assert.Equal(t, "system", control.Find("input:checked").AttrOr("value", ""))

	script := send(ownerCookie, "dark", "application/json")
	require.Equal(t, http.StatusNoContent, script.Code, "the control's script is answered with no content")
	assert.Equal(t, domain.AppearanceModeDark, modeOf(owner.ID))
	assert.Equal(t, domain.AppearanceModeSystem, modeOf(other.ID), "a second user's mode is left alone")

	// A second browser of the same account: another session, the same mode.
	after := tests.NewRequest(t, router, "/settings/appearance").Host(serverHost).Cookie(signIn(t, c, owner)).Do().Document()
	assert.True(t, after.Find("html").HasClass("theme-dark"))
	assert.Equal(t, "dark", after.Find("[data-mode-control] input:checked").AttrOr("value", ""))
	assert.True(t, tests.NewRequest(t, router, "/settings/appearance").Host(serverHost).Cookie(otherCookie).Do().Document().Find("html").HasClass("theme-light"))

	form := send(ownerCookie, "light", "text/html,application/xhtml+xml")
	require.Equal(t, http.StatusSeeOther, form.Code, "a page's form is led back")
	assert.Equal(t, "/settings/appearance", form.Header().Get("Location"))
	assert.Equal(t, domain.AppearanceModeLight, modeOf(owner.ID))

	assert.Equal(t, http.StatusBadRequest, send(ownerCookie, "sepia", "application/json").Code)
	assert.Equal(t, http.StatusBadRequest, send(ownerCookie, "", "application/json").Code)
	assert.Equal(t, domain.AppearanceModeLight, modeOf(owner.ID), "a mode that is none changes nothing")
	assert.Equal(t, http.StatusUnauthorized, send(nil, "dark", "application/json").Code)

	forged := tests.NewRequest(t, router, "/settings/appearance/mode").Host(serverHost).Cookie(ownerCookie).Header("Sec-Fetch-Site", "cross-site").Post(url.Values{"mode": {"dark"}}).Do()
	assert.Equal(t, http.StatusForbidden, forged.Code)
	assert.Equal(t, domain.AppearanceModeLight, modeOf(owner.ID))
}
