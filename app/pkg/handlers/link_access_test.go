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

// It needs the database: a link is its owner's alone. A second user who names it — on any route that takes its
// id — is told there is no such link, sees it in no list, and changes nothing of it by an action on rows.
func TestLink_AnotherUsersLinkIsNotFound(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	link := newLink(t, c, owner, "The owner's link", "https://owner.example/")
	own := "/link/" + link.UUID.String()
	ownerCookie, otherCookie := signIn(t, c, owner), signIn(t, c, other)
	get := func(path string, cookie *http.Cookie) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	send := func(path string, cookie *http.Cookie, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}

	require.Equal(t, http.StatusOK, get(own, ownerCookie).Code, "its owner has it")
	for _, path := range []string{own + "?view=read", own + "?view=read&part=read", own, own + "/pane", own + "/pane?tab=read", own + "/pane?tab=details", own + "/edit"} {
		assert.Equal(t, http.StatusNotFound, get(path, otherCookie).Code, "GET %s", path)
	}
	for _, path := range []string{own, own + "/refetch", own + "/used", own + "/delete"} {
		assert.Equal(t, http.StatusNotFound, send(path, otherCookie, url.Values{"title": {"Taken"}, "confirmed": {"1"}}).Code, "POST %s", path)
	}
	assert.NotContains(t, get("/library", otherCookie).Body.String(), "The owner's link")

	ticked := url.Values{"item": {link.UUID.String()}, "confirmed": {"1"}}
	require.Equal(t, http.StatusSeeOther, send("/library/bulk?action=delete", otherCookie, ticked).Code)
	require.Equal(t, http.StatusSeeOther, send("/library/bulk?action=refetch", otherCookie, ticked).Code)
	after := c.ORM.Document.GetX(t.Context(), link.ID)
	assert.Equal(t, "The owner's link", after.Title)
	assert.Nil(t, after.DeletedAt)
	assert.Nil(t, after.LastUsedAt)
	assert.Equal(t, domain.DocumentStateActive, after.DocumentState)

	// A site's icon is kept once, and shown only to a user with a link on that site.
	require.NoError(t, c.Repository.SiteRepository.SaveIcon(t.Context(), "owner.example", "png", "image/png", []byte("\x89PNG\r\n\x1a\n")))
	icons, err := c.Repository.SiteRepository.IconsOf(t.Context(), []string{"owner.example"})
	require.NoError(t, err)
	icon := "/icon/" + icons["owner.example"].String()
	assert.Equal(t, http.StatusOK, get(icon, ownerCookie).Code, "its owner sees it")
	assert.Equal(t, http.StatusNotFound, get(icon, otherCookie).Code, "GET %s", icon)

	// The same address is each user's own to save.
	require.Equal(t, http.StatusSeeOther, send("/link", otherCookie, url.Values{"address": {"https://owner.example/"}}).Code)
}
