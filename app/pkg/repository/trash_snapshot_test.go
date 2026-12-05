package repository_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/repository"
)

type trashPageDriver struct {
	*entsql.Driver
	beforeRows func()
}

// QueryContext interleaves a restore before the page SELECT; a combined statement must use one snapshot.
func (d *trashPageDriver) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if strings.Contains(query, "ORDER BY") && d.beforeRows != nil {
		before := d.beforeRows
		d.beforeRows = nil
		before()
	}
	return d.Driver.QueryContext(ctx, query, args...)
}

func TestTrash_CountAndPageUseOneSnapshot(t *testing.T) {
	c, owner, _ := twoUsers(t)
	ctx := t.Context()
	var restoreID int
	for range 51 {
		item, err := c.ORM.Document.Create().SetUserID(owner.ID).SetDocumentType(domain.DocumentTypeNote).SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(time.Now()).Save(ctx)
		require.NoError(t, err)
		restoreID = item.ID
	}
	restored := false
	driver := &trashPageDriver{Driver: entsql.OpenDB(dialect.SQLite, c.Database.DB), beforeRows: func() {
		item := c.ORM.Document.GetX(ctx, restoreID)
		require.NoError(t, c.Repository.TrashRepository.Restore(ctx, owner.ID, domain.TrashKindNote, item.UUID))
		restored = true
	}}
	r := repository.NewTrashRepository(ent.NewClient(ent.Driver(driver)))
	page, err := r.ListTrash(ctx, owner.ID, 2)
	require.NoError(t, err)
	require.True(t, restored)
	assert.True(t, (page.Total == 51 && page.Page == 2 && len(page.Items) == 1) || (page.Total == 50 && page.Page == 1 && len(page.Items) == 50), "must return a coherent old or new snapshot: total=%d page=%d rows=%d", page.Total, page.Page, len(page.Items))
	current, err := c.Repository.TrashRepository.ListTrash(ctx, owner.ID, 1)
	require.NoError(t, err)
	assert.Equal(t, 50, current.Total)
}
