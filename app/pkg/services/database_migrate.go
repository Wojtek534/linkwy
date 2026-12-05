package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"time"
)

// ErrNewerData reports a database that a newer Linkwy than this program wrote: it holds a migration the program
// does not know, and is left untouched.
var ErrNewerData = errors.New("the data was written by a newer version of Linkwy")

const (
	migrationSuffix = ".sql"
	backupInfix     = ".bak-" // the copy made before a migration is the database's name, this and its old version
)

// migration is one file of the migrations: its version, which is the time in its name, and its SQL.
type migration struct {
	version string
	name    string
	script  string
}

// migrate brings the database's schema up to the program's, in the start's order: a file from a newer program
// stops it; a file that holds data is copied aside before the first pending migration; each migration then runs
// whole or not at all.
func (d *Database) migrate(ctx context.Context, files fs.FS) error {
	known, err := loadMigrations(files)
	if err != nil {
		return err
	}
	applied, err := d.appliedMigrations(ctx)
	if err != nil {
		return err
	}
	for _, version := range applied {
		if !slices.ContainsFunc(known, func(m migration) bool { return m.version == version }) {
			return fmt.Errorf("%w: %s holds migration %s, which this program does not know", ErrNewerData, d.Path, version)
		}
	}
	var pending []migration
	for _, m := range known {
		if !slices.Contains(applied, m.version) {
			pending = append(pending, m)
		}
	}
	if len(applied) > 0 {
		d.SchemaVersion = applied[len(applied)-1]
	}
	if len(pending) == 0 {
		return nil
	}
	if len(applied) > 0 {
		if err := d.backup(ctx, d.Path+backupInfix+d.SchemaVersion); err != nil {
			return err
		}
	}
	for _, m := range pending {
		if err := d.apply(ctx, m); err != nil {
			return fmt.Errorf("applying migration %s: %w", m.name, err)
		}
		d.SchemaVersion = m.version
	}
	return nil
}

// loadMigrations returns the migrations in files, oldest first.
func loadMigrations(files fs.FS) ([]migration, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, fmt.Errorf("listing the migrations: %w", err)
	}
	var migrations []migration
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, migrationSuffix) {
			continue
		}
		script, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, fmt.Errorf("reading migration %s: %w", name, err)
		}
		version, _, _ := strings.Cut(strings.TrimSuffix(name, migrationSuffix), "_")
		migrations = append(migrations, migration{version: version, name: name, script: string(script)})
	}
	slices.SortFunc(migrations, func(a, b migration) int { return strings.Compare(a.version, b.version) })
	return migrations, nil
}

// appliedMigrations returns the versions the database holds, oldest first, making their table on a first start.
func (d *Database) appliedMigrations(ctx context.Context) ([]string, error) {
	const createTable = `CREATE TABLE IF NOT EXISTS schema_migration (
		version TEXT NOT NULL PRIMARY KEY,
		name TEXT NOT NULL,
		applied_at TEXT NOT NULL
	)`
	if _, err := d.DB.ExecContext(ctx, createTable); err != nil {
		return nil, fmt.Errorf("making the migrations' history: %w", err)
	}
	rows, err := d.DB.QueryContext(ctx, `SELECT version FROM schema_migration ORDER BY version`)
	if err != nil {
		return nil, fmt.Errorf("reading the migrations' history: %w", err)
	}
	defer rows.Close()
	var versions []string
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, fmt.Errorf("reading the migrations' history: %w", err)
		}
		versions = append(versions, version)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading the migrations' history: %w", err)
	}
	return versions, nil
}

// backup writes a whole, consistent copy of the database to path. A copy already there is left as it is: it was
// made before an earlier try at the same migration, so it is the older and truer one.
func (d *Database) backup(ctx context.Context, path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	if _, err := d.DB.ExecContext(ctx, `VACUUM INTO ?`, path); err != nil {
		return fmt.Errorf("copying the database to %s before migrating: %w", path, err)
	}
	if err := os.Chmod(path, dataFileMode); err != nil {
		return fmt.Errorf("closing the copy %s to other users: %w", path, err)
	}
	return nil
}

// Copy writes a whole, consistent copy of the database to path while the program runs: what a backup of
// a server's database is, and what stands aside before a library is replaced. It fails where a file is
// already at path, so no copy is ever written over, and the copy is its user's alone. The encryption key
// is no part of the database and so of no copy.
func (d *Database) Copy(ctx context.Context, path string) error {
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("copying the database to %s: a file is already there", path)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("copying the database to %s: %w", path, err)
	}
	if _, err := d.DB.ExecContext(ctx, `VACUUM INTO ?`, path); err != nil {
		return fmt.Errorf("copying the database to %s: %w", path, err)
	}
	if err := os.Chmod(path, dataFileMode); err != nil {
		return fmt.Errorf("closing the copy %s to other users: %w", path, err)
	}
	return nil
}

// apply runs one migration and records it, in one transaction on one connection. Foreign keys are switched off
// around it and checked before it commits, as SQLite asks of a migration that rebuilds a table: the switch does
// nothing inside a transaction, so the migration's own lines for it cannot be relied on.
func (d *Database) apply(ctx context.Context, m migration) (err error) {
	conn, err := d.DB.Conn(ctx)
	if err != nil {
		return fmt.Errorf("taking a connection: %w", err)
	}
	defer func() {
		// The connection goes back to the pool, so it leaves as it came: no transaction open, foreign keys on.
		if err != nil {
			_, _ = conn.ExecContext(context.WithoutCancel(ctx), `ROLLBACK`) // nothing is open where BEGIN itself failed
		}
		_, restoreErr := conn.ExecContext(context.WithoutCancel(ctx), `PRAGMA foreign_keys = ON`)
		err = errors.Join(err, restoreErr, conn.Close())
	}()
	for _, statement := range []string{`PRAGMA foreign_keys = OFF`, `BEGIN IMMEDIATE`, m.script} {
		if _, err := conn.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	if err := checkForeignKeys(ctx, conn); err != nil {
		return err
	}
	const record = `INSERT INTO schema_migration (version, name, applied_at) VALUES (?, ?, ?)`
	if _, err := conn.ExecContext(ctx, record, m.version, m.name, time.Now().UTC().Format(time.RFC3339)); err != nil {
		return err
	}
	_, err = conn.ExecContext(ctx, `COMMIT`)
	return err
}

// checkForeignKeys fails when a row of the database points at a row that is not there.
func checkForeignKeys(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, `PRAGMA foreign_key_check`)
	if err != nil {
		return fmt.Errorf("checking the foreign keys: %w", err)
	}
	defer rows.Close()
	if rows.Next() {
		return errors.New("it leaves a row pointing at a row that is not there")
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("checking the foreign keys: %w", err)
	}
	return nil
}
