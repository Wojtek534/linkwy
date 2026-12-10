package handlers

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent/session"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func TestAccount_ProfileStaysWithTheOwnerAndInstallation(t *testing.T) {
	desktop, local, _ := newRouter(t, domain.EditionDesktop)
	router, c, _ := newRouter(t, domain.EditionServer)
	ctx := t.Context()
	owner := c.ORM.User.Create().SetEmail("owner@example.org").SaveX(ctx)
	other := c.ORM.User.Create().SetEmail("other@example.org").SetName("Another reader").SaveX(ctx)
	cookie := signIn(t, c, owner)
	save := func(handler http.Handler, host string, cookie *http.Cookie, name string) *tests.Response {
		req := tests.NewRequest(t, handler, "/settings/account/name").Host(host).Header("Sec-Fetch-Site", sameOrigin)
		if cookie != nil {
			req.Cookie(cookie)
		}
		return req.Post(url.Values{"name": {name}, "user_id": {"2"}}).Do()
	}
	require.Equal(t, http.StatusUnauthorized, save(router, serverHost, nil, "Guest").Code)
	require.Equal(t, http.StatusSeeOther, save(router, serverHost, cookie, " Renée ").Code)
	require.Equal(t, http.StatusSeeOther, save(desktop, tests.DesktopHost, nil, "Local reader").Code)
	get := tests.NewRequest(t, desktop, "/settings/account").Do()
	assert.Equal(t, "Local reader", get.Document().Find("main input[name=name]").AttrOr("value", ""))
	assert.Equal(t, "Local reader", local.ORM.User.GetX(ctx, local.LocalUser.ID).Name)
	assert.Equal(t, "Renée", c.ORM.User.GetX(ctx, owner.ID).Name)
	assert.Equal(t, "Another reader", c.ORM.User.GetX(ctx, other.ID).Name)
	invalid := save(router, serverHost, cookie, strings.Repeat("é", 51))
	require.Equal(t, http.StatusUnprocessableEntity, invalid.Code)
	assert.Equal(t, "Renée", c.ORM.User.GetX(ctx, owner.ID).Name)
}

func TestAccount_DeletionBelongsToFreshMember(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	ctx := t.Context()
	member := c.ORM.User.Create().SetEmail("request@example.org").SaveX(ctx)
	other := c.ORM.User.Create().SetEmail("unaffected@example.org").SaveX(ctx)
	cookie := signIn(t, c, member)
	const path = "/settings/account/deletion"
	get := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	post := func(action string, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path+"/"+action).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	assert.Contains(t, get(path).Body.String(), "server-managed backups")
	require.Equal(t, http.StatusBadRequest, post("request", url.Values{}).Code)
	require.Equal(t, http.StatusForbidden, tests.NewRequest(t, router, path+"/request").Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", "cross-site").Post(url.Values{"confirmed": {"yes"}}).Do().Code)
	fields := url.Values{"confirmed": {"yes"}, "user_id": {strconv.Itoa(other.ID)}}
	require.Equal(t, http.StatusSeeOther, post("request", fields).Code)
	due := c.ORM.User.GetX(ctx, member.ID).ScheduledDeletionAt
	require.NotNil(t, due)
	require.Nil(t, c.ORM.User.GetX(ctx, other.ID).ScheduledDeletionAt)
	assert.Contains(t, get("/settings/account").Body.String(), due.UTC().Format("2 January 2006"))
	require.Equal(t, http.StatusSeeOther, post("cancel", url.Values{}).Code)
	require.Nil(t, c.ORM.User.GetX(ctx, member.ID).ScheduledDeletionAt)
	c.ORM.Session.Update().Where(session.UserID(member.ID)).SetLastSignInAt(time.Now().Add(-16 * time.Minute)).ExecX(ctx)
	require.Contains(t, post("request", fields).Header().Get("Location"), signInPath)
	require.Nil(t, c.ORM.User.GetX(ctx, member.ID).ScheduledDeletionAt)
	desktop, _, _ := newRouter(t, domain.EditionDesktop)
	assert.Equal(t, 404, tests.NewRequest(t, desktop, path).Do().Code)
	assert.Equal(t, 404, tests.NewRequest(t, desktop, path+"/request").Post(fields).Do().Code)
}
