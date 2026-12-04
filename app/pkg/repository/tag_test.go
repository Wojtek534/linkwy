package repository_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/catalogtotag"
	"github.com/wojtek534/linkwy/app/ent/documenttotag"
	"github.com/wojtek534/linkwy/app/ent/rule"
	"github.com/wojtek534/linkwy/app/ent/workpodtotag"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// It needs SQLite: unique names belong to one user and ordering survives fresh reads.
func TestTagRepository_NamesAndOrder(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, r := t.Context(), c.Repository.TagRepository
	params := domain.TagParams{Name: "Reading", Description: "Read later", Color: domain.ColorTeal}
	first, err := r.CreateTag(ctx, owner.ID, params)
	require.NoError(t, err)
	_, err = r.CreateTag(ctx, owner.ID, params)
	require.ErrorIs(t, err, domain.ErrTagExists)
	_, err = r.CreateTag(ctx, other.ID, params)
	require.NoError(t, err)
	params.Name = "Work"
	second, err := r.CreateTag(ctx, owner.ID, params)
	require.NoError(t, err)
	params.Name = "Reading"
	_, err = r.UpdateTag(ctx, owner.ID, second.UUID, params)
	require.ErrorIs(t, err, domain.ErrTagExists)
	params.Description = ""
	updated, err := r.UpdateTag(ctx, owner.ID, first.UUID, params)
	require.NoError(t, err)
	assert.Empty(t, updated.Description)
	require.NoError(t, r.OrderTags(ctx, owner.ID, []uuid.UUID{second.UUID, first.UUID}))
	records, err := r.ListTags(ctx, owner.ID)
	require.NoError(t, err)
	assert.Equal(t, second.UUID, records[0].UUID)
	require.Error(t, r.OrderTags(ctx, owner.ID, []uuid.UUID{first.UUID, first.UUID}))
	records, err = r.ListTags(ctx, owner.ID)
	require.NoError(t, err)
	assert.Equal(t, second.UUID, records[0].UUID, "an invalid permutation rolls back its first write")
	for _, params := range []domain.TagParams{
		{Name: strings.Repeat("x", 26), Color: domain.ColorBlue},
		{Name: strings.Repeat("é", 13), Color: domain.ColorBlue},
		{Name: "Long description", Description: strings.Repeat("x", 151), Color: domain.ColorBlue},
		{Name: "No colour", Color: "ultraviolet"},
	} {
		_, err := r.CreateTag(ctx, owner.ID, params)
		require.Error(t, err)
	}
}

// It needs the database: all kinds of membership and tag rules disappear, while their objects remain.
func TestTagRepository_MembershipsCountsAndDeletion(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx, r := t.Context(), c.Repository.TagRepository
	target, err := r.CreateTag(ctx, owner.ID, domain.TagParams{Name: "Reading", Color: domain.ColorPink})
	require.NoError(t, err)
	link, err := c.Repository.DocumentRepository.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://example.com/"})
	require.NoError(t, err)
	note, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeNote).SetTitle("Ideas").Save(ctx)
	require.NoError(t, err)
	catalog, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: "Catalog", Color: domain.ColorGray})
	require.NoError(t, err)
	pod, err := c.ORM.Workpod.Create().SetUserID(owner.ID).SetName("Work").Save(ctx)
	require.NoError(t, err)
	require.NoError(t, r.SetDocumentTags(ctx, owner.ID, link.UUID, []uuid.UUID{target.UUID, target.UUID}))
	require.NoError(t, r.ChangeDocumentTags(ctx, owner.ID, []uuid.UUID{link.UUID, note.UUID}, target.UUID, true))
	require.NoError(t, c.Repository.CatalogRepository.SetCatalogTags(ctx, owner.ID, catalog.UUID, []uuid.UUID{target.UUID}))
	_, err = c.ORM.WorkpodToTag.Create().SetWorkpodID(pod.ID).SetTagID(target.ID).Save(ctx)
	require.NoError(t, err)
	_, err = c.ORM.Rule.Create().SetUserID(owner.ID).SetRuleType(domain.RuleTypeTag).SetObjectID(target.ID).SetMatchPattern("example.com").Save(ctx)
	require.NoError(t, err)
	counts, err := r.CountByTag(ctx, owner.ID, target.UUID)
	require.NoError(t, err)
	assert.Equal(t, domain.TagCounts{Links: 1, Notes: 1, Catalogs: 1, Workpods: 1, Rules: 1}, counts)
	grouped, err := r.CountsByTag(ctx, owner.ID)
	require.NoError(t, err)
	assert.Equal(t, counts, grouped[target.UUID])
	batched, err := r.ListTagsOfDocuments(ctx, owner.ID, []uuid.UUID{link.UUID, note.UUID})
	require.NoError(t, err)
	require.Len(t, batched[link.UUID], 1)
	require.Len(t, batched[note.UUID], 1)
	require.NoError(t, r.ChangeDocumentTags(ctx, owner.ID, []uuid.UUID{note.UUID}, target.UUID, false))
	tags, err := r.ListTagsOfDocument(ctx, owner.ID, note.UUID)
	require.NoError(t, err)
	assert.Empty(t, tags)
	require.NoError(t, r.DeleteTag(ctx, owner.ID, target.UUID))
	_, err = r.GetTagByUUID(ctx, owner.ID, target.UUID)
	assert.True(t, ent.IsNotFound(err))
	assert.Zero(t, c.ORM.DocumentToTag.Query().Where(documenttotag.TagID(target.ID)).CountX(ctx))
	assert.Zero(t, c.ORM.CatalogToTag.Query().Where(catalogtotag.TagID(target.ID)).CountX(ctx))
	assert.Zero(t, c.ORM.WorkpodToTag.Query().Where(workpodtotag.TagID(target.ID)).CountX(ctx))
	assert.Zero(t, c.ORM.Rule.Query().Where(rule.UserID(owner.ID), rule.RuleTypeEQ(domain.RuleTypeTag), rule.ObjectID(target.ID)).CountX(ctx))
	assert.NotNil(t, c.ORM.Document.GetX(ctx, link.ID))
	assert.NotNil(t, c.ORM.Catalog.GetX(ctx, catalog.ID))
	assert.NotNil(t, c.ORM.Workpod.GetX(ctx, pod.ID))
}

// It needs SQLite: every operation scopes its target and memberships, with failed changes rolled back.
func TestTagRepository_Access(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, r := t.Context(), c.Repository.TagRepository
	params := domain.TagParams{Name: "Private", Color: domain.ColorBlue}
	target, err := r.CreateTag(ctx, owner.ID, params)
	require.NoError(t, err)
	theirs, err := r.CreateTag(ctx, other.ID, params)
	require.NoError(t, err)
	link, err := c.Repository.DocumentRepository.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://example.com/"})
	require.NoError(t, err)
	otherLink, err := c.Repository.DocumentRepository.CreateLink(ctx, other.ID, domain.LinkCreateParams{Address: "https://other.example/"})
	require.NoError(t, err)
	require.NoError(t, r.SetDocumentTags(ctx, owner.ID, link.UUID, []uuid.UUID{target.UUID}))
	_, err = r.GetTagByUUID(ctx, other.ID, target.UUID)
	assert.True(t, ent.IsNotFound(err))
	_, err = r.UpdateTag(ctx, other.ID, target.UUID, params)
	assert.True(t, ent.IsNotFound(err))
	_, err = r.CountByTag(ctx, other.ID, target.UUID)
	assert.True(t, ent.IsNotFound(err))
	_, err = r.ListTagsOfDocument(ctx, other.ID, link.UUID)
	assert.True(t, ent.IsNotFound(err))
	for _, err := range []error{
		r.DeleteTag(ctx, other.ID, target.UUID), r.OrderTags(ctx, other.ID, []uuid.UUID{target.UUID}),
		r.SetDocumentTags(ctx, other.ID, link.UUID, nil), r.SetDocumentTags(ctx, owner.ID, link.UUID, []uuid.UUID{theirs.UUID}),
		r.ChangeDocumentTags(ctx, other.ID, []uuid.UUID{link.UUID}, theirs.UUID, true),
		r.ChangeDocumentTags(ctx, other.ID, []uuid.UUID{otherLink.UUID}, target.UUID, false),
		r.ChangeDocumentTags(ctx, other.ID, []uuid.UUID{otherLink.UUID, link.UUID}, theirs.UUID, true),
	} {
		assert.True(t, ent.IsNotFound(err), "%v", err)
	}
	records, err := r.ListTagsOfDocument(ctx, owner.ID, link.UUID)
	require.NoError(t, err)
	require.Len(t, records, 1)
	assert.Equal(t, target.UUID, records[0].UUID)
	records, err = r.ListTagsOfDocument(ctx, other.ID, otherLink.UUID)
	require.NoError(t, err)
	assert.Empty(t, records, "a later foreign document rolls back the earlier membership")
	batched, err := r.ListTagsOfDocuments(ctx, other.ID, []uuid.UUID{link.UUID})
	require.NoError(t, err)
	assert.Empty(t, batched)
}
