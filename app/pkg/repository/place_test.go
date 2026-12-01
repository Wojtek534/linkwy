package repository_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// catalogNames returns the catalogs' names, in the order given.
func catalogNames(catalogs []*ent.Catalog) []string {
	names := make([]string, 0, len(catalogs))
	for _, catalog := range catalogs {
		names = append(names, catalog.Name)
	}
	return names
}

// It needs the database: a list holds its user's own objects, in the sidebar's order, and none from the Trash.
func TestPlaceRepository_ListsAUsersOwnPlaces(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionServer)
	ctx := t.Context()
	places := c.Repository.PlaceRepository
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(ctx)
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(ctx)
	require.NoError(t, err)

	second, err := c.ORM.Catalog.Create().SetUser(owner).SetName("Second").SetOrder(2).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, c.ORM.Catalog.Create().SetUser(owner).SetName("Under second").SetParent(second).SetLevel(1).Exec(ctx))
	require.NoError(t, c.ORM.Catalog.Create().SetUser(owner).SetName("First").SetOrder(1).Exec(ctx))
	require.NoError(t, c.ORM.Catalog.Create().SetUser(owner).SetName("Also first").SetOrder(1).Exec(ctx))
	require.NoError(t, c.ORM.Catalog.Create().SetUser(owner).SetName("Deleted").SetCatalogState(domain.CatalogStateDeleted).Exec(ctx))
	require.NoError(t, c.ORM.Catalog.Create().SetUser(other).SetName("Another user's").Exec(ctx))

	catalogs, err := places.ListCatalogs(ctx, owner.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"Also first", "First", "Second", "Under second"}, catalogNames(catalogs), "a level after the one above it; each by its order, then its name")

	require.NoError(t, c.ORM.Tag.Create().SetUser(owner).SetName("Later").SetOrder(2).Exec(ctx))
	require.NoError(t, c.ORM.Tag.Create().SetUser(owner).SetName("Sooner").SetOrder(1).Exec(ctx))
	require.NoError(t, c.ORM.Tag.Create().SetUser(other).SetName("Theirs").Exec(ctx))
	tags, err := places.ListTags(ctx, owner.ID)
	require.NoError(t, err)
	require.Len(t, tags, 2)
	assert.Equal(t, "Sooner", tags[0].Name)
	assert.Equal(t, "Later", tags[1].Name)

	board, err := c.ORM.Workspace.Create().SetUser(owner).SetName("Board").SetOrder(1).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, c.ORM.Workspace.Create().SetUser(owner).SetName("Deleted board").SetWorkspaceState(domain.WorkspaceStateDeleted).Exec(ctx))
	require.NoError(t, c.ORM.Workspace.Create().SetUser(other).SetName("Their board").Exec(ctx))
	for order, name := range []string{"Last card", "First card", "Deleted card"} {
		create := c.ORM.Workpod.Create().SetUser(owner).SetName(name)
		if name == "Deleted card" {
			create.SetWorkpodState(domain.WorkpodStateDeleted)
		}
		workpod, err := create.Save(ctx)
		require.NoError(t, err)
		require.NoError(t, c.ORM.WorkpodToWorkspace.Create().SetWorkpod(workpod).SetWorkspace(board).SetOrder(2-order).Exec(ctx))
	}
	workspaces, err := places.ListWorkspaces(ctx, owner.ID)
	require.NoError(t, err)
	require.Len(t, workspaces, 1)
	var cards []string
	for _, card := range workspaces[0].Edges.WorkpodLinks {
		require.NotNil(t, card.Edges.Workpod)
		cards = append(cards, card.Edges.Workpod.Name)
	}
	assert.Equal(t, []string{"First card", "Last card"}, cards, "the board's order, without the card in the Trash")

	for name, list := range map[string]func() (int, error){
		"catalogs":   func() (int, error) { got, err := places.ListCatalogs(ctx, other.ID); return len(got), err },
		"tags":       func() (int, error) { got, err := places.ListTags(ctx, other.ID); return len(got), err },
		"workspaces": func() (int, error) { got, err := places.ListWorkspaces(ctx, other.ID); return len(got), err },
	} {
		count, err := list()
		require.NoError(t, err)
		assert.Equal(t, 1, count, "the other user's %s are that user's alone", name)
	}
}

// It needs the database: an object is found by its UUID for its own user alone, as its own type, and not once
// it waits in the Trash.
func TestPlaceRepository_GetsAnObjectForItsOwnUserAlone(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionServer)
	ctx := t.Context()
	places := c.Repository.PlaceRepository
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(ctx)
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(ctx)
	require.NoError(t, err)

	workpod, err := c.ORM.Workpod.Create().SetUser(owner).SetName("Release").Save(ctx)
	require.NoError(t, err)
	found, err := places.GetWorkpodByUUID(ctx, owner.ID, workpod.UUID)
	require.NoError(t, err)
	assert.Equal(t, workpod.ID, found.ID)
	_, err = places.GetWorkpodByUUID(ctx, other.ID, workpod.UUID)
	assert.True(t, ent.IsNotFound(err), "another user finds nothing")
	require.NoError(t, c.ORM.Workpod.UpdateOne(workpod).SetWorkpodState(domain.WorkpodStateDeleted).Exec(ctx))
	_, err = places.GetWorkpodByUUID(ctx, owner.ID, workpod.UUID)
	assert.True(t, ent.IsNotFound(err), "a workpod in the Trash is not found")

	link, err := c.ORM.Document.Create().SetUser(owner).SetDocumentType(domain.DocumentTypeLink).SetURL("https://go.dev/").Save(ctx)
	require.NoError(t, err)
	fetching, err := c.ORM.Document.Create().SetUser(owner).SetDocumentType(domain.DocumentTypeLink).SetDocumentState(domain.DocumentStateProcessing).Save(ctx)
	require.NoError(t, err)
	found2, err := places.GetDocumentByUUID(ctx, owner.ID, link.UUID, domain.DocumentTypeLink)
	require.NoError(t, err)
	assert.Equal(t, link.ID, found2.ID)
	_, err = places.GetDocumentByUUID(ctx, owner.ID, fetching.UUID, domain.DocumentTypeLink)
	require.NoError(t, err, "a link still being fetched has its page")
	_, err = places.GetDocumentByUUID(ctx, owner.ID, link.UUID, domain.DocumentTypeNote)
	assert.True(t, ent.IsNotFound(err), "a link is no note")
	_, err = places.GetDocumentByUUID(ctx, other.ID, link.UUID, domain.DocumentTypeLink)
	assert.True(t, ent.IsNotFound(err), "another user finds nothing")
	require.NoError(t, c.ORM.Document.UpdateOne(link).SetDocumentState(domain.DocumentStateDeleted).Exec(ctx))
	_, err = places.GetDocumentByUUID(ctx, owner.ID, link.UUID, domain.DocumentTypeLink)
	assert.True(t, ent.IsNotFound(err), "a link in the Trash is not found")
}
