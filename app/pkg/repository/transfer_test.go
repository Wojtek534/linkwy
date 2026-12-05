package repository_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

func TestTransfer_ExportsLiveOwnedContent(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx := t.Context()
	r := repository.NewTransferRepository(c.ORM)
	var link, note *ent.Document
	for _, account := range []*ent.User{owner, other} {
		for _, kind := range []domain.DocumentType{domain.DocumentTypeLink, domain.DocumentTypeNote} {
			doc, err := c.ORM.Document.Create().SetUserID(account.ID).SetDocumentType(kind).SetTitle(account.Email).SetContent("# original\n").SetURL("https://example.com/").Save(ctx)
			require.NoError(t, err)
			if account.ID == owner.ID {
				if kind == domain.DocumentTypeLink {
					link = doc
				} else {
					note = doc
				}
			}
			_, err = c.ORM.Document.Create().SetUserID(account.ID).SetDocumentType(kind).SetDocumentState(domain.DocumentStateDeleted).SetTitle("Deleted").Save(ctx)
			require.NoError(t, err)
		}
	}
	tag, err := c.Repository.TagRepository.CreateTag(ctx, owner.ID, domain.TagParams{Name: "Tag", Color: domain.ColorBlue})
	require.NoError(t, err)
	require.NoError(t, c.Repository.TagRepository.SetDocumentTags(ctx, owner.ID, link.UUID, []uuid.UUID{tag.UUID}))
	links, err := r.ExportLinks(ctx, owner.ID)
	require.NoError(t, err)
	require.Len(t, links.Links, 1)
	assert.Equal(t, owner.Email, links.Links[0].Title)
	assert.Equal(t, []string{"Tag"}, links.Links[0].Tags)
	notes, err := r.ExportNotes(ctx, owner.ID)
	require.NoError(t, err)
	require.Len(t, notes.Notes, 1)
	assert.Equal(t, note.Content, notes.Notes[0].Content)
	saved, err := r.SavedAddresses(ctx, owner.ID, []string{"https://example.com/"})
	require.NoError(t, err)
	assert.Equal(t, link.UUID, saved["https://example.com/"])
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: "Private", Color: domain.ColorBlue})
	require.NoError(t, err)
	_, err = r.ExportWorkpod(ctx, other.ID, pod.UUID)
	assert.True(t, ent.IsNotFound(err))
	require.NoError(t, c.Repository.WorkpodRepository.MarkWorkpodDeleted(ctx, owner.ID, pod.UUID))
	_, err = r.ExportWorkpod(ctx, owner.ID, pod.UUID)
	assert.True(t, ent.IsNotFound(err))
}

func TestTransfer_CatalogExportCapturesSharedNoteOnce(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: "Shared", Content: "First edition"})
	require.NoError(t, err)
	first, err := c.Repository.TagRepository.CreateTag(ctx, owner.ID, domain.TagParams{Name: "First", Color: domain.ColorBlue})
	require.NoError(t, err)
	second, err := c.Repository.TagRepository.CreateTag(ctx, owner.ID, domain.TagParams{Name: "Second", Color: domain.ColorRed})
	require.NoError(t, err)
	require.NoError(t, c.Repository.TagRepository.SetDocumentTags(ctx, owner.ID, note.UUID, []uuid.UUID{first.UUID}))
	for _, name := range []string{"One", "Two"} {
		catalog, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: name, Color: domain.ColorBlue})
		require.NoError(t, err)
		require.NoError(t, c.Repository.CatalogRepository.AddDocuments(ctx, owner.ID, catalog.UUID, []uuid.UUID{note.UUID}))
	}
	changed := false
	updating := false
	tagReads := 0
	c.ORM.Tag.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			value, err := next.Query(ctx, q)
			if _, ok := value.([]*ent.Tag); ok && err == nil && !updating {
				tagReads++
				if !changed {
					changed = true
					require.NoError(t, c.ORM.Document.UpdateOne(note).SetContent("Second edition").Exec(ctx))
					updating = true
					require.NoError(t, c.Repository.TagRepository.SetDocumentTags(ctx, owner.ID, note.UUID, []uuid.UUID{second.UUID}))
					updating = false
				}
			}
			return value, err
		})
	}))
	file, err := repository.NewTransferRepository(c.ORM).ExportCatalogs(ctx, owner.ID)
	require.NoError(t, err)
	require.True(t, changed)
	require.Len(t, file.Catalogs, 2)
	assert.Equal(t, file.Catalogs[0].Documents, file.Catalogs[1].Documents)
	assert.Equal(t, "First edition", file.Catalogs[0].Documents[0].Content)
	assert.Equal(t, []string{"First"}, file.Catalogs[0].Documents[0].Tags)
	assert.Equal(t, 1, tagReads, "a shared note's tags are read only once")
	var output bytes.Buffer
	require.NoError(t, services.WriteCatalogs(&output, file))
	_, err = services.ReadImport("json", bytes.NewReader(output.Bytes()), int64(output.Len()))
	require.NoError(t, err, "a successful export remains readable after an edit during export")
}
