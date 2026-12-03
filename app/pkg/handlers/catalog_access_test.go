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

// The database and signed sessions prove that every object-bearing route returns 404 to another user.
func TestCatalog_AnotherUsersObjectsAreNotFound(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	root, err := c.Repository.CatalogRepository.CreateCatalog(t.Context(), owner.ID, domain.CatalogParams{Name: "Private catalog", Color: domain.ColorBlue})
	require.NoError(t, err)
	theirs, err := c.Repository.CatalogRepository.CreateCatalog(t.Context(), other.ID, domain.CatalogParams{Name: "Other catalog", Color: domain.ColorGray})
	require.NoError(t, err)
	link := newLink(t, c, owner, "Private link", "https://example.com/")
	cookie := signIn(t, c, other)
	get := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	send := func(path string, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	own := "/catalog/" + root.UUID.String()
	document := "/document/" + link.UUID.String() + "/catalogs"
	for _, path := range []string{own + "/edit", own + "/tags", document, "/library/catalog/" + root.UUID.String(), "/catalog/new?parent=" + root.UUID.String()} {
		assert.Equal(t, http.StatusNotFound, get(path).Code, "GET %s", path)
	}
	for _, path := range []string{own, own + "/move", own + "/delete", own + "/tags", document} {
		assert.Equal(t, http.StatusNotFound, send(path, url.Values{"name": {"Taken"}, "color": {"blue"}, "confirmed": {"1"}}).Code, "POST %s", path)
	}
	assert.Equal(t, http.StatusNotFound, send("/catalog", url.Values{"name": {"Child"}, "color": {"blue"}, "parent": {root.UUID.String()}}).Code)
	assert.Equal(t, http.StatusNotFound, send("/catalog/"+theirs.UUID.String()+"/move", url.Values{"parent": {root.UUID.String()}}).Code)
	assert.Equal(t, http.StatusNotFound, send("/catalog/order?parent="+root.UUID.String(), url.Values{}).Code)
	assert.Equal(t, http.StatusNotFound, send("/catalog/order", url.Values{"order": {root.UUID.String()}}).Code)
	for _, action := range []string{bulkAddCatalog, bulkRemoveCatalog} {
		assert.Equal(t, http.StatusNotFound, send("/library/bulk?action="+action, url.Values{"item": {link.UUID.String()}, "catalog": {theirs.UUID.String()}}).Code)
	}
	assert.NotContains(t, get("/library").Body.String(), "Private catalog")
	assert.Nil(t, c.ORM.Catalog.GetX(t.Context(), root.ID).DeletedAt)
	assert.Equal(t, "Private catalog", c.ORM.Catalog.GetX(t.Context(), root.ID).Name)
}
