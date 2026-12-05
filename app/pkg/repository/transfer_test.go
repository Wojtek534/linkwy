package repository_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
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
