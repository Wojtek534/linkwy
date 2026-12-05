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

// Signed server sessions prove foreign board, workpod and card identifiers are refused on every route.
func TestWorkspace_Access(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	ctx := t.Context()
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(ctx)
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(ctx)
	require.NoError(t, err)
	board, err := c.Repository.WorkspaceRepository.CreateWorkspace(ctx, owner.ID, domain.WorkspaceParams{Name: "Private board", Color: domain.ColorBlue})
	require.NoError(t, err)
	theirs, err := c.Repository.WorkspaceRepository.CreateWorkspace(ctx, other.ID, domain.WorkspaceParams{Name: "Other board", Color: domain.ColorBlue})
	require.NoError(t, err)
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: "Private pod", Color: domain.ColorBlue})
	require.NoError(t, err)
	otherPod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, other.ID, domain.WorkpodParams{Name: "Other pod", Color: domain.ColorBlue})
	require.NoError(t, err)
	require.NoError(t, c.Repository.WorkspaceRepository.AddCard(ctx, owner.ID, board.UUID, pod.UUID))
	cookie := signIn(t, c, other)
	get := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	send := func(path string, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	own := "/workspace/" + board.UUID.String()
	card := own + "/card/" + pod.UUID.String()
	for _, path := range []string{own, own + "/edit", own + "?arrange=1"} {
		assert.Equal(t, http.StatusNotFound, get(path).Code, path)
	}
	values := url.Values{"name": {"Stolen"}, "color": {"blue"}, "workpod": {otherPod.UUID.String()}, "size": {"1_2"}, "limit": {"3"}, "confirmed": {"1"}}
	for _, path := range []string{own, own + "/card", card, card + "/remove", own + "/cards/order", own + "/delete", own + "/card?create=1"} {
		assert.Equal(t, http.StatusNotFound, send(path, values).Code, path)
	}
	assert.Equal(t, http.StatusNotFound, send("/workspace/order", url.Values{"order": {board.UUID.String()}}).Code)
	otherBoard := "/workspace/" + theirs.UUID.String()
	for _, path := range []string{otherBoard + "/card", otherBoard + "/card/" + pod.UUID.String(), otherBoard + "/card/" + pod.UUID.String() + "/remove"} {
		assert.Equal(t, http.StatusNotFound, send(path, url.Values{"workpod": {pod.UUID.String()}}).Code, path)
	}
	assert.Equal(t, http.StatusNotFound, send(otherBoard+"/cards/order", url.Values{"order": {pod.UUID.String()}}).Code)
	assert.Equal(t, "Private board", c.ORM.Workspace.GetX(ctx, board.ID).Name)
	assert.Nil(t, c.ORM.Workspace.GetX(ctx, board.ID).DeletedAt)
	assert.NotContains(t, get("/library").Body.String(), "Private board")
}
