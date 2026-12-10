package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/session"
	"github.com/wojtek534/linkwy/app/ent/user"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func accountTicket(t *testing.T, page loginPage) string {
	t.Helper()
	require.Equal(t, http.StatusOK, page.status)
	token := page.doc(t).Find("input[name=confirmation]").AttrOr("value", "")
	require.NotEmpty(t, token)
	return token
}

func adminBrowser(t *testing.T, c *services.Container, server *httptest.Server, owner *ent.User) loginBrowser {
	t.Helper()
	b := newLoginBrowser(t, server)
	base, err := url.Parse(server.URL)
	require.NoError(t, err)
	b.client.Jar.SetCookies(base, []*http.Cookie{signIn(t, c, owner)})
	return b
}

func TestAdminUsers_ManageNamedAccount(t *testing.T) {
	router, c, log := newRouter(t, domain.EditionServer)
	server := httptest.NewTLSServer(router)
	t.Cleanup(server.Close)
	ctx := t.Context()
	operator := enrolledAdmin(t, c)
	admin := adminBrowser(t, c, server, operator)
	require.Contains(t, admin.visit(t, usersPath, nil).body, "No other accounts yet")
	create := usersPath + "/new"
	fields := url.Values{"name": {"Lin"}, "email": {" Lin@EXAMPLE.org "}, "role": {"wrong"}, "confirmation": {accountTicket(t, admin.visit(t, create, nil))}}
	require.Equal(t, 422, admin.visit(t, create, fields).status)
	fields.Set("role", string(domain.UserRoleUser))
	handoff := admin.visit(t, create, fields)
	require.Equal(t, 200, handoff.status)
	temp := handoff.doc(t).Find("code[data-part=value]").Text()
	require.NotEmpty(t, temp)
	target := c.ORM.User.Query().Where(user.Email("lin@example.org")).OnlyX(ctx)
	path := usersPath + "/" + target.UUID.String()
	require.True(t, services.MatchesPassword(target.Password, temp))
	require.NotContains(t, admin.visit(t, path, nil).body, temp)
	require.NotContains(t, admin.visit(t, usersPath, nil).body, temp)
	fields.Set("confirmation", accountTicket(t, admin.visit(t, create, nil)))
	require.Equal(t, 422, admin.visit(t, create, fields).status)
	action := func(key string) loginPage {
		p := path + "/" + key
		return admin.visit(t, p, url.Values{"confirmation": {accountTicket(t, admin.visit(t, p, nil))}})
	}
	member := newLoginBrowser(t, server)
	signin := func(password string) loginPage {
		return member.visit(t, signInPath, url.Values{"email": {target.Email}, "password": {password}})
	}
	require.Equal(t, continuePath, signin(temp).location)
	require.Equal(t, 303, action("revoke").status)
	require.Equal(t, signInPath, member.visit(t, continuePath, nil).location)
	reset := path + "/reset-password"
	resetFields := url.Values{"confirmation": {accountTicket(t, admin.visit(t, reset, nil))}}
	require.Equal(t, 400, admin.visit(t, path+"/revoke", resetFields).status)
	newSecret := admin.visit(t, reset, resetFields).doc(t).Find("code[data-part=value]").Text()
	require.NotEmpty(t, newSecret)
	require.NotEqual(t, temp, newSecret)
	require.Equal(t, 400, admin.visit(t, reset, resetFields).status)
	require.Equal(t, 401, signin(temp).status)
	require.Equal(t, continuePath, signin(newSecret).location)
	const own = "a private member credential"
	require.Equal(t, 303, member.visit(t, continuePath, url.Values{"password": {own}}).status)
	require.Equal(t, 403, member.visit(t, path+"/revoke", nil).status)
	require.Equal(t, 303, action("reset-factor").status)
	require.Equal(t, 302, member.visit(t, "/library", nil).status)
	require.Equal(t, continuePath, signin(own).location)
	enrol := member.visit(t, continuePath, nil).doc(t)
	href := enrol.Find("a[href^='otpauth://']").AttrOr("href", "")
	key, err := url.Parse(href)
	require.NoError(t, err)
	require.NotEmpty(t, key.Query().Get("secret"))
	require.Equal(t, 302, member.visit(t, "/library", nil).status)
	require.Equal(t, 200, member.visit(t, continuePath, url.Values{"code": {clientCode(t, key.Query().Get("secret"))}}).status)
	require.False(t, c.ORM.User.GetX(ctx, target.ID).MustEnrolFactor)
	require.Equal(t, 303, action("promote").status)
	require.Equal(t, domain.UserRoleAdmin, c.ORM.User.GetX(ctx, target.ID).UserRole)
	require.Equal(t, 302, member.visit(t, usersPath, nil).status)
	require.Equal(t, 303, action("demote").status)
	api := c.ORM.APIKey.Create().SetUser(target).SetName("test").SetTokenHash(strings.Repeat("a", 64)).SetTokenPrefix("fixture").SetScopes([]string{"notes:read"}).SaveX(ctx)
	require.Equal(t, 303, action("deactivate").status)
	closed := c.ORM.User.GetX(ctx, target.ID)
	require.False(t, closed.IsActive)
	require.NotNil(t, closed.DeactivatedAt)
	require.Equal(t, domain.APIKeyStatusRevoked, c.ORM.APIKey.GetX(ctx, api.ID).Status)
	require.Equal(t, 401, signin(own).status)
	assert.NotContains(t, log.String(), temp)
	assert.NotContains(t, log.String(), newSecret)
	assert.Contains(t, log.String(), operator.UUID.String())
	assert.Contains(t, log.String(), target.UUID.String())
}

func TestAdminUsers_RechecksAuthorityAndLastAdministrator(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	server := httptest.NewTLSServer(router)
	t.Cleanup(server.Close)
	ctx := t.Context()
	first := enrolledAdmin(t, c)
	admin := adminBrowser(t, c, server, first)
	path := usersPath + "/" + first.UUID.String()
	for _, key := range []string{"reset-factor", "reset-password", "demote", "deactivate"} {
		assert.Equal(t, 403, admin.visit(t, path+"/"+key, nil).status)
	}
	second := c.ORM.User.Create().SetEmail("second@example.org").SetUserRole(domain.UserRoleAdmin).SaveX(ctx)
	assert.Equal(t, 403, admin.visit(t, path+"/demote", nil).status)
	second = c.ORM.User.UpdateOne(second).SetSecondFactorConfirmedAt(time.Now()).SetSecondFactorSecret(first.SecondFactorSecret).SaveX(ctx)
	other := adminBrowser(t, c, server, second)
	p1, p2 := path+"/demote", usersPath+"/"+second.UUID.String()+"/demote"
	one, two := accountTicket(t, admin.visit(t, p1, nil)), accountTicket(t, other.visit(t, p2, nil))
	out := make(chan int, 2)
	run := func(b loginBrowser, p, token string) {
		status := 0
		defer func() { out <- status }()
		status = b.visit(t, p, url.Values{"confirmation": {token}}).status
	}
	go run(admin, p1, one)
	go run(other, p2, two)
	require.ElementsMatch(t, []int{303, 403}, []int{<-out, <-out})
	survivor := c.ORM.User.Query().Where(user.UserRoleEQ(domain.UserRoleAdmin)).OnlyX(ctx)
	active := adminBrowser(t, c, server, survivor)
	create := usersPath + "/new"
	fields := url.Values{"confirmation": {accountTicket(t, active.visit(t, create, nil))}, "role": {"admin"}, "name": {"Uncreated"}, "email": {"blocked@example.org"}}
	c.ORM.Session.Update().Where(session.UserID(survivor.ID)).SetLastSignInAt(time.Now().Add(-16 * time.Minute)).ExecX(ctx)
	require.Equal(t, 401, active.visit(t, create, fields).status)
	require.Equal(t, 2, c.ORM.User.Query().CountX(ctx))
	assert.Equal(t, 403, tests.NewRequest(t, router, create).Host(serverHost).Cookie(signIn(t, c, survivor)).Header("Sec-Fetch-Site", "cross-site").Post(fields).Do().Code)
	desktop, _, _ := newRouter(t, domain.EditionDesktop)
	for _, p := range []string{usersPath, create, path, p1} {
		assert.Equal(t, 404, tests.NewRequest(t, desktop, p).Do().Code)
		assert.Equal(t, 404, tests.NewRequest(t, desktop, p).Post(fields).Do().Code)
	}
}

// A cancelled revocation must roll back the account, keys and confirmation together.
func TestAdminUsers_InterruptedDeactivationCanRetry(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	server := httptest.NewTLSServer(router)
	t.Cleanup(server.Close)
	ctx := t.Context()
	admin := adminBrowser(t, c, server, enrolledAdmin(t, c))
	target := c.ORM.User.Create().SetEmail("retry@example.org").SaveX(ctx)
	member := adminBrowser(t, c, server, target)
	key := c.ORM.APIKey.Create().SetUser(target).SetName("fixture").SetTokenHash(strings.Repeat("b", 64)).SetTokenPrefix("fixture").SetScopes([]string{"notes:read"}).SaveX(ctx)
	path := usersPath + "/" + target.UUID.String() + "/deactivate"
	fields := url.Values{"confirmation": {accountTicket(t, admin.visit(t, path, nil))}}
	_, err := c.Database.DB.ExecContext(ctx, "CREATE TRIGGER stop_revocation BEFORE DELETE ON sessions BEGIN SELECT RAISE(ABORT,'interrupted'); END")
	require.NoError(t, err)
	require.Equal(t, http.StatusInternalServerError, admin.visit(t, path, fields).status)
	require.True(t, c.ORM.User.GetX(ctx, target.ID).IsActive)
	require.Nil(t, c.ORM.User.GetX(ctx, target.ID).DeactivatedAt)
	require.Equal(t, domain.APIKeyStatusActive, c.ORM.APIKey.GetX(ctx, key.ID).Status)
	require.Equal(t, http.StatusOK, member.visit(t, "/settings/account", nil).status)
	_, err = c.Database.DB.ExecContext(ctx, "DROP TRIGGER stop_revocation")
	require.NoError(t, err)
	require.Equal(t, http.StatusSeeOther, admin.visit(t, path, fields).status)
	require.Equal(t, http.StatusFound, member.visit(t, "/settings/account", nil).status)
}
