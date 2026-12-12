package repository_test

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// The full lifecycle must retain memberships and pins on soft delete and remove them only forever.
func TestTrash_Lifecycle(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, r := t.Context(), c.Repository.TrashRepository
	link, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeLink).SetTitle("Link").Save(ctx)
	require.NoError(t, err)
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Note"})
	require.NoError(t, err)
	root, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: "Root", Color: domain.ColorBlue})
	require.NoError(t, err)
	child, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: "Child", Color: domain.ColorBlue, Parent: root.UUID})
	require.NoError(t, err)
	grand, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: "Grand", Color: domain.ColorBlue, Parent: child.UUID})
	require.NoError(t, err)
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: "Pod", Color: domain.ColorBlue})
	require.NoError(t, err)
	header, err := c.Repository.WorkpodRepository.AddHeader(ctx, owner.ID, pod.UUID, domain.HeaderParams{Title: "Header"})
	require.NoError(t, err)
	board, err := c.Repository.WorkspaceRepository.CreateWorkspace(ctx, owner.ID, domain.WorkspaceParams{Name: "Board", Color: domain.ColorBlue})
	require.NoError(t, err)
	require.NoError(t, c.Repository.CatalogRepository.AddDocuments(ctx, owner.ID, child.UUID, []uuid.UUID{link.UUID}))
	require.NoError(t, c.Repository.WorkpodRepository.AddDocuments(ctx, owner.ID, pod.UUID, []uuid.UUID{link.UUID, note.UUID}))
	require.NoError(t, c.Repository.WorkspaceRepository.AddCard(ctx, owner.ID, board.UUID, pod.UUID))
	targets := map[domain.TrashKind]uuid.UUID{domain.TrashKindLink: link.UUID, domain.TrashKindNote: note.UUID, domain.TrashKindCatalog: root.UUID, domain.TrashKindWorkpod: pod.UUID, domain.TrashKindWorkspace: board.UUID}
	for kind, id := range targets {
		require.NoError(t, c.Repository.PinRepository.Pin(ctx, owner.ID, kind.Pin(), id))
	}
	_, err = c.Repository.DocumentRepository.MarkDeleted(ctx, owner.ID, []uuid.UUID{link.UUID, note.UUID})
	require.NoError(t, err)
	require.NoError(t, c.Repository.CatalogRepository.MarkCatalogDeleted(ctx, owner.ID, root.UUID))
	require.NoError(t, c.Repository.WorkpodRepository.MarkWorkpodDeleted(ctx, owner.ID, pod.UUID))
	require.NoError(t, c.Repository.WorkspaceRepository.MarkWorkspaceDeleted(ctx, owner.ID, board.UUID))
	page, err := r.ListTrash(ctx, owner.ID, 1)
	require.NoError(t, err)
	assert.Equal(t, 7, page.Total)
	theirs, err := r.ListTrash(ctx, other.ID, 1)
	require.NoError(t, err)
	assert.Zero(t, theirs.Total)
	for kind, id := range targets {
		items, err := c.Repository.PinRepository.ListPinned(ctx, owner.ID, kind.Pin())
		require.NoError(t, err)
		assert.Empty(t, items)
		assert.True(t, ent.IsNotFound(r.Restore(ctx, other.ID, kind, id)))
		assert.True(t, ent.IsNotFound(r.DeleteForever(ctx, other.ID, kind, id)))
	}
	// An item restores while its catalog stays deleted; the retained association reappears with the catalog.
	require.NoError(t, r.Restore(ctx, owner.ID, domain.TrashKindLink, link.UUID))
	cats, err := c.Repository.CatalogRepository.ListCatalogsOfDocument(ctx, owner.ID, link.UUID)
	require.NoError(t, err)
	assert.Empty(t, cats)
	require.NoError(t, r.Restore(ctx, owner.ID, domain.TrashKindCatalog, root.UUID))
	_, err = c.Repository.CatalogRepository.GetCatalogByUUID(ctx, owner.ID, grand.UUID)
	require.NoError(t, err)
	cats, err = c.Repository.CatalogRepository.ListCatalogsOfDocument(ctx, owner.ID, link.UUID)
	require.NoError(t, err)
	require.Len(t, cats, 1)
	assert.Equal(t, child.UUID, cats[0].UUID)
	for _, kind := range []domain.TrashKind{domain.TrashKindNote, domain.TrashKindWorkpod, domain.TrashKindWorkspace} {
		require.NoError(t, r.Restore(ctx, owner.ID, kind, targets[kind]))
		assert.True(t, ent.IsNotFound(r.Restore(ctx, owner.ID, kind, targets[kind])))
	}
	lines, err := c.Repository.WorkpodRepository.ListLines(ctx, owner.ID, pod.UUID)
	require.NoError(t, err)
	assert.Len(t, lines, 3)
	for kind := range targets {
		items, err := c.Repository.PinRepository.ListPinned(ctx, owner.ID, kind.Pin())
		require.NoError(t, err)
		assert.Len(t, items, 1)
	}
	require.NoError(t, c.Repository.WorkpodRepository.MarkWorkpodDeleted(ctx, owner.ID, pod.UUID))
	require.NoError(t, r.DeleteForever(ctx, owner.ID, domain.TrashKindWorkpod, pod.UUID))
	assert.False(t, c.ORM.Document.Query().Where(document.ID(header.ID)).ExistX(ctx))
	assert.Equal(t, 4, c.ORM.Pin.Query().CountX(ctx))
	assert.True(t, c.ORM.Document.Query().Where(document.ID(link.ID)).ExistX(ctx))
}

// A supplied clock proves the 30-day boundary; concurrent restore/delete gives exactly one winner.
func TestTrash_RetentionAndRace(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, r := t.Context(), c.Repository.TrashRepository
	day := time.Date(2026, 12, 4, 3, 0, 0, 0, time.UTC)
	old, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeLink).SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(day.AddDate(0, 0, -31)).Save(ctx)
	require.NoError(t, err)
	recent, err := c.ORM.Document.Create().SetUserID(other.ID).SetDocumentType(domain.DocumentTypeLink).SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(day.AddDate(0, 0, -29)).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, r.EmptyOlderThan(ctx, day.AddDate(0, 0, -30)))
	assert.False(t, c.ORM.Document.Query().Where(document.ID(old.ID)).ExistX(ctx))
	assert.True(t, c.ORM.Document.Query().Where(document.ID(recent.ID)).ExistX(ctx))
	for range 4 {
		record, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeNote).SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(day).Save(ctx)
		require.NoError(t, err)
		var wg sync.WaitGroup
		results := make(chan error, 2)
		wg.Add(2)
		go func() { defer wg.Done(); results <- r.Restore(ctx, owner.ID, domain.TrashKindNote, record.UUID) }()
		go func() { defer wg.Done(); results <- r.DeleteForever(ctx, owner.ID, domain.TrashKindNote, record.UUID) }()
		wg.Wait()
		close(results)
		wins := 0
		for result := range results {
			if result == nil {
				wins++
			} else {
				assert.True(t, ent.IsNotFound(result), "loser must find the object gone: %v", result)
			}
		}
		assert.Equal(t, 1, wins)
	}
	require.NoError(t, r.EmptyTrash(ctx, owner.ID))
	assert.True(t, c.ORM.Document.Query().Where(document.ID(recent.ID)).ExistX(ctx))
}

func TestTrash_CatalogRestoresAtRoot(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	catalogs, trash := c.Repository.CatalogRepository, c.Repository.TrashRepository
	root, err := catalogs.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: "Root", Color: domain.ColorBlue})
	require.NoError(t, err)
	child, err := catalogs.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: "Child", Color: domain.ColorBlue, Parent: root.UUID})
	require.NoError(t, err)
	require.NoError(t, catalogs.MarkCatalogDeleted(ctx, owner.ID, child.UUID))
	require.NoError(t, catalogs.MarkCatalogDeleted(ctx, owner.ID, root.UUID))
	require.NoError(t, trash.Restore(ctx, owner.ID, domain.TrashKindCatalog, child.UUID))
	restored, err := catalogs.GetCatalogByUUID(ctx, owner.ID, child.UUID)
	require.NoError(t, err)
	assert.Nil(t, restored.ParentCatalogID)
	assert.Zero(t, restored.Level)
	require.NoError(t, trash.DeleteForever(ctx, owner.ID, domain.TrashKindCatalog, root.UUID))
	_, err = catalogs.GetCatalogByUUID(ctx, owner.ID, child.UUID)
	require.NoError(t, err)
}

func TestTrash_RestoreResavedLinkKeepsOriginalDeleted(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	original, err := c.Repository.DocumentRepository.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://resaved.invalid/"})
	require.NoError(t, err)
	_, err = c.Repository.DocumentRepository.MarkDeleted(ctx, owner.ID, []uuid.UUID{original.UUID})
	require.NoError(t, err)
	replacement, err := c.Repository.DocumentRepository.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: original.URL})
	require.NoError(t, err)
	err = c.Repository.TrashRepository.Restore(ctx, owner.ID, domain.TrashKindLink, original.UUID)
	require.ErrorIs(t, err, domain.ErrLinkExists)
	assert.Equal(t, domain.DocumentStateDeleted, c.ORM.Document.GetX(ctx, original.ID).DocumentState)
	assert.NotEqual(t, original.ID, replacement.ID)
	assert.Equal(t, 1, c.ORM.Document.Query().Where(document.UserID(owner.ID), document.URL(original.URL), document.DocumentStateNEQ(domain.DocumentStateDeleted)).CountX(ctx))
}

// An address conflict must leave even the earlier rows of the batch in the Trash.
func TestTrash_SelectionUndoRollsBackOnConflict(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx := t.Context()
	docs, trash := c.Repository.DocumentRepository, c.Repository.TrashRepository
	note, err := docs.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Keep together"})
	require.NoError(t, err)
	foreign, err := docs.CreateNote(ctx, other.ID, domain.NoteParams{Title: "Other"})
	require.NoError(t, err)
	link, err := docs.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://batch.invalid/"})
	require.NoError(t, err)
	moved, err := trash.MoveDocuments(ctx, owner.ID, []uuid.UUID{note.UUID, foreign.UUID, link.UUID})
	require.NoError(t, err)
	require.ElementsMatch(t, []uuid.UUID{note.UUID, link.UUID}, moved)
	_, err = docs.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: link.URL})
	require.NoError(t, err)
	require.ErrorIs(t, trash.RestoreDocuments(ctx, owner.ID, []uuid.UUID{note.UUID, link.UUID}), domain.ErrLinkExists)
	assert.NotNil(t, c.ORM.Document.GetX(ctx, note.ID).DeletedAt)
	assert.Nil(t, c.ORM.Document.GetX(ctx, foreign.ID).DeletedAt)
}
