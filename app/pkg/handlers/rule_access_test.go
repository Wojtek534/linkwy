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

// It needs signed server sessions: a second user can reach no rule or target of the first.
func TestRule_AnotherUsersObjectsAreNotFound(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	catalog, err := c.Repository.CatalogRepository.CreateCatalog(t.Context(), owner.ID, domain.CatalogParams{Name: "Private catalog", Color: domain.ColorBlue})
	require.NoError(t, err)
	tag, err := c.Repository.TagRepository.CreateTag(t.Context(), owner.ID, domain.TagParams{Name: "Private tag", Color: domain.ColorPink})
	require.NoError(t, err)
	target := domain.RuleTarget{Kind: domain.RuleTypeCatalog, UUID: catalog.UUID}
	record, err := c.Repository.RuleRepository.CreateRule(t.Context(), owner.ID, domain.RuleParams{Target: target, Pattern: "private.example"})
	require.NoError(t, err)
	cookie := signIn(t, c, other)
	get := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	send := func(path string, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	for _, path := range []string{"/library/catalog/" + catalog.UUID.String() + "?tab=rules", "/library/tag/" + tag.UUID.String() + "?tab=rules", "/rule/" + record.UUID.String() + "/edit"} {
		assert.Equal(t, http.StatusNotFound, get(path).Code, "GET %s", path)
	}
	own := "/rule/" + record.UUID.String()
	for _, path := range []string{own, own + "/toggle", own + "/delete"} {
		assert.Equal(t, http.StatusNotFound, send(path, url.Values{"pattern": {"taken.example"}, "confirmed": {"1"}}).Code, "POST %s", path)
	}
	for _, target := range []domain.RuleTarget{target, {Kind: domain.RuleTypeTag, UUID: tag.UUID}} {
		values := url.Values{"kind": {string(target.Kind)}, "target": {target.UUID.String()}, "pattern": {"new.example"}}
		assert.Equal(t, http.StatusNotFound, send("/rule", values).Code)
		assert.Equal(t, http.StatusNotFound, send("/rule/apply", values).Code)
	}
	assert.Equal(t, http.StatusNotFound, send("/library/catalog/"+catalog.UUID.String()+"/rules/from-sites", nil).Code)
	settings := get("/settings/rules")
	require.Equal(t, http.StatusOK, settings.Code)
	assert.NotContains(t, settings.Body.String(), "private.example")
	assert.NotContains(t, settings.Body.String(), "Private catalog")
	require.Equal(t, http.StatusSeeOther, send("/rule/apply", nil).Code, "a global job belongs to the current user")
	assert.Equal(t, "private.example", c.ORM.Rule.GetX(t.Context(), record.ID).MatchPattern)
	assert.True(t, c.ORM.Rule.GetX(t.Context(), record.ID).IsActive)
}
