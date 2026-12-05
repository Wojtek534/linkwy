package repository_test

import (
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Real rows verify all five target types, idempotency, hidden deleted targets and user isolation.
func TestPins_TargetsPreferencesAndRecents(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, r := t.Context(), c.Repository.PinRepository
	link, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeLink).SetTitle("Link").Save(ctx)
	require.NoError(t, err)
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Note"})
	require.NoError(t, err)
	cat, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: "Catalog", Color: domain.ColorBlue})
	require.NoError(t, err)
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: "Pod", Color: domain.ColorBlue})
	require.NoError(t, err)
	board, err := c.Repository.WorkspaceRepository.CreateWorkspace(ctx, owner.ID, domain.WorkspaceParams{Name: "Board", Color: domain.ColorBlue})
	require.NoError(t, err)
	targets := map[domain.PinType]uuid.UUID{domain.PinTypeLink: link.UUID, domain.PinTypeNote: note.UUID, domain.PinTypeCatalog: cat.UUID, domain.PinTypeWorkpod: pod.UUID, domain.PinTypeWorkspace: board.UUID}
	for kind, id := range targets {
		require.NoError(t, r.Pin(ctx, owner.ID, kind, id))
		require.NoError(t, r.Pin(ctx, owner.ID, kind, id))
		pinned, err := r.IsPinned(ctx, owner.ID, kind, id)
		require.NoError(t, err)
		assert.True(t, pinned)
		items, err := r.ListPinned(ctx, owner.ID, kind)
		require.NoError(t, err)
		require.Len(t, items, 1)
		assert.Equal(t, id, items[0].UUID)
		assert.True(t, ent.IsNotFound(r.Pin(ctx, other.ID, kind, id)))
		assert.True(t, ent.IsNotFound(r.Unpin(ctx, other.ID, kind, id)))
		_, err = r.IsPinned(ctx, other.ID, kind, id)
		assert.True(t, ent.IsNotFound(err))
		items, err = r.ListPinned(ctx, other.ID, kind)
		require.NoError(t, err)
		assert.Empty(t, items)
	}
	_, err = c.Repository.DocumentRepository.MarkDeleted(ctx, owner.ID, []uuid.UUID{link.UUID})
	require.NoError(t, err)
	items, err := r.ListPinned(ctx, owner.ID, domain.PinTypeLink)
	require.NoError(t, err)
	assert.Empty(t, items)
	_, err = c.ORM.Document.UpdateOneID(link.ID).SetDocumentState(domain.DocumentStateActive).ClearDeletedAt().Save(ctx)
	require.NoError(t, err)
	items, err = r.ListPinned(ctx, owner.ID, domain.PinTypeLink)
	require.NoError(t, err)
	assert.Len(t, items, 1)
	for kind, id := range targets {
		require.NoError(t, r.Unpin(ctx, owner.ID, kind, id))
		require.NoError(t, r.Unpin(ctx, owner.ID, kind, id))
	}
	prefs, err := r.GetDashboard(ctx, owner.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.DashboardDefaults(), prefs)
	assert.Zero(t, c.ORM.UserDashboard.Query().CountX(ctx))
	prefs[0], prefs[4] = prefs[4], prefs[0]
	prefs[0].Visible = false
	require.NoError(t, r.SaveDashboard(ctx, owner.ID, prefs))
	saved, err := r.GetDashboard(ctx, owner.ID)
	require.NoError(t, err)
	assert.Equal(t, prefs, saved)
	defaults, err := r.GetDashboard(ctx, other.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.DashboardDefaults(), defaults)
	require.Error(t, r.SaveDashboard(ctx, owner.ID, prefs[:3]))
	_, err = c.Repository.WorkpodRepository.AddHeader(ctx, owner.ID, pod.UUID, domain.HeaderParams{Title: "Header"})
	require.NoError(t, err)
	recent, err := c.Repository.DocumentRepository.RecentDocuments(ctx, owner.ID, domain.DocumentSortUsed, 8)
	require.NoError(t, err)
	assert.Empty(t, recent)
	require.NoError(t, c.Repository.DocumentRepository.MarkUsed(ctx, owner.ID, link.UUID))
	recent, err = c.Repository.DocumentRepository.RecentDocuments(ctx, owner.ID, domain.DocumentSortUsed, 8)
	require.NoError(t, err)
	require.Len(t, recent, 1)
	assert.Equal(t, link.UUID, recent[0].UUID)
	recent, err = c.Repository.DocumentRepository.RecentDocuments(ctx, owner.ID, domain.DocumentSortNewest, 8)
	require.NoError(t, err)
	assert.Len(t, recent, 2)
}

func TestDashboard_ChangesUseLatestPreferences(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	r := c.Repository.PinRepository
	// These independent intents came from the same original screen and overlap at the store.
	hide := false
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, kind := range []domain.PinType{domain.PinTypeLink, domain.PinTypeNote} {
		wg.Go(func() { results <- r.UpdateDashboardGroup(ctx, owner.ID, kind, &hide, 0) })
	}
	wg.Wait()
	close(results)
	for err := range results {
		require.NoError(t, err)
	}
	require.NoError(t, r.UpdateDashboardGroup(ctx, owner.ID, domain.PinTypeLink, &hide, 0))
	groups, err := r.GetDashboard(ctx, owner.ID)
	require.NoError(t, err)
	for _, g := range groups {
		if g.Kind == domain.PinTypeLink || g.Kind == domain.PinTypeNote {
			assert.False(t, g.Visible)
		}
	}
}
