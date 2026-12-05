package repository_test

import (
	"context"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
)

type beforeTransactionDriver struct {
	*entsql.Driver
	before func()
}

// Tx inserts a competing lifecycle change after candidate selection and before the write transaction.
func (d *beforeTransactionDriver) Tx(ctx context.Context) (dialect.Tx, error) {
	if d.before != nil {
		before := d.before
		d.before = nil
		before()
	}
	return d.Driver.Tx(ctx)
}

func TestTrash_RetentionRechecksResoftDeletedCandidate(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	cutoff := time.Now().AddDate(0, 0, -30)
	stale, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeNote).SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(cutoff.Add(-time.Hour)).Save(ctx)
	require.NoError(t, err)
	expired, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeNote).SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(cutoff.Add(-time.Hour)).Save(ctx)
	require.NoError(t, err)
	driver := &beforeTransactionDriver{Driver: entsql.OpenDB(dialect.SQLite, c.Database.DB), before: func() {
		require.NoError(t, c.Repository.TrashRepository.Restore(ctx, owner.ID, domain.TrashKindNote, stale.UUID))
		_, err := c.Repository.DocumentRepository.MarkDeleted(ctx, owner.ID, []uuid.UUID{stale.UUID})
		require.NoError(t, err)
	}}
	r := repository.NewTrashRepository(ent.NewClient(ent.Driver(driver)))
	require.NoError(t, r.EmptyOlderThan(ctx, cutoff))
	assert.True(t, c.ORM.Document.Query().Where(document.ID(stale.ID)).ExistX(ctx), "the new retention window must survive the old scan")
	assert.False(t, c.ORM.Document.Query().Where(document.ID(expired.ID)).ExistX(ctx))
}

func TestPin_LiveTargetIsCheckedInsideInsertTransaction(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Removed before insert"})
	require.NoError(t, err)
	driver := &beforeTransactionDriver{Driver: entsql.OpenDB(dialect.SQLite, c.Database.DB), before: func() {
		_, err := c.Repository.DocumentRepository.MarkDeleted(ctx, owner.ID, []uuid.UUID{note.UUID})
		require.NoError(t, err)
		require.NoError(t, c.Repository.TrashRepository.DeleteForever(ctx, owner.ID, domain.TrashKindNote, note.UUID))
	}}
	r := repository.NewPinRepository(ent.NewClient(ent.Driver(driver)))
	assert.True(t, ent.IsNotFound(r.Pin(ctx, owner.ID, domain.PinTypeNote, note.UUID)))
	assert.Zero(t, c.ORM.Pin.Query().CountX(ctx))
}

func TestTrash_RetentionGuardPrecedesPlaceCleanup(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	cutoff := time.Now().AddDate(0, 0, -30)
	old := cutoff.Add(-time.Hour)
	link, err := c.Repository.DocumentRepository.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://retention.invalid/"})
	require.NoError(t, err)
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Retained"})
	require.NoError(t, err)
	cat, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: "Retained", Color: domain.ColorBlue})
	require.NoError(t, err)
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: "Retained", Color: domain.ColorBlue})
	require.NoError(t, err)
	header, err := c.Repository.WorkpodRepository.AddHeader(ctx, owner.ID, pod.UUID, domain.HeaderParams{Title: "Keep header"})
	require.NoError(t, err)
	board, err := c.Repository.WorkspaceRepository.CreateWorkspace(ctx, owner.ID, domain.WorkspaceParams{Name: "Retained", Color: domain.ColorBlue})
	require.NoError(t, err)
	targets := map[domain.TrashKind]uuid.UUID{domain.TrashKindLink: link.UUID, domain.TrashKindNote: note.UUID, domain.TrashKindCatalog: cat.UUID, domain.TrashKindWorkpod: pod.UUID, domain.TrashKindWorkspace: board.UUID}
	for kind, id := range targets {
		require.NoError(t, c.Repository.PinRepository.Pin(ctx, owner.ID, kind.Pin(), id))
	}
	softDelete := func() {
		_, err := c.Repository.DocumentRepository.MarkDeleted(ctx, owner.ID, []uuid.UUID{link.UUID, note.UUID})
		require.NoError(t, err)
		require.NoError(t, c.Repository.CatalogRepository.MarkCatalogDeleted(ctx, owner.ID, cat.UUID))
		require.NoError(t, c.Repository.WorkpodRepository.MarkWorkpodDeleted(ctx, owner.ID, pod.UUID))
		require.NoError(t, c.Repository.WorkspaceRepository.MarkWorkspaceDeleted(ctx, owner.ID, board.UUID))
	}
	softDelete()
	_, err = c.ORM.Document.Update().Where(document.UserID(owner.ID), document.DocumentStateEQ(domain.DocumentStateDeleted)).SetDeletedAt(old).Save(ctx)
	require.NoError(t, err)
	_, err = c.ORM.Catalog.UpdateOneID(cat.ID).SetDeletedAt(old).Save(ctx)
	require.NoError(t, err)
	_, err = c.ORM.Workpod.UpdateOneID(pod.ID).SetDeletedAt(old).Save(ctx)
	require.NoError(t, err)
	_, err = c.ORM.Workspace.UpdateOneID(board.ID).SetDeletedAt(old).Save(ctx)
	require.NoError(t, err)
	driver := &beforeTransactionDriver{Driver: entsql.OpenDB(dialect.SQLite, c.Database.DB), before: func() {
		for kind, id := range targets {
			require.NoError(t, c.Repository.TrashRepository.Restore(ctx, owner.ID, kind, id))
		}
		softDelete()
	}}
	r := repository.NewTrashRepository(ent.NewClient(ent.Driver(driver)))
	require.NoError(t, r.EmptyOlderThan(ctx, cutoff))
	for kind, id := range targets {
		item, err := r.GetDeleted(ctx, owner.ID, kind, id)
		require.NoError(t, err)
		assert.True(t, item.DeletedAt.After(cutoff))
	}
	assert.True(t, c.ORM.Document.Query().Where(document.ID(header.ID)).ExistX(ctx))
	assert.Equal(t, 5, c.ORM.Pin.Query().CountX(ctx), "freshly retained places must keep their pins")
}
