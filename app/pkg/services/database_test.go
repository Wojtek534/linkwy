package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent/migrate/migrations"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// openTestDatabase opens a database with the program's own migrations in a temporary folder, and closes it when
// the test ends.
func openTestDatabase(t *testing.T) *Database {
	t.Helper()
	database, err := OpenDatabase(t.Context(), filepath.Join(t.TempDir(), "data folder"), migrations.Files)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, database.Close()) })
	return database
}

// insertUser writes a user straight into the database and returns its number.
func insertUser(t *testing.T, db *sql.DB, email string) int64 {
	t.Helper()
	now := time.Now().UTC()
	result, err := db.ExecContext(t.Context(),
		`INSERT INTO users (created_at, updated_at, uuid, email) VALUES (?, ?, ?, ?)`,
		now, now, domain.NewUUID().String(), email)
	require.NoError(t, err)
	id, err := result.LastInsertId()
	require.NoError(t, err)
	return id
}

// insertDocument writes a document of the given type straight into the database and returns its number.
func insertDocument(t *testing.T, db *sql.DB, userID int64, kind domain.DocumentType, title, content string) int64 {
	t.Helper()
	now := time.Now().UTC()
	result, err := db.ExecContext(t.Context(),
		`INSERT INTO documents (created_at, updated_at, uuid, user_id, document_type, title, content) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		now, now, domain.NewUUID().String(), userID, string(kind), title, content)
	require.NoError(t, err)
	id, err := result.LastInsertId()
	require.NoError(t, err)
	return id
}

// searchHits returns the kind and number of every object the full-text index finds for the words.
func searchHits(t *testing.T, db *sql.DB, words string) []string {
	t.Helper()
	rows, err := db.QueryContext(t.Context(),
		`SELECT kind || ':' || object_id FROM search WHERE search MATCH ? ORDER BY rowid`, `"`+words+`"`)
	require.NoError(t, err)
	defer rows.Close()
	hits := []string{}
	for rows.Next() {
		var hit string
		require.NoError(t, rows.Scan(&hit))
		hits = append(hits, hit)
	}
	require.NoError(t, rows.Err())
	return hits
}

// It needs the database: a first start in a folder that is not there yet.
func TestOpenDatabase_MakesTheFileAndItsSchema(t *testing.T) {
	database := openTestDatabase(t)

	assert.Equal(t, "20261209150000", database.SchemaVersion)
	info, err := os.Stat(database.Path)
	require.NoError(t, err)
	if runtime.GOOS != "windows" { // Windows has no such modes
		assert.Equal(t, os.FileMode(dataFileMode), info.Mode().Perm())
		folder, err := os.Stat(filepath.Dir(database.Path))
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(dataDirMode), folder.Mode().Perm())
	}

	settings := map[string]string{"journal_mode": "wal", "foreign_keys": "1", "busy_timeout": "5000"}
	for name, want := range settings {
		var got string
		require.NoError(t, database.DB.QueryRowContext(t.Context(), "PRAGMA "+name).Scan(&got))
		assert.Equal(t, want, got, name)
	}

	var tables int
	query := `SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' AND name NOT LIKE 'search%' AND name <> 'schema_migration'`
	require.NoError(t, database.DB.QueryRowContext(t.Context(), query).Scan(&tables))
	assert.Equal(t, 23, tables, "one table an entity")
}

// It needs the database: the same folder opened a second time.
func TestOpenDatabase_OpensAnExistingFileUnchanged(t *testing.T) {
	dir := t.TempDir()
	first, err := OpenDatabase(t.Context(), dir, migrations.Files)
	require.NoError(t, err)
	userID := insertUser(t, first.DB, "first@example.com")
	require.NoError(t, first.Close())

	second, err := OpenDatabase(t.Context(), dir, migrations.Files)
	require.NoError(t, err)
	defer func() { assert.NoError(t, second.Close()) }()

	assert.Equal(t, first.SchemaVersion, second.SchemaVersion)
	var email string
	require.NoError(t, second.DB.QueryRowContext(t.Context(), `SELECT email FROM users WHERE id = ?`, userID).Scan(&email))
	assert.Equal(t, "first@example.com", email)
	copies, err := filepath.Glob(first.Path + backupInfix + "*")
	require.NoError(t, err)
	assert.Empty(t, copies, "nothing was pending, so nothing is copied")
}

// It needs the database: the driver's full-text index must find any part of a word.
func TestDatabase_SearchFindsPartOfAWord(t *testing.T) {
	database := openTestDatabase(t)
	db := database.DB
	userID := insertUser(t, db, "reader@example.com")
	link := insertDocument(t, db, userID, domain.DocumentTypeLink, "Understanding photosynthesis", "")
	note := insertDocument(t, db, userID, domain.DocumentTypeNote, "Garden plan", "Sow the **Tomatoes** after the frost.")
	insertDocument(t, db, userID, domain.DocumentTypeHeader, "Photosynthesis reading", "")

	tests := []struct {
		name  string
		words string
		want  []string
	}{
		{name: "the middle of a word", words: "synth", want: []string{hit(domain.SearchKindDocument, link)}},
		{name: "another case", words: "PHOTO", want: []string{hit(domain.SearchKindDocument, link)}},
		{name: "a note's text", words: "tomato", want: []string{hit(domain.SearchKindDocument, note)}},
		{name: "two words in a row", words: "the frost", want: []string{hit(domain.SearchKindDocument, note)}},
		{name: "nothing saved", words: "zebra", want: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, searchHits(t, db, tt.words))
		})
	}
}

// hit is a search result as searchHits prints it.
func hit(kind domain.SearchKind, id int64) string {
	return fmt.Sprintf("%s:%d", kind, id)
}

// It needs the database: the triggers must keep the index in step with the three tables it reads.
func TestDatabase_SearchFollowsItsTables(t *testing.T) {
	database := openTestDatabase(t)
	db := database.DB
	ctx := t.Context()
	now := time.Now().UTC()
	userID := insertUser(t, db, "owner@example.com")
	link := insertDocument(t, db, userID, domain.DocumentTypeLink, "Quarterly report", "")

	_, err := db.ExecContext(ctx, `UPDATE documents SET title = ? WHERE id = ?`, "Annual summary", link)
	require.NoError(t, err)
	assert.Empty(t, searchHits(t, db, "quarterly"), "the old title is gone")
	assert.Equal(t, []string{hit(domain.SearchKindDocument, link)}, searchHits(t, db, "annual"))

	_, err = db.ExecContext(ctx, `UPDATE documents SET document_state = ?, deleted_at = ? WHERE id = ?`,
		string(domain.DocumentStateDeleted), now, link)
	require.NoError(t, err)
	assert.Empty(t, searchHits(t, db, "annual"), "a document in the Trash is not found")

	_, err = db.ExecContext(ctx, `UPDATE documents SET document_state = ?, deleted_at = NULL WHERE id = ?`,
		string(domain.DocumentStateActive), link)
	require.NoError(t, err)
	assert.Equal(t, []string{hit(domain.SearchKindDocument, link)}, searchHits(t, db, "annual"), "restored, it is found again")

	_, err = db.ExecContext(ctx, `DELETE FROM documents WHERE id = ?`, link)
	require.NoError(t, err)
	assert.Empty(t, searchHits(t, db, "annual"), "deleted for good, it leaves the index")

	// A catalog and a workpod that take the number the document had must each keep a row of their own.
	result, err := db.ExecContext(ctx,
		`INSERT INTO catalogs (created_at, updated_at, uuid, user_id, name) VALUES (?, ?, ?, ?, ?)`,
		now, now, domain.NewUUID().String(), userID, "Reading list")
	require.NoError(t, err)
	catalog, err := result.LastInsertId()
	require.NoError(t, err)
	result, err = db.ExecContext(ctx,
		`INSERT INTO workpods (created_at, updated_at, uuid, user_id, name) VALUES (?, ?, ?, ?, ?)`,
		now, now, domain.NewUUID().String(), userID, "Reading week")
	require.NoError(t, err)
	workpod, err := result.LastInsertId()
	require.NoError(t, err)
	assert.Equal(t, catalog, workpod, "both are the first of their table")

	want := []string{hit(domain.SearchKindCatalog, catalog), hit(domain.SearchKindWorkpod, workpod)}
	assert.Equal(t, want, searchHits(t, db, "reading"))

	var row int64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT rowid FROM search WHERE kind = 'workpod'`).Scan(&row))
	assert.Equal(t, domain.SearchRowID(domain.SearchKindWorkpod, int(workpod)), row, "the triggers and the domain agree")

	_, err = db.ExecContext(ctx, `UPDATE workpods SET workpod_state = ? WHERE id = ?`, string(domain.WorkpodStateDeleted), workpod)
	require.NoError(t, err)
	assert.Equal(t, []string{hit(domain.SearchKindCatalog, catalog)}, searchHits(t, db, "reading"))
}

// It needs the database: writers must queue behind one another, and none may be refused inside the busy timeout.
func TestDatabase_WritersQueue(t *testing.T) {
	database := openTestDatabase(t)
	db := database.DB
	userID := insertUser(t, db, "writer@example.com")

	const (
		writers = 8
		hold    = 150 * time.Millisecond // how long each keeps the lock: together well over one writer's patience
	)
	failures := make(chan error, writers)
	var group sync.WaitGroup
	started := time.Now()
	for n := range writers {
		group.Go(func() {
			failures <- writeSlowly(t.Context(), db, userID, n, hold)
		})
	}
	group.Wait()
	close(failures)

	for err := range failures {
		require.NoError(t, err, "busy: %v", IsBusy(err))
	}
	assert.GreaterOrEqual(t, time.Since(started), writers*hold, "the writers ran one after another")
	assert.Less(t, time.Since(started), busyTimeout)
	var written int
	require.NoError(t, db.QueryRowContext(t.Context(), `SELECT count(*) FROM documents`).Scan(&written))
	assert.Equal(t, writers, written)
}

// writeSlowly reads, waits and then writes inside one transaction: the pattern SQLite refuses at once when the
// transaction did not take the write lock as it began.
func writeSlowly(ctx context.Context, db *sql.DB, userID int64, n int, hold time.Duration) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, tx.Rollback())
		}
	}()
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM documents`).Scan(&count); err != nil {
		return err
	}
	time.Sleep(hold)
	now := time.Now().UTC()
	_, err = tx.ExecContext(ctx,
		`INSERT INTO documents (created_at, updated_at, uuid, user_id, document_type, title) VALUES (?, ?, ?, ?, ?, ?)`,
		now, now, domain.NewUUID().String(), userID, string(domain.DocumentTypeNote), fmt.Sprintf("note %d", n))
	if err != nil {
		return err
	}
	return tx.Commit()
}

// Upgrading an installation that once had an admin must retain its closed setup state.
func TestOpenDatabase_UpgradePreservesFirstAdminHistory(t *testing.T) {
	const initial = "20261128204300_initial.sql"
	sql, err := migrations.Files.ReadFile(initial)
	require.NoError(t, err)
	dir := t.TempDir()
	before, err := OpenDatabase(t.Context(), dir, fstest.MapFS{initial: {Data: sql}})
	require.NoError(t, err)
	insertUser(t, before.DB, "former@example.org")
	_, err = before.DB.ExecContext(t.Context(), "DELETE FROM users")
	require.NoError(t, err)
	require.NoError(t, before.Close())
	after, err := OpenDatabase(t.Context(), dir, migrations.Files)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, after.Close()) })
	open, err := NewOperatorAccounts(after.DB).SetupOpen(t.Context())
	require.NoError(t, err)
	assert.False(t, open)
}
