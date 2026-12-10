//go:build !race

// The race detector slows every query many times over, so under it the limit would prove nothing: a run with
// -race leaves this file out, and make check runs it as before.

package repository_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/seed"
)

const (
	// speedLimit is how long a list with its counts, or a search, may take on the seeded library.
	speedLimit = 200 * time.Millisecond
	// speedTries is how often each case runs; the fastest is held to the limit, so one pause of a shared
	// machine — a pipeline's runner, a laptop busy elsewhere — does not fail a query that is fast.
	speedTries = 3
)

// fastest runs a case speedTries times and returns the shortest it took, failing the test where a run fails.
func fastest(t *testing.T, run func() error) time.Duration {
	t.Helper()
	best := time.Duration(1<<63 - 1)
	for range speedTries {
		start := time.Now()
		require.NoError(t, run())
		best = min(best, time.Since(start))
	}
	return best
}

// This is an ordinary make-check test, not an opt-in benchmark: the same fixed 11,000-item library as make
// seed exercises every source in every sort, including counts, plus the palette and source searches, each
// held to the limit by the fastest of its runs.
func TestLibrarySpeed_EveryListUnderTheLimit(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	require.NoError(t, seed.PopulateWithCopies(ctx, c.ORM, owner.ID))
	var pages, pageSize int64
	require.NoError(t, c.Database.DB.QueryRowContext(ctx, "PRAGMA page_count").Scan(&pages))
	require.NoError(t, c.Database.DB.QueryRowContext(ctx, "PRAGMA page_size").Scan(&pageSize))
	t.Logf("database allocated: %d bytes (%.2f MiB), including FTS, 10,000 copies of %d bytes", pages*pageSize, float64(pages*pageSize)/(1<<20), domain.LinkCopyMax)
	files, err := os.ReadDir(c.DataDir)
	require.NoError(t, err)
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".db") || strings.HasSuffix(file.Name(), "-wal") {
			info, err := os.Stat(filepath.Join(c.DataDir, file.Name()))
			require.NoError(t, err)
			t.Logf("database file %s: %d bytes", file.Name(), info.Size())
		}
	}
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
				var found []*ent.Document
				var counts domain.DocumentCounts
				elapsed := fastest(t, func() error {
					var err error
					if found, err = c.Repository.DocumentRepository.GetDocuments(ctx, owner.ID, filter); err != nil {
						return err
					}
					counts, err = c.Repository.DocumentRepository.CountDocuments(ctx, owner.ID, filter)
					return err
				})
				require.NotEmpty(t, found)
				require.Positive(t, counts.Total())
				require.Less(t, elapsed, speedLimit)
				t.Logf("page and counts: %s", elapsed)
			})
		}
	}
	for _, text := range []string{"ron", "Astronomy", "Observations", "NEAR", `"`, `x*y`, "*", "ga", "missing", "guide", "orbital spectrometer"} {
		t.Run(fmt.Sprintf("search/%q", text), func(t *testing.T) {
			elapsed := fastest(t, func() error {
				_, err := c.Repository.SearchRepository.Search(ctx, owner.ID, text, nil, 8)
				return err
			})
			require.Less(t, elapsed, speedLimit)
			t.Logf("palette: %s", elapsed)
		})
		for _, source := range filters {
			t.Run(fmt.Sprintf("source-search/%s/%q", source.name, text), func(t *testing.T) {
				filter := source.filter
				filter.Text = text
				elapsed := fastest(t, func() error {
					if _, err := c.Repository.DocumentRepository.GetDocuments(ctx, owner.ID, filter); err != nil {
						return err
					}
					_, err := c.Repository.DocumentRepository.CountDocuments(ctx, owner.ID, filter)
					return err
				})
				require.Less(t, elapsed, speedLimit)
				t.Logf("page and counts: %s", elapsed)
			})
		}
	}
	// Repeating the development command must not double the library.
	require.NoError(t, seed.PopulateWithCopies(ctx, c.ORM, owner.ID))
	counts, err := c.Repository.DocumentRepository.CountDocuments(ctx, owner.ID, domain.DocumentFilter{})
	require.NoError(t, err)
	require.Equal(t, seed.Links, counts.Links)
	require.Equal(t, seed.Notes, counts.Notes)
}
