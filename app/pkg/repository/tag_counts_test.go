package repository_test

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
)

type countedTagDriver struct {
	*entsql.Driver
	calls int
}

// QueryContext counts the statements the raw aggregate actually sends to the database.
func (d *countedTagDriver) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	d.calls++
	return d.Driver.QueryContext(ctx, query, args...)
}

// Query counts Ent's statements too, so reverting to per-tag counts is caught by the same budget.
func (d *countedTagDriver) Query(ctx context.Context, query string, args, v any) error {
	d.calls++
	return d.Driver.Query(ctx, query, args, v)
}

func TestTagCounts_BatchesOwnedTagsAndRetainsZeros(t *testing.T) {
	c, owner, other := twoUsers(t)
	ctx := t.Context()
	for i := range 100 {
		_, err := c.Repository.TagRepository.CreateTag(ctx, owner.ID, domain.TagParams{Name: fmt.Sprintf("Tag %03d", i), Color: domain.ColorBlue})
		require.NoError(t, err)
	}
	foreign, err := c.Repository.TagRepository.CreateTag(ctx, other.ID, domain.TagParams{Name: "Foreign", Color: domain.ColorBlue})
	require.NoError(t, err)
	tags, err := c.Repository.TagRepository.ListTags(ctx, owner.ID)
	require.NoError(t, err)
	link, err := c.Repository.DocumentRepository.CreateLink(ctx, owner.ID, domain.LinkCreateParams{Address: "https://example.invalid/"})
	require.NoError(t, err)
	require.NoError(t, c.Repository.TagRepository.ChangeDocumentTags(ctx, owner.ID, []uuid.UUID{link.UUID}, tags[0].UUID, true))
	driver := &countedTagDriver{Driver: entsql.OpenDB(dialect.SQLite, c.Database.DB)}
	repo := repository.NewTagRepository(ent.NewClient(ent.Driver(driver)))
	counts, err := repo.CountsByTag(ctx, owner.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, driver.calls, "100 tags still require one aggregate statement")
	require.Len(t, counts, 100)
	assert.NotContains(t, counts, foreign.UUID)
	assert.Equal(t, domain.TagCounts{Links: 1}, counts[tags[0].UUID])
	assert.Equal(t, domain.TagCounts{}, counts[tags[99].UUID])
	_, err = c.Repository.DocumentRepository.MarkDeleted(ctx, owner.ID, []uuid.UUID{link.UUID})
	require.NoError(t, err)
	counts, err = repo.CountsByTag(ctx, owner.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.TagCounts{}, counts[tags[0].UUID])
}
