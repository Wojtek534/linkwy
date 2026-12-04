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

// It needs signed server sessions: all object-bearing tag routes refuse another user's objects.
func TestTag_AnotherUsersObjectsAreNotFound(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	target, err := c.Repository.TagRepository.CreateTag(t.Context(), owner.ID, domain.TagParams{Name: "Private tag", Color: domain.ColorBlue})
	require.NoError(t, err)
	theirs, err := c.Repository.TagRepository.CreateTag(t.Context(), other.ID, domain.TagParams{Name: "Own tag", Color: domain.ColorPink})
	require.NoError(t, err)
	link := newLink(t, c, owner, "Private link", "https://example.com/")
	ownLink := newLink(t, c, other, "Other link", "https://other.example/")
	cookie := signIn(t, c, other)
	get := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	send := func(path string, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	own := "/tag/" + target.UUID.String()
	document := "/document/" + link.UUID.String() + "/tags"
	for _, path := range []string{own + "/edit", document, "/library/tag/" + target.UUID.String()} {
		assert.Equal(t, http.StatusNotFound, get(path).Code, "GET %s", path)
	}
	for _, path := range []string{own, own + "/delete", document} {
		assert.Equal(t, http.StatusNotFound, send(path, url.Values{"name": {"Taken"}, "color": {"blue"}, "confirmed": {"1"}}).Code, "POST %s", path)
	}
	assert.Equal(t, http.StatusNotFound, send("/tag/order", url.Values{"order": {target.UUID.String()}}).Code)
	assert.Equal(t, http.StatusNotFound, send("/tag/order?move=up&id="+target.UUID.String(), nil).Code)
	assert.Equal(t, http.StatusNotFound, send("/document/"+ownLink.UUID.String()+"/tags", url.Values{"tag": {target.UUID.String()}}).Code)
	for _, action := range []string{bulkAddTag, bulkRemoveTag} {
		assert.Equal(t, http.StatusNotFound, send("/library/bulk?action="+action, url.Values{"item": {link.UUID.String()}, "tag": {theirs.UUID.String()}}).Code)
		assert.Equal(t, http.StatusNotFound, send("/library/bulk?action="+action, url.Values{"item": {ownLink.UUID.String()}, "tag": {target.UUID.String()}}).Code)
	}
	settings := get("/settings/tags")
	require.Equal(t, http.StatusOK, settings.Code)
	assert.NotContains(t, settings.Body.String(), "Private tag")
	assert.Contains(t, settings.Body.String(), "Own tag")
	assert.Equal(t, http.StatusOK, get("/tag/new").Code)
	assert.Equal(t, http.StatusSeeOther, send("/tag", url.Values{"name": {"Private tag"}, "color": {"blue"}}).Code, "the same name is available to another user")
	assert.Equal(t, "Private tag", c.ORM.Tag.GetX(t.Context(), target.ID).Name)
}
