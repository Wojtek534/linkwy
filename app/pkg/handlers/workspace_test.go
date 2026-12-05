package handlers

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// Requests exercise board creation, independent card settings, Arrange, new workpods and removal.
func TestWorkspace_FormsAndCards(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	get := func(path string) *tests.Response { return tests.NewRequest(t, router, path).Do() }
	require.Equal(t, http.StatusOK, get("/workspace/new").Code)
	require.Equal(t, http.StatusUnprocessableEntity, post(t, router, "/workspace", url.Values{"name": {strings.Repeat("é", 76)}, "color": {"blue"}}).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, "/workspace", url.Values{"name": {"Board"}, "color": {"teal"}}).Code)
	boards, err := c.Repository.PlaceRepository.ListWorkspaces(ctx, owner)
	require.NoError(t, err)
	require.Len(t, boards, 1)
	board := boards[0]
	own := "/workspace/" + board.UUID.String()
	require.Equal(t, http.StatusOK, get(own+"/edit").Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, own, url.Values{"name": {"Updated board"}, "color": {"blue"}}).Code)
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner, domain.WorkpodParams{Name: "Pod", Color: domain.ColorBlue})
	require.NoError(t, err)
	for i := range 5 {
		doc := newLink(t, c, c.LocalUser, "Line "+strings.Repeat("x", i+1), "https://"+strings.Repeat("x", i+1)+".invalid/")
		require.NoError(t, c.Repository.WorkpodRepository.AddDocuments(ctx, owner, pod.UUID, []uuid.UUID{doc.UUID}))
	}
	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/card", url.Values{"workpod": {pod.UUID.String()}}).Code)
	card := own + "/card/" + pod.UUID.String()
	require.Equal(t, http.StatusOK, post(t, router, card, nil).Code)
	require.Equal(t, http.StatusUnprocessableEntity, post(t, router, card, url.Values{"size": {"bad"}, "limit": {"3"}, "color": {"blue"}}).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, card, url.Values{"size": {"1_3"}, "limit": {"3"}, "color": {"blue"}}).Code)
	page := get(own)
	require.Equal(t, http.StatusOK, page.Code)
	assert.Equal(t, 3, page.Document().Find(".lw-workpodcard [data-part=line]").Length())
	assert.Equal(t, "2 more", strings.TrimSpace(page.Document().Find("[data-part=more]").Text()))
	assert.Equal(t, "1_3", page.Document().Find(".lw-workpodcard").AttrOr("data-size", ""))
	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/card?create=1", url.Values{"name": {"Created here"}}).Code)
	arranged := get(own + "?arrange=1")
	assert.Equal(t, 2, arranged.Document().Find("[data-sortable-item]").Length())
	cards, err := c.Repository.WorkspaceRepository.GetBoard(ctx, owner, board.UUID)
	require.NoError(t, err)
	require.Len(t, cards, 2)
	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/cards/order", url.Values{"order": {cards[1].Card.Edges.Workpod.UUID.String(), pod.UUID.String()}}).Code)
	assert.Equal(t, "Created here", strings.TrimSpace(get(own).Document().Find(".lw-workpodcard h2").First().Text()))
	require.Equal(t, http.StatusSeeOther, post(t, router, "/workspace/order", url.Values{"order": {board.UUID.String()}}).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, card+"/remove", nil).Code)
	assert.Contains(t, get("/workpod").Body.String(), "Pod")
	require.Equal(t, http.StatusOK, post(t, router, own+"/delete", nil).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/delete", url.Values{"confirmed": {"1"}}).Code)
	require.Equal(t, http.StatusNotFound, get(own).Code)
}

// This acceptance case reproduces the component handoff: a preview consisting of a header must show it
// and the remaining-line link, even when no ordinary document fits within the configured limit.
func TestWorkspace_HeaderOnlyPreviewShowsHeaderAndMore(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	board, err := c.Repository.WorkspaceRepository.CreateWorkspace(ctx, owner, domain.WorkspaceParams{Name: "Header board", Color: domain.ColorBlue})
	require.NoError(t, err)
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner, domain.WorkpodParams{Name: "Header pod", Color: domain.ColorBlue})
	require.NoError(t, err)
	_, err = c.Repository.WorkpodRepository.AddHeader(ctx, owner, pod.UUID, domain.HeaderParams{Title: "First preview header"})
	require.NoError(t, err)
	doc := newLink(t, c, c.LocalUser, "Later link", "https://later.invalid/")
	require.NoError(t, c.Repository.WorkpodRepository.AddDocuments(ctx, owner, pod.UUID, []uuid.UUID{doc.UUID}))
	require.NoError(t, c.Repository.WorkspaceRepository.AddCard(ctx, owner, board.UUID, pod.UUID))
	require.NoError(t, c.Repository.WorkspaceRepository.UpdateCard(ctx, owner, board.UUID, pod.UUID, domain.CardParams{Size: domain.WorkpodSizeHalf, Limit: domain.WorkpodDocumentLimit1, Color: domain.ColorBlue}))
	response := tests.NewRequest(t, router, "/workspace/"+board.UUID.String()).Do()
	require.Equal(t, http.StatusOK, response.Code)
	card := response.Document().Find("article.lw-workpodcard")
	assert.Equal(t, "First preview header", strings.TrimSpace(card.Find("[data-part=header]").Text()))
	assert.Equal(t, "1 more", strings.TrimSpace(card.Find("[data-part=more]").Text()))
	assert.Zero(t, card.Find("[data-part=empty]").Length())
}

func TestWorkspace_PreviewShowsLinkSite(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	link := newLink(t, c, c.LocalUser, "Research link", "https://research.invalid/paper")
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner, domain.WorkpodParams{Name: "Research", Color: domain.ColorBlue})
	require.NoError(t, err)
	require.NoError(t, c.Repository.WorkpodRepository.AddDocuments(ctx, owner, pod.UUID, []uuid.UUID{link.UUID}))
	board, err := c.Repository.WorkspaceRepository.CreateWorkspace(ctx, owner, domain.WorkspaceParams{Name: "Board", Color: domain.ColorBlue})
	require.NoError(t, err)
	require.NoError(t, c.Repository.WorkspaceRepository.AddCard(ctx, owner, board.UUID, pod.UUID))
	response := tests.NewRequest(t, router, "/workspace/"+board.UUID.String()).Do()
	require.Equal(t, http.StatusOK, response.Code)
	assert.Contains(t, response.Document().Find("[data-part='site']").Text(), "research.invalid")
}
