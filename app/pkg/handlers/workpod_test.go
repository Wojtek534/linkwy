package handlers

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// Real requests verify the complete no-script workflow and the DOM contract the open-all script consumes.
func TestWorkpod_FormsLinesAndPickers(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	get := func(path string) *tests.Response { return tests.NewRequest(t, router, path).Do() }
	require.Equal(t, http.StatusOK, get("/workpod/new").Code)
	require.Equal(t, http.StatusUnprocessableEntity, post(t, router, "/workpod", url.Values{"name": {" "}, "color": {"blue"}}).Code)
	require.Equal(t, http.StatusUnprocessableEntity, post(t, router, "/workpod", url.Values{"name": {strings.Repeat("é", 76)}, "color": {"blue"}}).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, "/workpod", url.Values{"name": {"Research"}, "color": {"blue"}}).Code)
	pods, err := c.Repository.WorkpodRepository.ListWorkpods(ctx, owner)
	require.NoError(t, err)
	require.Len(t, pods, 1)
	pod := pods[0]
	own := "/workpod/" + pod.UUID.String()
	require.Equal(t, http.StatusOK, get(own+"/edit").Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, own, url.Values{"name": {"Research updated"}, "color": {"teal"}}).Code)
	first := newLink(t, c, c.LocalUser, "First link", "https://first.invalid/")
	second := newLink(t, c, c.LocalUser, "Second link", "https://second.invalid/")
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner, domain.NoteParams{Title: "Project note", Content: "Words"})
	require.NoError(t, err)
	for _, id := range []uuid.UUID{first.UUID, second.UUID, note.UUID} {
		path := "/document/" + id.String() + "/workpods?back=" + url.QueryEscape(own)
		require.Equal(t, http.StatusOK, get(path).Code)
		picker := tests.NewRequest(t, router, path).Header("X-Linkwy-Dialog", "1").Do().Document()
		assert.NotEmpty(t, picker.Find("dialog[data-side-panel] input[name=workpod]").Nodes)
		response := post(t, router, path, url.Values{"workpod": {pod.UUID.String()}})
		require.Equal(t, http.StatusSeeOther, response.Code)
		assert.Equal(t, own, param(response.Header().Get("Location"), "result", ""))
	}
	require.Equal(t, http.StatusOK, get(own+"/header/new").Code)
	require.Equal(t, http.StatusUnprocessableEntity, post(t, router, own+"/header", url.Values{"title": {" "}}).Code)
	require.Equal(t, http.StatusUnprocessableEntity, post(t, router, own+"/header", url.Values{"title": {"Header"}, "description": {strings.Repeat("é", 1001)}}).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/header", url.Values{"title": {"Header <script>"}, "description": {"One line"}}).Code)
	lines, err := c.Repository.WorkpodRepository.ListLines(ctx, owner, pod.UUID)
	require.NoError(t, err)
	require.Len(t, lines, 4)
	header := lines[3].Edges.Document
	headerPath := own + "/header/" + header.UUID.String()
	for _, path := range []string{own + "/header/new", headerPath + "/edit"} {
		task := tests.NewRequest(t, router, path).Header("X-Linkwy-Dialog", "1").Do()
		require.Equal(t, http.StatusOK, task.Code)
		assert.Equal(t, 1, task.Document().Find("dialog.lw-pane[data-side-panel] form input[name=title]").Length())
		assert.Equal(t, 1, task.Document().Find("dialog form input[name=description]").Length())
	}
	arranged := get(own + "?arrange=1").Document()
	assert.Equal(t, len(lines), arranged.Find("main [data-row]").Length())
	assert.Equal(t, len(lines), arranged.Find("main [data-sortable] [data-part=handle]").Length())
	for i, line := range lines {
		row := arranged.Find("main [data-row]").Eq(i)
		assert.Equal(t, line.UUID.String(), row.AttrOr("data-order-id", ""))
		assert.Equal(t, line.Edges.Document.UUID.String(), row.AttrOr("data-id", ""))
	}
	assert.Empty(t, get(own).Document().Find("#workpod-order-fold").Nodes)
	require.Equal(t, http.StatusOK, get(headerPath+"/edit").Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, headerPath, url.Values{"title": {"Private header"}, "description": {"Updated"}}).Code)
	page := get(own)
	require.Equal(t, http.StatusOK, page.Code)
	assert.Equal(t, 1, page.Document().Find("main h1").Length())
	assert.Equal(t, 2, page.Document().Find("[data-row][data-address]").Length())
	assert.Equal(t, "https://first.invalid/", page.Document().Find("[data-row][data-type=link]").First().AttrOr("data-address", ""))
	assert.Equal(t, 1, page.Document().Find(".lw-heading [data-menu] button[data-hook=open-all][hidden][data-hook-message]").Length())
	assert.Equal(t, 1, page.Document().Find("[data-row][data-type=header]").Length())
	assert.Contains(t, get("/workpod").Body.String(), "3 items")
	assert.NotContains(t, get("/library").Body.String(), "Private header")
	assert.Zero(t, get("/search?q=Private%20header").Document().Find("[data-part=result]").Length())
	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/order", url.Values{"order": {lines[3].UUID.String(), lines[2].UUID.String(), lines[1].UUID.String(), lines[0].UUID.String()}}).Code)
	page = get(own)
	assert.Equal(t, "header", page.Document().Find("[data-row]").First().AttrOr("data-type", ""))
	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/order?move=down&id="+lines[3].UUID.String(), nil).Code)
	assert.Equal(t, "note", get(own).Document().Find("[data-row]").First().AttrOr("data-type", ""))
	// Bulk addition must refuse an already present link, not silently duplicate it.
	require.Equal(t, http.StatusBadRequest, post(t, router, "/library/bulk?action="+bulkAddWorkpod, url.Values{"item": {first.UUID.String()}, "workpod": {pod.UUID.String()}}).Code)
	other, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner, domain.WorkpodParams{Name: "Second workpod", Color: domain.ColorBlue})
	require.NoError(t, err)
	assert.Contains(t, post(t, router, "/library/bulk?action="+bulkAddWorkpod, url.Values{"item": {first.UUID.String()}}).Body.String(), "Add 1 item to a workpod")
	require.Equal(t, http.StatusSeeOther, post(t, router, "/library/bulk?action="+bulkAddWorkpod, url.Values{"item": {first.UUID.String()}, "workpod": {other.UUID.String()}}).Code)
	assert.Contains(t, get("/workpod/"+other.UUID.String()).Body.String(), "First link")
	assert.Contains(t, get(own).Body.String(), "First link")
	for _, path := range []string{"/link/" + first.UUID.String() + "/pane", "/note/" + note.UUID.String() + "/pane"} {
		pane := get(path)
		require.Equal(t, http.StatusOK, pane.Code)
		assert.Contains(t, pane.Body.String(), "Workpods")
		details := pane.Document().Find(".lw-pane")
		assert.Equal(t, []string{"Open page", "Edit"}, texts(details.Find(`[data-part="actions"] > a.lw-button`)))
		assert.Equal(t, 3, details.Find(`dd summary[data-size="small"][aria-label]`).Length())
		assert.Empty(t, details.Find(`dd [data-part="none"]`).Nodes)
		assert.Equal(t, 1, details.Find(`[data-part="actions"] > details[data-align="end"] [role="separator"] + li:last-child button[data-variant="danger"]`).Length())
	}
	tag, err := c.ORM.Tag.Create().SetUserID(owner).SetName("Research tag").Save(ctx)
	require.NoError(t, err)
	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/tags", url.Values{"tag": {tag.UUID.String()}}).Code)
	assert.Equal(t, 1, get(own+"/tags").Document().Find("input[checked][value='"+tag.UUID.String()+"']").Length())
	remove := own + "/line/" + lines[3].UUID.String() + "/remove"
	require.Equal(t, http.StatusOK, get(remove+"?confirmed=1").Code, "a permanent header removal first confirms")
	require.Equal(t, http.StatusSeeOther, post(t, router, remove, url.Values{"confirmed": {"1"}}).Code)
	exists, err := c.ORM.Document.Query().Where(document.ID(header.ID)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, exists)
	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/line/"+lines[0].UUID.String()+"/remove", nil).Code)
	assert.Contains(t, get("/library").Body.String(), "First link")

	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/delete", nil).Code)
	require.Equal(t, http.StatusNotFound, get(own).Code)
	assert.Contains(t, get("/library").Body.String(), "Project note")
}
