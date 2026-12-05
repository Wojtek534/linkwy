package handlers

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// Signed server sessions prove both foreign parent IDs and foreign nested IDs answer 404 on every route.
func TestWorkpod_Access(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	ctx := t.Context()
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(ctx)
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(ctx)
	require.NoError(t, err)
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: "Private workpod", Color: domain.ColorBlue})
	require.NoError(t, err)
	theirs, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, other.ID, domain.WorkpodParams{Name: "Other workpod", Color: domain.ColorBlue})
	require.NoError(t, err)
	header, err := c.Repository.WorkpodRepository.AddHeader(ctx, owner.ID, pod.UUID, domain.HeaderParams{Title: "Private header"})
	require.NoError(t, err)
	lines, err := c.Repository.WorkpodRepository.ListLines(ctx, owner.ID, pod.UUID)
	require.NoError(t, err)
	doc := newLink(t, c, owner, "Private link", "https://private.invalid/")
	foreign := newLink(t, c, other, "Other link", "https://other.invalid/")
	tag, err := c.ORM.Tag.Create().SetUserID(owner.ID).SetName("Private tag").Save(ctx)
	require.NoError(t, err)
	cookie := signIn(t, c, other)
	get := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	send := func(path string, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	own := "/workpod/" + pod.UUID.String()
	nested := own + "/header/" + header.UUID.String()
	documentPath := "/document/" + doc.UUID.String() + "/workpods"
	for _, path := range []string{own, own + "/edit", own + "/header/new", nested + "/edit", own + "/tags", documentPath} {
		assert.Equal(t, http.StatusNotFound, get(path).Code, "GET %s", path)
	}
	values := url.Values{"name": {"Stolen"}, "color": {"blue"}, "title": {"Stolen"}, "confirmed": {"1"}, "order": {lines[0].UUID.String()}}
	for _, path := range []string{own, own + "/header", nested, own + "/order", own + "/line/" + lines[0].UUID.String() + "/remove", own + "/delete", own + "/tags", documentPath} {
		assert.Equal(t, http.StatusNotFound, send(path, values).Code, "POST %s", path)
	}
	ownOther := "/workpod/" + theirs.UUID.String()
	for _, path := range []string{ownOther + "/header/" + header.UUID.String() + "/edit"} {
		assert.Equal(t, http.StatusNotFound, get(path).Code)
	}
	for _, path := range []string{ownOther + "/header/" + header.UUID.String(), ownOther + "/line/" + lines[0].UUID.String() + "/remove", ownOther + "/order?move=up&id=" + lines[0].UUID.String()} {
		assert.Equal(t, http.StatusNotFound, send(path, values).Code, path)
	}
	assert.Equal(t, http.StatusNotFound, send(ownOther+"/order", url.Values{"order": {lines[0].UUID.String()}}).Code)
	assert.Equal(t, http.StatusNotFound, send(ownOther+"/tags", url.Values{"tag": {tag.UUID.String()}}).Code)
	assert.Equal(t, http.StatusNotFound, send("/document/"+foreign.UUID.String()+"/workpods", url.Values{"workpod": {pod.UUID.String()}}).Code)
	for _, selection := range []url.Values{{"item": {doc.UUID.String()}, "workpod": {theirs.UUID.String()}}, {"item": {foreign.UUID.String()}, "workpod": {pod.UUID.String()}}} {
		assert.Equal(t, http.StatusNotFound, send("/library/bulk?action="+bulkAddWorkpod, selection).Code)
	}
	assert.NotContains(t, get("/workpod").Body.String(), "Private workpod")
	assert.NotContains(t, get("/workpod").Body.String(), "Private header")
	assert.Equal(t, "Private workpod", c.ORM.Workpod.GetX(ctx, pod.ID).Name)
	assert.Nil(t, c.ORM.Workpod.GetX(ctx, pod.ID).DeletedAt)
	// Static creation and list routes contain no foreign identifier; they remain available to each user.
	assert.Equal(t, http.StatusOK, get("/workpod/new").Code)
	assert.Equal(t, http.StatusSeeOther, send("/workpod", url.Values{"name": {"Mine"}, "color": {"blue"}}).Code)
	assert.Equal(t, http.StatusNotFound, get("/workpod/"+uuid.NewString()).Code)
}
