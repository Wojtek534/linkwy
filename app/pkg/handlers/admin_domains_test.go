package handlers

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/ent/session"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func TestTrustedDomains_OverridesReachNewLinks(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx := t.Context()
	change := func(action, site string, status int) {
		t.Helper()
		response := tests.NewRequest(t, router, domainPath+"/"+action).Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{"domain": {site}}).Do()
		require.Equal(t, status, response.Code)
	}
	saved := func(address string, trusted bool) {
		t.Helper()
		id, err := c.Links.Save(ctx, c.LocalUser.ID, address, domain.DocumentSourceDefault)
		require.NoError(t, err)
		assert.Equal(t, trusted, c.ORM.Document.Query().Where(document.UUID(id)).OnlyX(ctx).IsTrusted)
	}
	change("add", " Research.Example ", http.StatusSeeOther)
	saved("https://news.research.example/paper", true)
	change("exclude", "www.research.example", http.StatusSeeOther)
	saved("https://www.research.example/press", false)
	saved("https://research.example/press", true)
	change("exclude", "archive.org", http.StatusSeeOther)
	saved("https://archive.org/first", false)
	list := tests.NewRequest(t, router, domainPath).Do().Document()
	assert.Contains(t, list.Find("#overrides").Text(), "research.example")
	assert.Contains(t, list.Find("#built-in").Text(), "archive.org")
	for _, tc := range []struct{ action, site string }{{"remove", "research.example"}, {"undo", "archive.org"}} {
		page := tests.NewRequest(t, router, domainPath+"/"+tc.action+"?domain="+tc.site).Do()
		require.Equal(t, http.StatusOK, page.Code)
		assert.Equal(t, tc.site, page.Document().Find("main input[name=domain]").AttrOr("value", ""))
	}
	change("remove", "archive.org", http.StatusNotFound) // a stale opposite action keeps the exclusion
	saved("https://archive.org/second", false)
	change("add", "archive.org", http.StatusUnprocessableEntity)
	change("remove", "research.example", http.StatusSeeOther)
	change("undo", "archive.org", http.StatusSeeOther)
	saved("https://news.research.example/second", false)
	saved("https://archive.org/third", true)
	for _, site := range []string{"https://example.org/path", "co.uk", "127.0.0.1", "example..com", "*.example.org", "example.org:8080"} {
		change("add", site, http.StatusUnprocessableEntity)
	}
}

func TestTrustedDomains_AdminAccess(t *testing.T) {
	router, c, log := newRouter(t, domain.EditionServer)
	ctx := t.Context()
	member := c.ORM.User.Create().SetEmail("member@example.org").SaveX(ctx)
	admin := enrolledAdmin(t, c)
	memberCookie, adminCookie := signIn(t, c, member), signIn(t, c, admin)
	request := func(cookie *http.Cookie, action string, post bool) *tests.Response {
		t.Helper()
		req := tests.NewRequest(t, router, domainPath+action).Host(serverHost)
		if cookie != nil {
			req.Cookie(cookie)
		}
		if post {
			req.Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{"domain": {"research.example"}})
		}
		return req.Do()
	}
	for _, action := range []string{"/add", "/exclude", "/remove", "/undo"} {
		assert.Equal(t, http.StatusForbidden, request(memberCookie, action, true).Code)
		assert.Equal(t, http.StatusForbidden, request(memberCookie, action, false).Code)
		assert.Equal(t, http.StatusUnauthorized, request(nil, action, true).Code)
	}
	require.Equal(t, http.StatusOK, request(adminCookie, "", false).Code)
	forged := tests.NewRequest(t, router, domainPath+"/add").Host(serverHost).Cookie(adminCookie).Header("Sec-Fetch-Site", "cross-site").Post(url.Values{"domain": {"forged.example"}}).Do()
	require.NotEqual(t, http.StatusSeeOther, forged.Code)
	require.Zero(t, c.ORM.TrustedDomain.Query().CountX(ctx))
	require.Equal(t, http.StatusSeeOther, request(adminCookie, "/add", true).Code)
	assert.Contains(t, log.String(), "domain trust changed")
	assert.Contains(t, log.String(), admin.UUID.String())
	c.ORM.Session.Update().Where(session.UserID(admin.ID)).SetLastSignInAt(time.Now().Add(-16 * time.Minute)).SaveX(ctx)
	assert.Equal(t, http.StatusUnauthorized, request(adminCookie, "", false).Code)
	assert.Equal(t, http.StatusUnauthorized, request(adminCookie, "/undo", true).Code)
	assert.Equal(t, 1, c.ORM.TrustedDomain.Query().CountX(ctx))
}
