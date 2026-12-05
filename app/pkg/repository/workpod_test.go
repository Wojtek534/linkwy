package repository_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Real rows prove ordered memberships, private headers, duplicate refusal and timestamped atomic writes.
func TestWorkpod_LinesAndHeaders(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx, r := t.Context(), c.Repository.WorkpodRepository
	first, err := r.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: "Work", Color: domain.ColorBlue})
	require.NoError(t, err)
	second, err := r.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: "Elsewhere", Color: domain.ColorTeal})
	require.NoError(t, err)
	var ids []uuid.UUID
	for _, kind := range []domain.DocumentType{domain.DocumentTypeLink, domain.DocumentTypeLink, domain.DocumentTypeNote} {
		doc, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(kind).SetTitle(string(kind)).Save(ctx)
		require.NoError(t, err)
		ids = append(ids, doc.UUID)
	}
	require.NoError(t, r.AddDocuments(ctx, owner.ID, first.UUID, ids))
	header, err := r.AddHeader(ctx, owner.ID, first.UUID, domain.HeaderParams{Title: "Private header", Description: "One\nline"})
	require.NoError(t, err)
	require.Equal(t, "One line", header.Description)
	lines, err := r.ListLines(ctx, owner.ID, first.UUID)
	require.NoError(t, err)
	require.Len(t, lines, 4)
	require.Error(t, r.AddDocuments(ctx, owner.ID, first.UUID, ids[:1]))
	require.NoError(t, r.AddDocuments(ctx, owner.ID, second.UUID, ids[:1]))
	pods, err := r.ListWorkpodsOfDocument(ctx, owner.ID, ids[0])
	require.NoError(t, err)
	assert.Len(t, pods, 2)
	require.Error(t, r.AddDocuments(ctx, owner.ID, second.UUID, []uuid.UUID{header.UUID}))
	original := []uuid.UUID{lines[0].UUID, lines[1].UUID, lines[2].UUID, lines[3].UUID}
	ordered := []uuid.UUID{lines[3].UUID, lines[2].UUID, lines[0].UUID, lines[1].UUID}
	require.NoError(t, r.OrderLines(ctx, owner.ID, first.UUID, ordered))
	lines, err = r.ListLines(ctx, owner.ID, first.UUID)
	require.NoError(t, err)
	for i, line := range lines {
		assert.Equal(t, ordered[i], line.UUID)
	}
	require.Error(t, r.OrderLines(ctx, owner.ID, first.UUID, []uuid.UUID{ordered[0], ordered[0], ordered[2], ordered[3]}))
	require.Error(t, r.OrderLines(ctx, owner.ID, first.UUID, ordered[:2]))
	require.NoError(t, r.UpdateHeader(ctx, owner.ID, first.UUID, header.UUID, domain.HeaderParams{Title: "Updated header"}))
	require.Error(t, r.UpdateHeader(ctx, owner.ID, second.UUID, header.UUID, domain.HeaderParams{Title: "Wrong workpod"}))
	results, err := c.Repository.SearchRepository.Search(ctx, owner.ID, "Updated header", nil, 8)
	require.NoError(t, err)
	assert.Empty(t, results)
	docs, err := c.Repository.DocumentRepository.GetDocuments(ctx, owner.ID, domain.DocumentFilter{})
	require.NoError(t, err)
	assert.Len(t, docs, 3)
	require.NoError(t, r.RemoveLine(ctx, owner.ID, first.UUID, original[3]))
	exists, err := c.ORM.Document.Query().Where(document.ID(header.ID)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, exists)
	require.NoError(t, r.RemoveLine(ctx, owner.ID, first.UUID, original[0]))
	doc, err := c.Repository.DocumentRepository.GetDocumentByUUID(ctx, owner.ID, ids[0], domain.DocumentTypeLink)
	require.NoError(t, err)
	assert.NotNil(t, doc)
	current, err := c.Repository.PlaceRepository.GetWorkpodByUUID(ctx, owner.ID, first.UUID)
	require.NoError(t, err)
	assert.NotNil(t, current.LastDocumentChangeAt)
	require.NoError(t, r.MarkWorkpodDeleted(ctx, owner.ID, first.UUID))
	_, err = r.ListLines(ctx, owner.ID, first.UUID)
	assert.True(t, ent.IsNotFound(err))
	pods, err = r.ListWorkpodsOfDocument(ctx, owner.ID, ids[0])
	require.NoError(t, err)
	assert.Len(t, pods, 1)
}

// The caller cannot use any of the store's methods to read, change or join another user's rows.
func TestWorkpod_OwnershipAndAtomicity(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, r := t.Context(), c.Repository.WorkpodRepository
	own, err := r.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: "Private", Color: domain.ColorBlue})
	require.NoError(t, err)
	theirs, err := r.CreateWorkpod(ctx, other.ID, domain.WorkpodParams{Name: "Other", Color: domain.ColorGray})
	require.NoError(t, err)
	doc, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeLink).Save(ctx)
	require.NoError(t, err)
	foreign, err := c.ORM.Document.Create().SetUserID(other.ID).SetDocumentType(domain.DocumentTypeNote).Save(ctx)
	require.NoError(t, err)
	require.Error(t, r.AddDocuments(ctx, owner.ID, own.UUID, []uuid.UUID{doc.UUID, foreign.UUID}))
	lines, err := r.ListLines(ctx, owner.ID, own.UUID)
	require.NoError(t, err)
	assert.Empty(t, lines, "a later invalid ID rolls the entire addition back")
	untouched, err := c.Repository.PlaceRepository.GetWorkpodByUUID(ctx, owner.ID, own.UUID)
	require.NoError(t, err)
	assert.Nil(t, untouched.LastDocumentChangeAt)
	require.NoError(t, r.AddDocuments(ctx, owner.ID, own.UUID, []uuid.UUID{doc.UUID}))
	header, err := r.AddHeader(ctx, owner.ID, own.UUID, domain.HeaderParams{Title: "Private"})
	require.NoError(t, err)
	lines, err = r.ListLines(ctx, owner.ID, own.UUID)
	require.NoError(t, err)
	_, err = r.UpdateWorkpod(ctx, other.ID, own.UUID, domain.WorkpodParams{Name: "Stolen", Color: domain.ColorRed})
	assert.True(t, ent.IsNotFound(err))
	_, err = r.ListLines(ctx, other.ID, own.UUID)
	assert.True(t, ent.IsNotFound(err))
	_, err = r.ListWorkpodsOfDocument(ctx, other.ID, doc.UUID)
	assert.True(t, ent.IsNotFound(err))
	_, err = r.AddHeader(ctx, other.ID, own.UUID, domain.HeaderParams{Title: "Stolen"})
	assert.True(t, ent.IsNotFound(err))
	for _, err := range []error{
		r.MarkWorkpodDeleted(ctx, other.ID, own.UUID), r.AddDocuments(ctx, other.ID, own.UUID, []uuid.UUID{foreign.UUID}),
		r.RemoveLine(ctx, other.ID, own.UUID, lines[0].UUID), r.OrderLines(ctx, other.ID, own.UUID, nil),
		r.UpdateHeader(ctx, other.ID, own.UUID, header.UUID, domain.HeaderParams{Title: "Stolen"}),
		r.SetWorkpodTags(ctx, other.ID, own.UUID, nil), r.SetDocumentWorkpods(ctx, other.ID, doc.UUID, []uuid.UUID{theirs.UUID}),
	} {
		assert.True(t, ent.IsNotFound(err), "%v", err)
	}
	require.NoError(t, r.AddDocuments(ctx, other.ID, theirs.UUID, []uuid.UUID{foreign.UUID}))
	foreignLines, err := r.ListLines(ctx, other.ID, theirs.UUID)
	require.NoError(t, err)
	assert.True(t, ent.IsNotFound(r.RemoveLine(ctx, owner.ID, own.UUID, foreignLines[0].UUID)))
	assert.True(t, ent.IsNotFound(r.OrderLines(ctx, owner.ID, own.UUID, []uuid.UUID{lines[0].UUID, foreignLines[0].UUID})))
	tag, err := c.ORM.Tag.Create().SetUserID(owner.ID).SetName("Own tag").Save(ctx)
	require.NoError(t, err)
	foreignTag, err := c.ORM.Tag.Create().SetUserID(other.ID).SetName("Other tag").Save(ctx)
	require.NoError(t, err)
	require.NoError(t, r.SetWorkpodTags(ctx, owner.ID, own.UUID, []uuid.UUID{tag.UUID}))
	assert.True(t, ent.IsNotFound(r.SetWorkpodTags(ctx, owner.ID, own.UUID, []uuid.UUID{foreignTag.UUID})))
	require.NoError(t, r.SetDocumentWorkpods(ctx, owner.ID, doc.UUID, []uuid.UUID{own.UUID}))
	assert.True(t, ent.IsNotFound(r.SetDocumentWorkpods(ctx, owner.ID, doc.UUID, []uuid.UUID{theirs.UUID})))
	again, err := r.ListLines(ctx, owner.ID, own.UUID)
	require.NoError(t, err)
	require.Len(t, again, 2)
	assert.Equal(t, lines[0].UUID, again[0].UUID, "retained picker membership preserves the line")
	require.NoError(t, r.SetDocumentWorkpods(ctx, owner.ID, doc.UUID, nil))
	again, err = r.ListLines(ctx, owner.ID, own.UUID)
	require.NoError(t, err)
	require.Len(t, again, 1)
	assert.Equal(t, header.UUID, again[0].Edges.Document.UUID)
}

func TestWorkpod_Validation(t *testing.T) {
	c, owner, _ := twoUsers(t)
	r, ctx := c.Repository.WorkpodRepository, t.Context()
	for _, params := range []domain.WorkpodParams{{Name: " ", Color: domain.ColorBlue}, {Name: strings.Repeat("é", 76), Color: domain.ColorBlue}, {Name: "Name", Color: "invalid"}} {
		_, err := r.CreateWorkpod(ctx, owner.ID, params)
		require.Error(t, err)
	}
	pod, err := r.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: strings.Repeat("é", 75), Color: domain.ColorBlue})
	require.NoError(t, err)
	for _, params := range []domain.HeaderParams{{Title: " "}, {Title: strings.Repeat("é", 126)}, {Title: "Header", Description: strings.Repeat("é", 1001)}} {
		_, err := r.AddHeader(ctx, owner.ID, pod.UUID, params)
		require.Error(t, err)
	}
}
