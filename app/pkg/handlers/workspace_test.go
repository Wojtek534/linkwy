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
	actions := get(own).Document().Find(`main .lw-heading [data-part="actions"]`)
	assert.Equal(t, "Arrange", actions.Find("a[data-size=square]").AttrOr("aria-label", ""))
	assert.Equal(t, "Add workpod", strings.TrimSpace(actions.ChildrenFiltered("a").Last().Text()))
	assert.Equal(t, 1, get(own+"?arrange=1").Document().Find(`main .lw-heading a[title="Done arranging"] [data-icon=check]`).Length())
	assert.Equal(t, 1, actions.ChildrenFiltered(`a[data-variant="accent"]`).Length())
	assert.Empty(t, actions.ChildrenFiltered("form").Nodes)
	assert.Equal(t, []string{"Edit workspace", "Pin", "Delete workspace"}, texts(actions.Find(`[role="menuitem"]`)))
	assert.Equal(t, 1, actions.Find(`[role="separator"] + li button[data-variant="danger"]`).Length())
	require.Equal(t, http.StatusOK, get(own+"/edit").Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, own, url.Values{"name": {"Updated board"}, "color": {"blue"}}).Code)
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner, domain.WorkpodParams{Name: "Pod", Color: domain.ColorBlue})
	require.NoError(t, err)
	dialog := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Header("X-Linkwy-Dialog", "1").Do()
	}
	for _, path := range []string{"/workspace/new", own + "/edit", "/workpod/new", "/workpod/" + pod.UUID.String() + "/edit"} {
		task := dialog(path)
		require.Equal(t, http.StatusOK, task.Code)
		assert.Equal(t, 1, task.Document().Find("dialog[data-dialog] form input[name=name]").Length(), path)
		assert.Equal(t, 1, task.Document().Find("form button[data-dialog-close]").Length(), path)
		assert.Equal(t, 1, task.Document().Find("dialog[data-side-panel] [data-panel-close]").Length(), path)
		assert.Empty(t, task.Document().Find("main").Nodes)
	}
	add := dialog(own + "?add_workpod=1").Document()
	assert.Equal(t, 2, add.Find(`dialog.lw-pane > header > [data-panel-close] + [data-pane-tabs] [data-tabs]:not([data-variant]) a`).Length())
	assert.Equal(t, 2, add.Find("dialog form").Length())
	assert.Equal(t, 1, add.Find("dialog[data-side-panel] form input[name=name]").Length())
	assert.Equal(t, 1, add.Find("dialog[data-side-panel] > [data-picker]").Length())
	assert.Equal(t, "checkbox", add.Find("input[name=workpod]").AttrOr("type", ""))
	assert.Equal(t, pod.UUID.String(), add.Find("input[name=workpod]").AttrOr("value", ""))
	assert.Equal(t, "blue", add.Find("input[name=color]:checked").AttrOr("value", ""))
	assert.Equal(t, 2, add.Find("[data-part=tab]").Length())
	assert.Equal(t, 2, add.Find("input[name=_csrf]").Length())
	for i := range 5 {
		doc := newLink(t, c, c.LocalUser, "Line "+strings.Repeat("x", i+1), "https://"+strings.Repeat("x", i+1)+".invalid/")
		require.NoError(t, c.Repository.WorkpodRepository.AddDocuments(ctx, owner, pod.UUID, []uuid.UUID{doc.UUID}))
	}
	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/card", url.Values{"workpod": {pod.UUID.String()}}).Code)
	onlyNew := dialog(own + "?add_workpod=1").Document()
	assert.Equal(t, 1, onlyNew.Find("dialog[data-side-panel] form").Length())
	assert.Empty(t, onlyNew.Find("input[name=workpod]").Nodes)
	assert.Empty(t, get(own).Document().Find("main #workspace-add").Nodes)
	require.Equal(t, http.StatusUnprocessableEntity, post(t, router, own+"/card?create=1", url.Values{"name": {"Invalid"}, "color": {"wrong"}}).Code)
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

	require.Equal(t, http.StatusSeeOther, post(t, router, "/workspace", url.Values{"name": {"Home"}, "color": {"blue"}}).Code)
	sidebar := get(own).Document().Find("#sidebar-workspaces")
	assert.Equal(t, 2, sidebar.Find("[data-sortable-item]").Length())
	assert.Equal(t, 1, sidebar.Find("[data-arrange-sidebar]").Length())
	assert.Equal(t, 1, sidebar.Find("form#sidebar-order").Length())

	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/delete", nil).Code)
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

// A failed batch adds nothing, even when its first workpod was available.
func TestWorkspace_AddSeveralWorkpods(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	s := seed(t, c, c.LocalUser)
	ctx := t.Context()
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, c.LocalUser.ID, domain.WorkpodParams{Name: "Another", Color: domain.ColorTeal})
	require.NoError(t, err)
	path := "/workspace/" + s.workspace.UUID.String()
	picker := tests.NewRequest(t, router, path+"?add_workpod=1").Header("X-Linkwy-Dialog", "1").Do().Document()
	assert.Equal(t, 2, picker.Find("[data-batch] input[type=checkbox]").Length())
	assert.Equal(t, 1, picker.Find("[data-batch] [data-color=gray]").Length())
	assert.Equal(t, 1, picker.Find("[data-pick-all]").Length())
	add := func(ids ...string) int { return post(t, router, path+"/card", url.Values{"workpod": ids}).Code }
	assert.Equal(t, http.StatusBadRequest, add())
	assert.Equal(t, http.StatusBadRequest, add(s.loose.UUID.String(), s.onBoard.UUID.String()))
	require.Equal(t, http.StatusSeeOther, add(s.loose.UUID.String(), pod.UUID.String()))
	cards, err := c.Repository.WorkspaceRepository.GetBoard(ctx, c.LocalUser.ID, s.workspace.UUID)
	require.NoError(t, err)
	require.Len(t, cards, 3)
	assert.Equal(t, s.loose.ID, cards[1].Card.WorkpodID)
	assert.Equal(t, domain.ColorGray, cards[1].Card.Color)
	assert.Equal(t, pod.ID, cards[2].Card.WorkpodID)
	assert.Equal(t, domain.ColorTeal, cards[2].Card.Color)
}
