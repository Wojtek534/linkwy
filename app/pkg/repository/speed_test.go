package repository_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/seed"
)

// This is an ordinary make-check test, not an opt-in benchmark: the same fixed 11,000-item library as make
// seed exercises every source in every sort, including counts, plus the palette and source searches.
func TestLibrarySpeed(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	require.NoError(t, seed.Populate(ctx, c.ORM, owner.ID))
	catalogs, err := c.Repository.PlaceRepository.ListCatalogs(ctx, owner.ID)
	require.NoError(t, err)
	tags, err := c.Repository.PlaceRepository.ListTags(ctx, owner.ID)
	require.NoError(t, err)
	require.Len(t, catalogs, 1)
	require.Len(t, tags, 1)
	filters := []struct {
		name   string
		filter domain.DocumentFilter
	}{
		{"all", domain.DocumentFilter{}},
		{"links", domain.DocumentFilter{Type: domain.DocumentTypeLink}},
		{"notes", domain.DocumentFilter{Type: domain.DocumentTypeNote}},
		{"unsorted", domain.DocumentFilter{Unsorted: true}},
		{"without-tags", domain.DocumentFilter{WithoutTags: true}},
		{"catalog", domain.DocumentFilter{CatalogID: catalogs[0].ID}},
		{"tag", domain.DocumentFilter{TagID: tags[0].ID}},
	}
	for _, source := range filters {
		for _, order := range domain.DocumentSorts {
			t.Run(source.name+"/"+string(order), func(t *testing.T) {
				filter := source.filter
				filter.Sort = order
				start := time.Now()
				found, err := c.Repository.DocumentRepository.GetDocuments(ctx, owner.ID, filter)
				require.NoError(t, err)
				counts, err := c.Repository.DocumentRepository.CountDocuments(ctx, owner.ID, filter)
				elapsed := time.Since(start)
				require.NoError(t, err)
				require.NotEmpty(t, found)
				require.Positive(t, counts.Total())
				require.Less(t, elapsed, 200*time.Millisecond)
				t.Logf("page and counts: %s", elapsed)
			})
		}
	}
	for _, text := range []string{"ron", "Astronomy", "Observations", "NEAR", `"`, `x*y`, "*", "ga", "missing", "guide"} {
		t.Run(fmt.Sprintf("search/%q", text), func(t *testing.T) {
			start := time.Now()
			_, err := c.Repository.SearchRepository.Search(ctx, owner.ID, text, nil, 8)
			elapsed := time.Since(start)
			require.NoError(t, err)
			require.Less(t, elapsed, 200*time.Millisecond)
			t.Logf("palette: %s", elapsed)
		})
		for _, source := range filters {
			t.Run(fmt.Sprintf("source-search/%s/%q", source.name, text), func(t *testing.T) {
				filter := source.filter
				filter.Text = text
				start := time.Now()
				_, err := c.Repository.DocumentRepository.GetDocuments(ctx, owner.ID, filter)
				require.NoError(t, err)
				_, err = c.Repository.DocumentRepository.CountDocuments(ctx, owner.ID, filter)
				elapsed := time.Since(start)
				require.NoError(t, err)
				require.Less(t, elapsed, 200*time.Millisecond)
				t.Logf("page and counts: %s", elapsed)
			})
		}
	}
	// Repeating the development command must not double the library.
	require.NoError(t, seed.Populate(ctx, c.ORM, owner.ID))
	counts, err := c.Repository.DocumentRepository.CountDocuments(ctx, owner.ID, domain.DocumentFilter{})
	require.NoError(t, err)
	require.Equal(t, seed.Links, counts.Links)
	require.Equal(t, seed.Notes, counts.Notes)
}
