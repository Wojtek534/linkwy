package repository_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Real rows prove icon validation cannot be bypassed at the repository, and foreign writes stay hidden.
func TestObjectIcons_PersistValidateAndIsolate(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx := t.Context()
	catalogs, tags := c.Repository.CatalogRepository, c.Repository.TagRepository
	params := domain.CatalogParams{Name: "Reading", Color: domain.ColorBlue, Icon: "book-open"}
	catalog, err := catalogs.CreateCatalog(ctx, owner.ID, params)
	require.NoError(t, err)
	assert.Equal(t, "book-open", catalog.Icon)
	params.Icon = "👨‍👩‍👧‍👦"
	catalog, err = catalogs.UpdateCatalog(ctx, owner.ID, catalog.UUID, params)
	require.NoError(t, err)
	assert.Equal(t, params.Icon, catalog.Icon)
	_, err = catalogs.UpdateCatalog(ctx, other.ID, catalog.UUID, params)
	assert.True(t, ent.IsNotFound(err))
	_, err = catalogs.GetCatalogByUUID(ctx, other.ID, catalog.UUID)
	assert.True(t, ent.IsNotFound(err))
	assert.True(t, ent.IsNotFound(catalogs.MarkCatalogDeleted(ctx, other.ID, catalog.UUID)))
	params.Icon = "🎬🎬"
	_, err = catalogs.UpdateCatalog(ctx, owner.ID, catalog.UUID, params)
	require.Error(t, err)
	_, err = catalogs.CreateCatalog(ctx, owner.ID, params)
	require.Error(t, err)
	catalog, err = catalogs.GetCatalogByUUID(ctx, owner.ID, catalog.UUID)
	require.NoError(t, err)
	assert.Equal(t, "👨‍👩‍👧‍👦", catalog.Icon)
	tagParams := domain.TagParams{Name: "Study", Color: domain.ColorTeal, Icon: "🇵🇱"}
	tag, err := tags.CreateTag(ctx, owner.ID, tagParams)
	require.NoError(t, err)
	assert.Equal(t, tagParams.Icon, tag.Icon)
	tagParams.Icon = "unknown-drawing"
	tag, err = tags.UpdateTag(ctx, owner.ID, tag.UUID, tagParams)
	require.NoError(t, err)
	assert.Equal(t, tagParams.Icon, tag.Icon)
	_, err = tags.UpdateTag(ctx, other.ID, tag.UUID, tagParams)
	assert.True(t, ent.IsNotFound(err))
	_, err = tags.GetTagByUUID(ctx, other.ID, tag.UUID)
	assert.True(t, ent.IsNotFound(err))
	assert.True(t, ent.IsNotFound(tags.DeleteTag(ctx, other.ID, tag.UUID)))
	tagParams.Icon = "🎬🎬"
	_, err = tags.UpdateTag(ctx, owner.ID, tag.UUID, tagParams)
	require.Error(t, err)
	_, err = tags.CreateTag(ctx, owner.ID, tagParams)
	require.Error(t, err)
	tag, err = tags.GetTagByUUID(ctx, owner.ID, tag.UUID)
	require.NoError(t, err)
	assert.Equal(t, "unknown-drawing", tag.Icon)
}
