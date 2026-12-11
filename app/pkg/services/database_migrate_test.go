package services

import (
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent/migrate/migrations"
)

// The made-up migrations the tests run: a table, then a column on it, then a statement that cannot run.
var (
	firstMigration  = &fstest.MapFile{Data: []byte("CREATE TABLE notes (id integer PRIMARY KEY, body text NOT NULL);")}
	secondMigration = &fstest.MapFile{Data: []byte("ALTER TABLE notes ADD COLUMN title text NULL;\nCREATE INDEX notes_title ON notes (title);")}
	brokenMigration = &fstest.MapFile{Data: []byte("ALTER TABLE notes ADD COLUMN pinned integer NULL;\nINSERT INTO nowhere VALUES (1);")}
)

// It needs the database: a file that holds data must be copied aside before a pending migration changes it.
func TestMigrate_CopiesBeforeAMigration(t *testing.T) {
	dir := t.TempDir()
	one := fstest.MapFS{"20260101000000_first.sql": firstMigration, "atlas.sum": {Data: []byte("h1:x")}}
	two := fstest.MapFS{"20260101000000_first.sql": firstMigration, "20260201000000_second.sql": secondMigration}

	database, err := OpenDatabase(t.Context(), dir, one)
	require.NoError(t, err)
	assert.Equal(t, "20260101000000", database.SchemaVersion)
	_, err = database.DB.ExecContext(t.Context(), `INSERT INTO notes (body) VALUES ('kept')`)
	require.NoError(t, err)
	require.NoError(t, database.Close())
	copyPath := database.Path + backupInfix + "20260101000000"
	assert.NoFileExists(t, copyPath, "a first start has nothing to copy")

	database, err = OpenDatabase(t.Context(), dir, two)
	require.NoError(t, err)
	assert.Equal(t, "20260201000000", database.SchemaVersion)
	var body string
	require.NoError(t, database.DB.QueryRowContext(t.Context(), `SELECT body FROM notes WHERE title IS NULL`).Scan(&body))
	assert.Equal(t, "kept", body)
	require.NoError(t, database.Close())

	// The copy is the file as it stood before: it opens with the older migrations and lacks the new column.
	require.FileExists(t, copyPath)
	copyDir := t.TempDir()
	require.NoError(t, copyFile(copyPath, filepath.Join(copyDir, databaseFile)))
	before, err := OpenDatabase(t.Context(), copyDir, one)
	require.NoError(t, err)
	defer func() { assert.NoError(t, before.Close()) }()
	require.NoError(t, before.DB.QueryRowContext(t.Context(), `SELECT body FROM notes`).Scan(&body))
	assert.Equal(t, "kept", body)
	_, err = before.DB.ExecContext(t.Context(), `SELECT title FROM notes`)
	assert.Error(t, err)
}

// It needs the database: a file a newer program wrote must stop the start and stay as it is.
func TestMigrate_StopsOnNewerData(t *testing.T) {
	dir := t.TempDir()
	one := fstest.MapFS{"20260101000000_first.sql": firstMigration}
	two := fstest.MapFS{"20260101000000_first.sql": firstMigration, "20260201000000_second.sql": secondMigration}

	newer, err := OpenDatabase(t.Context(), dir, two)
	require.NoError(t, err)
	require.NoError(t, newer.Close())

	_, err = OpenDatabase(t.Context(), dir, one)
	require.ErrorIs(t, err, ErrNewerData)
	require.ErrorContains(t, err, "20260201000000")

	again, err := OpenDatabase(t.Context(), dir, two)
	require.NoError(t, err, "the newer program still opens it")
	require.NoError(t, again.Close())
}

// It needs the database: a migration that fails must leave nothing of itself behind.
func TestMigrate_AppliesAMigrationWholeOrNotAtAll(t *testing.T) {
	dir := t.TempDir()
	one := fstest.MapFS{"20260101000000_first.sql": firstMigration}
	broken := fstest.MapFS{"20260101000000_first.sql": firstMigration, "20260301000000_broken.sql": brokenMigration}

	database, err := OpenDatabase(t.Context(), dir, one)
	require.NoError(t, err)
	require.NoError(t, database.Close())

	_, err = OpenDatabase(t.Context(), dir, broken)
	require.ErrorContains(t, err, "applying migration 20260301000000_broken.sql")

	database, err = OpenDatabase(t.Context(), dir, one)
	require.NoError(t, err, "the file is as the failed migration found it")
	defer func() { assert.NoError(t, database.Close()) }()
	assert.Equal(t, "20260101000000", database.SchemaVersion)
	_, err = database.DB.ExecContext(t.Context(), `SELECT pinned FROM notes`)
	require.Error(t, err, "the column the broken migration added first is gone with it")
	var foreignKeys int
	require.NoError(t, database.DB.QueryRowContext(t.Context(), `PRAGMA foreign_keys`).Scan(&foreignKeys))
	assert.Equal(t, 1, foreignKeys)
}

// It needs the database: the migration that folds the Linkwy PD theme moves the accounts that chose it to the
// default, and leaves every other choice as it was.
func TestMigrate_FoldsLinkwyPDIntoTheDefault(t *testing.T) {
	const fold = "20261209150000_fold_linkwy_pd.sql"
	statement, err := migrations.Files.ReadFile(fold)
	require.NoError(t, err)
	tests := []struct {
		name  string
		theme string
		want  string
	}{
		{name: "the folded theme", theme: "Linkwy PD", want: "Linkwy"},
		{name: "the default", theme: "Linkwy", want: "Linkwy"},
		{name: "another shipped theme", theme: "Nord", want: "Nord"},
		{name: "a name that differs in case", theme: "linkwy pd", want: "linkwy pd"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			before := fstest.MapFS{"20260101000000_appearances.sql": {Data: []byte("CREATE TABLE user_appearances (id integer PRIMARY KEY, theme text NOT NULL);")}}
			database, err := OpenDatabase(t.Context(), dir, before)
			require.NoError(t, err)
			_, err = database.DB.ExecContext(t.Context(), `INSERT INTO user_appearances (theme) VALUES (?)`, tt.theme)
			require.NoError(t, err)
			require.NoError(t, database.Close())

			after := fstest.MapFS{"20260101000000_appearances.sql": before["20260101000000_appearances.sql"], fold: {Data: statement}}
			database, err = OpenDatabase(t.Context(), dir, after)
			require.NoError(t, err)
			defer func() { assert.NoError(t, database.Close()) }()
			var theme string
			require.NoError(t, database.DB.QueryRowContext(t.Context(), `SELECT theme FROM user_appearances`).Scan(&theme))
			assert.Equal(t, tt.want, theme)
		})
	}
}

// It needs the database: a library at the first migration is copied aside, then gains the four note display
// columns, and every account reads its four starts with the rest of its appearance as it was.
func TestMigrate_AddsNoteDisplayAtItsStarts(t *testing.T) {
	const initial = "20261128204300_initial.sql"
	statement, err := migrations.Files.ReadFile(initial)
	require.NoError(t, err)
	dir := t.TempDir()
	first := fstest.MapFS{initial: {Data: statement}}
	database, err := OpenDatabase(t.Context(), dir, first)
	require.NoError(t, err)
	accounts := []struct {
		id    int
		uuid  string
		email string
		theme string
	}{
		{id: 1, uuid: "00000000-0000-0000-0000-000000000001", email: "owner@example.com", theme: "Linkwy"},
		{id: 2, uuid: "00000000-0000-0000-0000-000000000002", email: "other@example.com", theme: "Nord"},
	}
	for _, account := range accounts {
		_, err = database.DB.ExecContext(t.Context(), `INSERT INTO users (id, created_at, updated_at, uuid, email) VALUES (?, datetime('now'), datetime('now'), ?, ?)`, account.id, account.uuid, account.email)
		require.NoError(t, err)
		_, err = database.DB.ExecContext(t.Context(), `INSERT INTO user_appearances (created_at, updated_at, mode, theme, font_size, user_id) VALUES (datetime('now'), datetime('now'), 'dark', ?, 18, ?)`, account.theme, account.id)
		require.NoError(t, err)
	}
	require.NoError(t, database.Close())

	database, err = OpenDatabase(t.Context(), dir, migrations.Files)
	require.NoError(t, err)
	defer func() { assert.NoError(t, database.Close()) }()
	assert.FileExists(t, database.Path+backupInfix+"20261128204300", "the program copies the library before it migrates")
	rows, err := database.DB.QueryContext(t.Context(), `SELECT theme, mode, font_size, note_width, note_spacing, note_headings, note_code FROM user_appearances ORDER BY user_id`)
	require.NoError(t, err)
	defer func() { assert.NoError(t, rows.Close()) }()
	var themes []string
	for rows.Next() {
		var theme, mode string
		var size int
		var width, spacing, headings, code *string
		require.NoError(t, rows.Scan(&theme, &mode, &size, &width, &spacing, &headings, &code))
		themes = append(themes, theme)
		assert.Equal(t, "dark", mode)
		assert.Equal(t, 18, size)
		assert.Nil(t, width, "each account starts on Normal")
		assert.Nil(t, spacing)
		assert.Nil(t, headings)
		assert.Nil(t, code, "and on Framed")
	}
	require.NoError(t, rows.Err())
	assert.Equal(t, []string{"Linkwy", "Nord"}, themes, "every row is kept")
}
