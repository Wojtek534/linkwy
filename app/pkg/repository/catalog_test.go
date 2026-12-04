package repository_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/documenttocatalog"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// The database is required to prove depth, cycle refusal and transactionally rewritten subtree levels.
func TestCatalogRepository_Tree(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx, r := t.Context(), c.Repository.CatalogRepository
	makeCatalog := func(name string, parent uuid.UUID) *ent.Catalog {
		record, err := r.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: name, Color: domain.ColorBlue, Parent: parent})
		require.NoError(t, err)
		return record
	}
	root := makeCatalog("Root", uuid.Nil)
	child := makeCatalog("Child", root.UUID)
	grandchild := makeCatalog("Grandchild", child.UUID)
	fourth := makeCatalog("Fourth", grandchild.UUID)
	fifth := makeCatalog("Fifth", fourth.UUID)
	_, err := r.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: "Sixth", Color: domain.ColorBlue, Parent: fifth.UUID})
	require.Error(t, err)
	require.Error(t, r.MoveCatalog(ctx, owner.ID, root.UUID, grandchild.UUID))
	require.Error(t, r.MoveCatalog(ctx, owner.ID, root.UUID, root.UUID))
	target := makeCatalog("Target", uuid.Nil)
	require.Error(t, r.MoveCatalog(ctx, owner.ID, root.UUID, target.UUID), "the entire subtree must fit")
	unchanged, err := r.GetCatalogByUUID(ctx, owner.ID, root.UUID)
	require.NoError(t, err)
	assert.Nil(t, unchanged.ParentCatalogID)
	require.NoError(t, r.MoveCatalog(ctx, owner.ID, child.UUID, uuid.Nil))
	moved, err := r.GetCatalogByUUID(ctx, owner.ID, fifth.UUID)
	require.NoError(t, err)
	assert.Equal(t, 3, moved.Level)
	require.NoError(t, r.MoveCatalog(ctx, owner.ID, child.UUID, target.UUID))
	moved, err = r.GetCatalogByUUID(ctx, owner.ID, fifth.UUID)
	require.NoError(t, err)
	assert.Equal(t, 4, moved.Level)
	require.NoError(t, r.OrderCatalogs(ctx, owner.ID, uuid.Nil, []uuid.UUID{target.UUID, root.UUID}))
	roots, err := r.ListChildren(ctx, owner.ID, uuid.Nil)
	require.NoError(t, err)
	assert.Equal(t, target.UUID, roots[0].UUID)
	require.Error(t, r.OrderCatalogs(ctx, owner.ID, uuid.Nil, []uuid.UUID{root.UUID, root.UUID}))
	roots, err = r.ListChildren(ctx, owner.ID, uuid.Nil)
	require.NoError(t, err)
	assert.Equal(t, target.UUID, roots[0].UUID, "an invalid permutation rolls back its partial writes")
}

// It needs the database: a link may be filed twice, and deleting catalogs preserves the item and Unsorted.
func TestCatalogRepository_MembershipsAndDeletion(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, r := t.Context(), c.Repository.CatalogRepository
	root, err := r.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: "Root", Color: domain.ColorGray})
	require.NoError(t, err)
	child, err := r.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: "Child", Color: domain.ColorTeal, Parent: root.UUID})
	require.NoError(t, err)
	link, err := c.Repository.DocumentRepository.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://example.com/"})
	require.NoError(t, err)
	require.NoError(t, r.AddDocuments(ctx, owner.ID, root.UUID, []uuid.UUID{link.UUID, link.UUID}))
	require.NoError(t, r.AddDocuments(ctx, owner.ID, child.UUID, []uuid.UUID{link.UUID}))
	for _, id := range []int{root.ID, child.ID} {
		items, err := c.Repository.DocumentRepository.GetDocuments(ctx, owner.ID, domain.DocumentFilter{CatalogID: id})
		require.NoError(t, err)
		require.Len(t, items, 1)
	}
	items, err := c.Repository.DocumentRepository.GetDocuments(ctx, owner.ID, domain.DocumentFilter{Unsorted: true})
	require.NoError(t, err)
	assert.Empty(t, items)
	count, err := r.CountDocumentsInCatalogs(ctx, owner.ID, []int{root.ID, child.ID})
	require.NoError(t, err)
	assert.Equal(t, 1, count)
	require.NoError(t, r.RemoveDocument(ctx, owner.ID, root.UUID, link.UUID))
	catalogs, err := r.ListCatalogsOfDocument(ctx, owner.ID, link.UUID)
	require.NoError(t, err)
	require.Len(t, catalogs, 1)
	tag, err := c.ORM.Tag.Create().SetUserID(owner.ID).SetName("Reading").Save(ctx)
	require.NoError(t, err)
	foreign, err := c.ORM.Tag.Create().SetUserID(other.ID).SetName("Private").Save(ctx)
	require.NoError(t, err)
	require.NoError(t, r.SetCatalogTags(ctx, owner.ID, child.UUID, []uuid.UUID{tag.UUID}))
	require.Error(t, r.SetCatalogTags(ctx, owner.ID, child.UUID, []uuid.UUID{foreign.UUID}))
	tags, err := c.ORM.Catalog.GetX(ctx, child.ID).QueryTagLinks().All(ctx)
	require.NoError(t, err)
	require.Len(t, tags, 1)
	assert.Equal(t, tag.ID, tags[0].TagID, "a failed replacement keeps the old tags")
	require.NoError(t, r.MarkCatalogDeleted(ctx, owner.ID, root.UUID))
	for _, record := range []*ent.Catalog{root, child} {
		_, err := r.GetCatalogByUUID(ctx, owner.ID, record.UUID)
		assert.True(t, ent.IsNotFound(err))
		assert.NotNil(t, c.ORM.Catalog.GetX(ctx, record.ID).DeletedAt)
	}
	items, err = c.Repository.DocumentRepository.GetDocuments(ctx, owner.ID, domain.DocumentFilter{Unsorted: true})
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, link.UUID, items[0].UUID)
}

// It needs the database: no method may use another user's catalog, parent, document or tag.
func TestCatalogRepository_Access(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx, r := t.Context(), c.Repository.CatalogRepository
	params := domain.CatalogParams{Name: "Private", Color: domain.ColorBlue}
	root, err := r.CreateCatalog(ctx, owner.ID, params)
	require.NoError(t, err)
	theirs, err := r.CreateCatalog(ctx, other.ID, params)
	require.NoError(t, err)
	link, err := c.Repository.DocumentRepository.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://example.com/"})
	require.NoError(t, err)
	_, err = r.GetCatalogByUUID(ctx, other.ID, root.UUID)
	assert.True(t, ent.IsNotFound(err))
	_, err = r.UpdateCatalog(ctx, other.ID, root.UUID, params)
	assert.True(t, ent.IsNotFound(err))
	_, err = r.ListChildren(ctx, other.ID, root.UUID)
	assert.True(t, ent.IsNotFound(err))
	for _, err := range []error{
		r.MoveCatalog(ctx, other.ID, root.UUID, uuid.Nil), r.MoveCatalog(ctx, other.ID, theirs.UUID, root.UUID),
		r.OrderCatalogs(ctx, other.ID, uuid.Nil, []uuid.UUID{root.UUID}), r.MarkCatalogDeleted(ctx, other.ID, root.UUID),
		r.AddDocuments(ctx, other.ID, root.UUID, []uuid.UUID{link.UUID}), r.AddDocuments(ctx, other.ID, theirs.UUID, []uuid.UUID{link.UUID}),
		r.RemoveDocument(ctx, other.ID, root.UUID, link.UUID), r.SetCatalogTags(ctx, other.ID, root.UUID, nil),
		r.SetDocumentCatalogs(ctx, other.ID, link.UUID, []uuid.UUID{theirs.UUID}),
	} {
		assert.True(t, ent.IsNotFound(err), "%v", err)
	}
	_, err = r.ListCatalogsOfDocument(ctx, other.ID, link.UUID)
	assert.True(t, ent.IsNotFound(err))
	params.Parent = root.UUID
	_, err = r.CreateCatalog(ctx, other.ID, params)
	assert.True(t, ent.IsNotFound(err))
	require.NoError(t, r.MarkCatalogDeleted(ctx, other.ID, theirs.UUID))
	assert.True(t, ent.IsNotFound(r.OrderCatalogs(ctx, other.ID, uuid.Nil, []uuid.UUID{root.UUID})), "even a user with no catalogs gets 404 for a foreign id")
	assert.Nil(t, c.ORM.Catalog.GetX(ctx, root.ID).DeletedAt)
}

func TestCatalogPicker_PreservesHiddenMemberships(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx, r := t.Context(), c.Repository.CatalogRepository
	a, err := r.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: "Hidden", Color: domain.ColorBlue})
	require.NoError(t, err)
	b, err := r.CreateCatalog(ctx, owner.ID, domain.CatalogParams{Name: "Visible", Color: domain.ColorBlue})
	require.NoError(t, err)
	link, err := c.Repository.DocumentRepository.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://example.invalid/"})
	require.NoError(t, err)
	require.NoError(t, r.SetDocumentCatalogs(ctx, owner.ID, link.UUID, []uuid.UUID{a.UUID}))
	_, err = c.ORM.Catalog.UpdateOne(a).SetCatalogState(domain.CatalogStateDeleted).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, r.SetDocumentCatalogs(ctx, owner.ID, link.UUID, []uuid.UUID{b.UUID}))
	assert.Equal(t, 2, c.ORM.DocumentToCatalog.Query().Where(documenttocatalog.DocumentID(link.ID)).CountX(ctx))
	require.NoError(t, r.SetDocumentCatalogs(ctx, owner.ID, link.UUID, nil))
	rows, err := c.ORM.DocumentToCatalog.Query().Where(documenttocatalog.DocumentID(link.ID)).All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, a.ID, rows[0].CatalogID)
}
