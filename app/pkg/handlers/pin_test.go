package handlers

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func TestPin_AllKindsAndDashboard(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	link := newLink(t, c, c.LocalUser, "Pinned link", "https://pin.invalid/")
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner, domain.NoteParams{Title: "Pinned note"})
	require.NoError(t, err)
	cat, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner, domain.CatalogParams{Name: "Pinned catalog", Color: domain.ColorBlue})
	require.NoError(t, err)
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner, domain.WorkpodParams{Name: "Pinned pod", Color: domain.ColorBlue})
	require.NoError(t, err)
	board, err := c.Repository.WorkspaceRepository.CreateWorkspace(ctx, owner, domain.WorkspaceParams{Name: "Pinned board", Color: domain.ColorBlue})
	require.NoError(t, err)
	get := func(path string) *tests.Response { return tests.NewRequest(t, router, path).Do() }
	for kind, id := range map[domain.PinType]uuid.UUID{domain.PinTypeLink: link.UUID, domain.PinTypeNote: note.UUID, domain.PinTypeCatalog: cat.UUID, domain.PinTypeWorkpod: pod.UUID, domain.PinTypeWorkspace: board.UUID} {
		path := "/pin/" + string(kind) + "/" + id.String()
		for range 2 {
			require.Equal(t, http.StatusSeeOther, post(t, router, path, nil).Code)
		}
	}
	for _, path := range []string{"/workspace/" + board.UUID.String(), "/workpod/" + pod.UUID.String(), "/library/catalog/" + cat.UUID.String(), "/link/" + link.UUID.String()} {
		heading := get(path).Document().Find("main .lw-heading")
		require.Equal(t, 1, heading.Find(`[data-menu] form[action^="/pin/"][action*="/remove"]`).Length(), path)
		assert.Equal(t, "Unpin", strings.TrimSpace(heading.Find(`[data-menu] form[action^="/pin/"] button`).Text()), path)
	}
	pins := func() []string {
		return get("/library").Document().Find("#sidebar-pinned [data-sortable-item]").Map(func(_ int, row *goquery.Selection) string { return row.AttrOr("data-id", "") })
	}
	initial := pins()
	require.Len(t, initial, 3)
	ordered := []string{initial[2], initial[0], initial[1]}
	require.Equal(t, http.StatusSeeOther, post(t, router, "/pin/order", url.Values{"order": ordered}).Code)
	assert.Equal(t, ordered, pins())
	assert.Equal(t, http.StatusNotFound, post(t, router, "/pin/order", url.Values{"order": {initial[0], initial[0], initial[2]}}).Code)
	assert.Equal(t, ordered, pins())
	assert.Contains(t, get("/library").Document().Find("#sidebar-pinned").Text(), "Pinned catalog")
	for _, path := range []string{"/link/" + link.UUID.String() + "/pane", "/note/" + note.UUID.String() + "/pane"} {
		pane := get(path)
		assert.Contains(t, pane.Body.String(), "Unpin")
		assert.Contains(t, pane.Body.String(), "/remove")
	}
	dashboard := get("/dashboard")
	require.Equal(t, http.StatusOK, dashboard.Code)
	assert.Equal(t, 2, dashboard.Document().Find(".lw-panel").Length())
	assert.Contains(t, dashboard.Document().Find("#pinned-link").Text(), "Pinned link")
	require.Equal(t, http.StatusSeeOther, post(t, router, "/dashboard/customize?kind=catalog&visible=0", nil).Code)
	assert.NotContains(t, get("/library").Document().Find("#sidebar-pinned").Text(), "Pinned catalog")
	assert.Zero(t, get("/dashboard").Document().Find("#dashboard-pinned-catalog").Length())
	require.Equal(t, http.StatusSeeOther, post(t, router, "/dashboard/customize?kind=link&visible=0", nil).Code)
	assert.Zero(t, get("/dashboard").Document().Find("#pinned-link").Length())
	_, err = c.Repository.DocumentRepository.MarkDeleted(ctx, owner, []uuid.UUID{link.UUID})
	require.NoError(t, err)
	assert.NotContains(t, get("/dashboard").Body.String(), "Pinned link</a>")
	require.Equal(t, http.StatusSeeOther, post(t, router, "/pin/catalog/"+cat.UUID.String()+"/remove", nil).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, "/dashboard/customize?kind=catalog&visible=1", url.Values{}).Code)
	assert.NotContains(t, get("/library").Document().Find("#sidebar-pinned").Text(), "Pinned catalog")
}

func TestPin_ForeignTargets(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	ctx := t.Context()
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(ctx)
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(ctx)
	require.NoError(t, err)
	link := newLink(t, c, owner, "Private link", "https://private.invalid/")
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Private note"})
	require.NoError(t, err)
	cat, err := c.ORM.Catalog.Create().SetUserID(owner.ID).SetName("Private catalog").Save(ctx)
	require.NoError(t, err)
	pod, err := c.ORM.Workpod.Create().SetUserID(owner.ID).SetName("Private pod").Save(ctx)
	require.NoError(t, err)
	board, err := c.ORM.Workspace.Create().SetUserID(owner.ID).SetName("Private board").Save(ctx)
	require.NoError(t, err)
	cookie := signIn(t, c, other)
	for kind, id := range map[domain.PinType]uuid.UUID{domain.PinTypeLink: link.UUID, domain.PinTypeNote: note.UUID, domain.PinTypeCatalog: cat.UUID, domain.PinTypeWorkpod: pod.UUID, domain.PinTypeWorkspace: board.UUID} {
		for _, suffix := range []string{"", "/remove"} {
			response := tests.NewRequest(t, router, "/pin/"+string(kind)+"/"+id.String()+suffix).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(nil).Do()
			assert.Equal(t, http.StatusNotFound, response.Code)
		}
	}
}

func TestPin_WorkpodRowsAndPaneReturn(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	link := newLink(t, c, c.LocalUser, "Row link", "https://row.invalid/")
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner, domain.NoteParams{Title: "Row note"})
	require.NoError(t, err)
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner, domain.WorkpodParams{Name: "Pin rows", Color: domain.ColorBlue})
	require.NoError(t, err)
	_, err = c.Repository.WorkpodRepository.AddHeader(ctx, owner, pod.UUID, domain.HeaderParams{Title: "Private header"})
	require.NoError(t, err)
	require.NoError(t, c.Repository.WorkpodRepository.AddDocuments(ctx, owner, pod.UUID, []uuid.UUID{link.UUID, note.UUID}))
	for _, tt := range []struct {
		name string
		kind domain.PinType
		id   uuid.UUID
	}{{"link", domain.PinTypeLink, link.UUID}, {"note", domain.PinTypeNote, note.UUID}} {
		t.Run(tt.name, func(t *testing.T) {
			for _, pinned := range []bool{false, true} {
				page := tests.NewRequest(t, router, "/workpod/"+pod.UUID.String()).Do()
				suffix := ""
				if pinned {
					suffix = "/remove"
				}
				target := "/pin/" + string(tt.kind) + "/" + tt.id.String() + suffix
				assert.Equal(t, 1, page.Document().Find("form").FilterFunction(func(_ int, s *goquery.Selection) bool {
					a, _ := s.Attr("action")
					return strings.HasPrefix(a, target+"?")
				}).Length())
				pane := tests.NewRequest(t, router, "/"+string(tt.kind)+"/"+tt.id.String()+"/pane?back="+url.QueryEscape("/library?filter=links")).Do()
				action, ok := pane.Document().Find("form").FilterFunction(func(_ int, s *goquery.Selection) bool {
					a, _ := s.Attr("action")
					return strings.HasPrefix(a, target+"?")
				}).Attr("action")
				require.True(t, ok)
				submitted := post(t, router, action, nil)
				require.Equal(t, http.StatusSeeOther, submitted.Code)
				assert.Equal(t, "/library?filter=links", submitted.Header().Get("Location"))
				landing := tests.NewRequest(t, router, submitted.Header().Get("Location")).Do()
				assert.Equal(t, http.StatusOK, landing.Code)
				assert.Equal(t, 1, landing.Document().Find(".lw-shell").Length())
			}
		})
	}
}

func TestDashboard_HideIntentIsSafeToRepeat(t *testing.T) {
	router, _, _ := newRouter(t, domain.EditionDesktop)
	for range 2 {
		require.Equal(t, http.StatusSeeOther, post(t, router, "/dashboard/customize?kind=link&visible=0", nil).Code)
		page := tests.NewRequest(t, router, "/dashboard").Do()
		assert.Zero(t, page.Document().Find("#pinned-link").Length())
		assert.Equal(t, 1, page.Document().Find("#pinned-note").Length())
	}
}
