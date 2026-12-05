package services

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent/migrate/migrations"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// tagNames returns the names of the tags a database file holds.
func tagNames(t *testing.T, path string) []string {
	t.Helper()
	db, err := sql.Open(databaseDriver, dataSourceName(path))
	require.NoError(t, err)
	defer db.Close()
	rows, err := db.QueryContext(t.Context(), `SELECT name FROM tags ORDER BY name`)
	require.NoError(t, err)
	defer rows.Close()
	names := []string{}
	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		names = append(names, name)
	}
	require.NoError(t, rows.Err())
	return names
}

// It needs the database: a copy made while the server writes opens, and holds what was written before it.
func TestCopyDatabase_CopiesWhileTheProgramRuns(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	require.NoError(t, c.ORM.Tag.Create().SetUserID(owner).SetName("Before").Exec(ctx))
	copied := filepath.Join(t.TempDir(), "copy.db")

	require.NoError(t, CopyDatabase(ctx, c.DataDir, copied), "a second connection copies beside the running program's own")
	require.NoError(t, c.ORM.Tag.Create().SetUserID(owner).SetName("After").Exec(ctx))
	assert.Equal(t, []string{"Before"}, tagNames(t, copied), "the copy is one moment's")
	require.NoError(t, CheckDatabaseFile(ctx, copied, migrations.Files))
	info, err := os.Stat(copied)
	require.NoError(t, err)
	if os.PathSeparator == '/' {
		assert.Zero(t, info.Mode().Perm()&0o077, "the copy is its user's alone")
	}
	_, err = os.Stat(filepath.Join(filepath.Dir(copied), "linkwy.key"))
	require.ErrorIs(t, err, os.ErrNotExist, "the key is no part of a copy")

	require.ErrorContains(t, CopyDatabase(ctx, c.DataDir, copied), "already there", "a copy is never written over")
	require.ErrorContains(t, c.Database.Copy(ctx, copied), "already there")
	require.ErrorContains(t, CopyDatabase(ctx, t.TempDir(), filepath.Join(t.TempDir(), "none.db")), "holds no database")
	aside := filepath.Join(t.TempDir(), "aside.db")
	require.NoError(t, c.Database.Copy(ctx, aside), "the running program copies its own database")
	assert.Equal(t, []string{"After", "Before"}, tagNames(t, aside))
}

// It needs the database: a restore checks the file first, sets the database aside and never removes it.
func TestRestoreDatabase_SetsTheDatabaseAsideAndPutsTheFileInItsPlace(t *testing.T) {
	ctx := t.Context()
	source := newArchiveContainer(t, domain.EditionDesktop)
	require.NoError(t, source.ORM.Tag.Create().SetUserID(source.LocalUser.ID).SetName("Restored").Exec(ctx))
	copied := filepath.Join(t.TempDir(), "copy.db")
	require.NoError(t, CopyDatabase(ctx, source.DataDir, copied))

	dataDir := t.TempDir()
	stood, err := OpenDatabase(ctx, dataDir, migrations.Files)
	require.NoError(t, err)
	_, err = stood.DB.ExecContext(ctx, `INSERT INTO users (uuid, email, created_at, updated_at) VALUES ('00000000-0000-0000-0000-000000000001', 'stood@example.com', datetime('now'), datetime('now'))`)
	require.NoError(t, err)
	require.NoError(t, stood.Close())
	day := time.Date(2026, 12, 5, 16, 30, 12, 0, time.UTC)

	notes := filepath.Join(t.TempDir(), "notes.txt")
	require.NoError(t, os.WriteFile(notes, []byte("not a database"), 0o600))
	other := filepath.Join(t.TempDir(), "other.db")
	plain, err := sql.Open(databaseDriver, dataSourceName(other))
	require.NoError(t, err)
	_, err = plain.ExecContext(ctx, `CREATE TABLE things (id INTEGER)`)
	require.NoError(t, err)
	require.NoError(t, plain.Close())
	for name, file := range map[string]string{"a file that is no database": notes, "another program's database": other, "no file": filepath.Join(t.TempDir(), "missing.db"), "a folder": t.TempDir()} {
		_, err := RestoreDatabase(ctx, dataDir, file, migrations.Files, day)
		require.ErrorIs(t, err, ErrNoDatabase, name)
	}
	older := fstest.MapFS{"20200101000000_first.sql": {Data: []byte("SELECT 1;")}}
	_, err = RestoreDatabase(ctx, dataDir, copied, older, day)
	require.ErrorIs(t, err, ErrNewerData, "a file a newer Linkwy wrote")
	_, err = RestoreDatabase(ctx, dataDir, DatabasePath(dataDir), migrations.Files, day)
	require.ErrorContains(t, err, "the database itself")
	entries, err := os.ReadDir(dataDir)
	require.NoError(t, err)
	for _, entry := range entries {
		assert.NotContains(t, entry.Name(), ".bak-", "a refused restore set the database aside")
	}

	aside, err := RestoreDatabase(ctx, dataDir, copied, migrations.Files, day)
	require.NoError(t, err)
	assert.Equal(t, DatabasePath(dataDir)+".bak-2026-12-05", aside)
	assert.Equal(t, []string{"Restored"}, tagNames(t, DatabasePath(dataDir)), "the file stands in the database's place")
	require.NoError(t, CheckDatabaseFile(ctx, aside, migrations.Files), "the database that stood is whole where it was set aside")
	again, err := RestoreDatabase(ctx, dataDir, copied, migrations.Files, day)
	require.NoError(t, err)
	assert.Equal(t, DatabasePath(dataDir)+".bak-2026-12-05-163012", again, "a second restore that day sets aside under the moment, and writes over nothing")
	_, err = os.Stat(aside)
	require.NoError(t, err, "the first set-aside copy is left")

	fresh := t.TempDir()
	aside, err = RestoreDatabase(ctx, filepath.Join(fresh, "data"), copied, migrations.Files, day)
	require.NoError(t, err, "into a data folder that holds no database yet")
	assert.Empty(t, aside)
}
