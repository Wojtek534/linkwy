package handlers

import (
	"math"
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// Real delete redirects prove Undo is offered only for an owned object still in the Trash.
func TestTrash_UndoAndPermanentRemoval(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx := t.Context()
	link := newLink(t, c, c.LocalUser, "Undo link", "https://undo.invalid/")
	get := func(path string) *tests.Response { return tests.NewRequest(t, router, path).Do() }
	path := "/link/" + link.UUID.String() + "/delete"
	deleted := post(t, router, path, url.Values{"confirmed": {"1"}})
	require.Equal(t, http.StatusSeeOther, deleted.Code)
	assert.Contains(t, deleted.Header().Get("Location"), "?deleted=link.")
	landing := get(deleted.Header().Get("Location"))
	assert.Equal(t, 1, landing.Document().Find("[data-toasts] > [data-toast]").Length())
	assert.Equal(t, "Undo", landing.Document().Find("[data-toasts] form button").Text())
	trash := get("/library/trash")
	assert.Contains(t, trash.Document().Find("main table").Text(), "Undo link")
	assert.NotContains(t, get("/library").Document().Find("main").Text(), "Undo link")
	undo := "/trash/link/" + link.UUID.String() + "/restore"
	require.Equal(t, http.StatusSeeOther, post(t, router, undo, nil).Code)
	assert.Zero(t, get(deleted.Header().Get("Location")).Document().Find("[data-toasts] > [data-toast]").Length())
	assert.Contains(t, get("/library").Body.String(), "Undo link")
	require.Equal(t, http.StatusNotFound, post(t, router, undo, nil).Code)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(ctx)
	require.NoError(t, err)
	foreign := newLink(t, c, other, "Other deleted link", "https://other.invalid/")
	_, err = c.Repository.DocumentRepository.MarkDeleted(ctx, other.ID, []uuid.UUID{foreign.UUID})
	require.NoError(t, err)
	assert.Zero(t, get("/library?deleted=link."+foreign.UUID.String()).Document().Find("[data-toasts] > [data-toast]").Length())
	for _, suffix := range []string{"restore", "delete"} {
		assert.Equal(t, http.StatusNotFound, post(t, router, "/trash/link/"+foreign.UUID.String()+"/"+suffix, nil).Code)
	}
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, c.LocalUser.ID, domain.WorkpodParams{Name: "Permanent pod", Color: domain.ColorBlue})
	require.NoError(t, err)
	_, err = c.Repository.WorkpodRepository.AddHeader(ctx, c.LocalUser.ID, pod.UUID, domain.HeaderParams{Title: "Private header"})
	require.NoError(t, err)
	require.NoError(t, c.Repository.WorkpodRepository.MarkWorkpodDeleted(ctx, c.LocalUser.ID, pod.UUID))
	forever := "/trash/workpod/" + pod.UUID.String() + "/delete"
	require.Equal(t, http.StatusOK, post(t, router, forever, nil).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, forever, url.Values{"confirmed": {"1"}}).Code)
	require.Equal(t, http.StatusNotFound, post(t, router, forever, url.Values{"confirmed": {"1"}}).Code)
	post(t, router, path, url.Values{"confirmed": {"1"}})
	require.Equal(t, http.StatusOK, post(t, router, "/trash/empty", nil).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, "/trash/empty", url.Values{"confirmed": {"1"}}).Code)
	theirs, err := c.Repository.TrashRepository.ListTrash(ctx, other.ID, 1)
	require.NoError(t, err)
	assert.Equal(t, 1, theirs.Total)
}

func TestTrash_ForeignTargets(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	ctx := t.Context()
	now := time.Now()
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(ctx)
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").SetIsFirstLogin(false).Save(ctx)
	require.NoError(t, err)
	link, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeLink).SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(now).Save(ctx)
	require.NoError(t, err)
	note, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeNote).SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(now).Save(ctx)
	require.NoError(t, err)
	cat, err := c.ORM.Catalog.Create().SetUserID(owner.ID).SetName("Deleted catalog").SetCatalogState(domain.CatalogStateDeleted).SetDeletedAt(now).Save(ctx)
	require.NoError(t, err)
	pod, err := c.ORM.Workpod.Create().SetUserID(owner.ID).SetWorkpodState(domain.WorkpodStateDeleted).SetDeletedAt(now).Save(ctx)
	require.NoError(t, err)
	board, err := c.ORM.Workspace.Create().SetUserID(owner.ID).SetWorkspaceState(domain.WorkspaceStateDeleted).SetDeletedAt(now).Save(ctx)
	require.NoError(t, err)
	cookie := signIn(t, c, other)
	for kind, id := range map[domain.TrashKind]uuid.UUID{domain.TrashKindLink: link.UUID, domain.TrashKindNote: note.UUID, domain.TrashKindCatalog: cat.UUID, domain.TrashKindWorkpod: pod.UUID, domain.TrashKindWorkspace: board.UUID} {
		for _, suffix := range []string{"restore", "delete"} {
			response := tests.NewRequest(t, router, "/trash/"+string(kind)+"/"+id.String()+"/"+suffix).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{"confirmed": {"1"}}).Do()
			assert.Equal(t, http.StatusNotFound, response.Code)
		}
		marker := tests.NewRequest(t, router, "/library?deleted="+string(kind)+"."+id.String()).Host(serverHost).Cookie(cookie).Do()
		assert.Zero(t, marker.Document().Find("[data-toasts] > [data-toast]").Length())
	}
}

func TestTrash_LastCatalogUndoPrecedesFirstRun(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx := t.Context()
	_, err := c.ORM.User.UpdateOneID(c.LocalUser.ID).SetIsFirstLogin(true).Save(ctx)
	require.NoError(t, err)
	cat, err := c.Repository.CatalogRepository.CreateCatalog(ctx, c.LocalUser.ID, domain.CatalogParams{Name: "Last catalog", Color: domain.ColorBlue})
	require.NoError(t, err)
	deleted := post(t, router, "/catalog/"+cat.UUID.String()+"/delete", url.Values{"confirmed": {"1"}})
	require.Equal(t, http.StatusSeeOther, deleted.Code)
	landing := tests.NewRequest(t, router, deleted.Header().Get("Location")).Do()
	require.Equal(t, http.StatusOK, landing.Code)
	assert.Equal(t, 1, landing.Document().Find("[data-toasts] > [data-toast] form button").Length())
	ordinary := tests.NewRequest(t, router, "/library").Do()
	assert.Equal(t, "/start", ordinary.Header().Get("Location"))
}

func TestTrash_UntitledConfirmation(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	for _, tt := range []struct {
		name      string
		kind      domain.DocumentType
		url, want string
	}{{"link", domain.DocumentTypeLink, "https://untitled.invalid/", "https://untitled.invalid/"}, {"note", domain.DocumentTypeNote, "", "Untitled note"}} {
		t.Run(tt.name, func(t *testing.T) {
			item, err := c.ORM.Document.Create().SetUserID(c.LocalUser.ID).SetDocumentType(tt.kind).SetURL(tt.url).SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(time.Now()).Save(t.Context())
			require.NoError(t, err)
			listed := tests.NewRequest(t, router, "/library/trash").Do()
			assert.Contains(t, listed.Document().Find("main table").Text(), tt.want)
			confirmed := post(t, router, "/trash/"+string(tt.kind)+"/"+item.UUID.String()+"/delete", nil)
			require.Equal(t, http.StatusOK, confirmed.Code)
			assert.Contains(t, confirmed.Document().Find("main").Text(), "Delete “"+tt.want+"” forever?")
		})
	}
}

func TestTrash_ConflictingRestoreExplainsRetainedOriginal(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx := t.Context()
	original, err := c.Repository.DocumentRepository.CreateLink(ctx, c.LocalUser.ID, domain.LinkCreateParams{Address: "https://restore-conflict.invalid/"})
	require.NoError(t, err)
	_, err = c.Repository.DocumentRepository.MarkDeleted(ctx, c.LocalUser.ID, []uuid.UUID{original.UUID})
	require.NoError(t, err)
	_, err = c.Repository.DocumentRepository.CreateLink(ctx, c.LocalUser.ID, domain.LinkCreateParams{Address: original.URL})
	require.NoError(t, err)
	response := post(t, router, "/trash/link/"+original.UUID.String()+"/restore", nil)
	require.Equal(t, http.StatusBadRequest, response.Code)
	assert.Contains(t, response.Document().Text(), "The original remains in the Trash.")
}

func TestTrash_IntegerLimitPageRendersLastBounds(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	for range 51 {
		_, err := c.ORM.Document.Create().SetUserID(c.LocalUser.ID).SetDocumentType(domain.DocumentTypeNote).SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(time.Now()).Save(t.Context())
		require.NoError(t, err)
	}
	response := tests.NewRequest(t, router, "/library/trash?page="+strconv.Itoa(math.MaxInt)).Do()
	require.Equal(t, http.StatusOK, response.Code)
	assert.Contains(t, response.Document().Find("main").Text(), "51")
	assert.Equal(t, 1, response.Document().Find("main a[href='/library/trash?page=1']").Length())
	assert.Zero(t, response.Document().Find("main a[href='/library/trash?page=3']").Length())
}
