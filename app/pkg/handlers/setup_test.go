package handlers

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func TestSetup_LocalInstallationOnly(t *testing.T) {
	c, log := tests.NewContainer(t, domain.EditionServer)
	c.Config.HTTP.Host = "127.0.0.1"
	router, err := NewRouter(c)
	require.NoError(t, err)
	request := func(path string) *tests.Request {
		return tests.NewRequest(t, router, path).From("127.0.0.1:10001").Host("localhost:8080")
	}
	require.Equal(t, "/setup", request("/").Do().Header().Get("Location"))
	get := request("/setup").Do()
	require.Equal(t, http.StatusOK, get.Code)
	assert.Equal(t, 1, get.Document().Find(`input[type="password"][autocomplete="new-password"]`).Length())
	for _, req := range []*tests.Request{request("/setup").Host(serverHost), request("/setup").Host("localhost:8888"), request("/setup").From("192.0.2.2:3001"), request("/setup").Header("X-Forwarded-Proto", "https"), request("/setup").Header("Forwarded", "for=127.0.0.1")} {
		assert.Equal(t, http.StatusNotFound, req.Do().Code)
	}
	body := url.Values{"name": {"Pat"}, "email": {"pat@example.org"}, "password": {"a private phrase in a fixture"}}
	require.Equal(t, http.StatusForbidden, request("/setup").Post(body).Header("Sec-Fetch-Site", "cross-site").Do().Code)
	invalid := request("/setup?password=the-query-must-not-be-used").Post(url.Values{"name": {"Pat"}, "email": {"pat@example.org"}}).Header("Sec-Fetch-Site", sameOrigin).Do()
	require.Equal(t, http.StatusUnprocessableEntity, invalid.Code)
	assert.NotContains(t, invalid.Body.String(), "the-query-must-not-be-used")
	body.Set("email", "invalid")
	invalid = request("/setup").Post(body).Header("Sec-Fetch-Site", sameOrigin).Do()
	require.Equal(t, http.StatusUnprocessableEntity, invalid.Code)
	assert.NotContains(t, invalid.Body.String(), body.Get("password"))
	body.Set("email", " PAT@example.org ")
	created := request("/setup").Post(body).Header("Sec-Fetch-Site", sameOrigin).Do()
	require.Equal(t, http.StatusCreated, created.Code)
	assert.Contains(t, created.Document().Find("h1").Text(), "Administrator created")
	assert.NotContains(t, created.Body.String(), body.Get("password"))
	assert.NotContains(t, log.String(), body.Get("password"))
	owner := c.ORM.User.Query().OnlyX(t.Context())
	assert.Equal(t, "pat@example.org", owner.Email)
	assert.Equal(t, domain.UserRoleAdmin, owner.UserRole)
	assert.True(t, owner.IsFirstLogin)
	assert.True(t, strings.HasPrefix(owner.Password, "$argon2id$"))
	assert.Nil(t, owner.SecondFactorConfirmedAt)
	assert.Zero(t, c.ORM.Session.Query().CountX(t.Context()))
	assert.Equal(t, http.StatusNotFound, request("/setup").Do().Code)
	assert.Equal(t, http.StatusNotFound, request("/setup").Post(body).Header("Sec-Fetch-Site", sameOrigin).Do().Code)
	c.ORM.User.DeleteOne(owner).ExecX(t.Context())
	assert.Equal(t, http.StatusNotFound, request("/setup").Do().Code, "deleting a row cannot reopen setup")
	desktop, _, _ := newRouter(t, domain.EditionDesktop)
	assert.Equal(t, http.StatusNotFound, tests.NewRequest(t, desktop, "/setup").Do().Code)
}
