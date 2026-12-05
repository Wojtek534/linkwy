package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	// asideDay and asideMoment end the name of a database set aside by a restore: the day, and the moment
	// where the day's name is taken.
	asideDay    = "2006-01-02"
	asideMoment = "2006-01-02-150405"
	// restoring ends the name the restored file is written under until it is whole.
	restoring = ".restoring"
)

// ErrNoDatabase reports a file that is no Linkwy database: it cannot be opened as one, it is damaged, or it
// holds no history of Linkwy's migrations.
var ErrNoDatabase = errors.New("the file is no Linkwy database")

// DatabasePath returns where the database of a data folder stands.
func DatabasePath(dataDir string) string {
	return filepath.Join(dataDir, databaseFile)
}

// CopyDatabase writes a whole, consistent copy of the data folder's database to path, while a server may
// be running on it: the copy is one moment's, whatever is written meanwhile. It fails where the folder
// holds no database and where a file is already at path. The encryption key, linkwy.key, is no part of the
// database and so of no copy: what Linkwy sealed with it cannot be read from the copy alone.
func CopyDatabase(ctx context.Context, dataDir, path string) error {
	source := DatabasePath(dataDir)
	if info, err := os.Stat(source); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("copying the database: %s holds no database", dataDir)
	}
	target, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("copying the database to %s: %w", path, err)
	}
	db, err := sql.Open(databaseDriver, dataSourceName(source))
	if err != nil {
		return fmt.Errorf("opening the database %s: %w", source, err)
	}
	database := &Database{Path: source, DB: db}
	return errors.Join(database.Copy(ctx, target), database.Close())
}

// CheckDatabaseFile reports why a file cannot stand as Linkwy's database: with ErrNoDatabase where it is
// no SQLite file that passes its own check or holds no history of Linkwy's migrations, and with
// ErrNewerData where it holds a migration this program does not know. The file is opened to be read, and
// nothing is written to it.
func CheckDatabaseFile(ctx context.Context, path string, files fs.FS) (err error) {
	if info, statErr := os.Stat(path); statErr != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("%w: %s is no file", ErrNoDatabase, path)
	}
	slashed := filepath.ToSlash(path)
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	query := url.Values{"mode": {"ro"}, "_pragma": {fmt.Sprintf("busy_timeout(%d)", busyTimeout.Milliseconds())}}
	db, err := sql.Open(databaseDriver, (&url.URL{Scheme: "file", Path: slashed, RawQuery: query.Encode()}).String())
	if err != nil {
		return fmt.Errorf("%w: %s: %w", ErrNoDatabase, path, err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	var sound string
	if err := db.QueryRowContext(ctx, `PRAGMA quick_check`).Scan(&sound); err != nil || sound != "ok" {
		return fmt.Errorf("%w: %s does not pass SQLite's check", ErrNoDatabase, path)
	}
	rows, err := db.QueryContext(ctx, `SELECT version FROM schema_migration ORDER BY version`)
	if err != nil {
		return fmt.Errorf("%w: %s holds no history of Linkwy's migrations", ErrNoDatabase, path)
	}
	defer rows.Close()
	known, err := loadMigrations(files)
	if err != nil {
		return err
	}
	held := 0
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return fmt.Errorf("%w: %s: %w", ErrNoDatabase, path, err)
		}
		if !slices.ContainsFunc(known, func(m migration) bool { return m.version == version }) {
			return fmt.Errorf("%w: %s holds migration %s, which this program does not know", ErrNewerData, path, version)
		}
		held++
	}
	if err := rows.Err(); err != nil || held == 0 {
		return fmt.Errorf("%w: %s holds no history of Linkwy's migrations", ErrNoDatabase, path)
	}
	return nil
}

// RestoreDatabase puts the file at source in the place of the data folder's database, for a Linkwy that is
// not running: its caller makes sure of that. The file is checked first, as CheckDatabaseFile checks it,
// and nothing is touched where it fails. The database that stands, with its write-ahead log, is then set
// aside under the name RestoreDatabase returns — the database's name, .bak- and the day — and never
// removed; the file is copied in under another name and takes the database's only once it is whole. Where
// the copy fails the database set aside is put back.
func RestoreDatabase(ctx context.Context, dataDir, source string, files fs.FS, now time.Time) (aside string, err error) {
	if err := CheckDatabaseFile(ctx, source, files); err != nil {
		return "", err
	}
	target := DatabasePath(dataDir)
	if same, err := sameFile(source, target); err != nil || same {
		return "", fmt.Errorf("restoring %s: it is the database itself: %w", source, err)
	}
	if err := os.MkdirAll(dataDir, dataDirMode); err != nil {
		return "", fmt.Errorf("making the data folder %s: %w", dataDir, err)
	}
	if _, statErr := os.Stat(target); statErr == nil {
		aside = target + backupInfix + now.Format(asideDay)
		if _, taken := os.Lstat(aside); taken == nil {
			aside = target + backupInfix + now.Format(asideMoment)
		}
		if err := moveDatabase(target, aside); err != nil {
			return "", err
		}
	}
	if err := copyWhole(source, target+restoring); err != nil {
		_ = os.Remove(target + restoring) // half a copy is none
		if aside != "" {
			err = errors.Join(err, moveDatabase(aside, target))
		}
		return "", fmt.Errorf("restoring %s: %w", source, err)
	}
	if err := os.Rename(target+restoring, target); err != nil {
		return aside, fmt.Errorf("restoring %s: %w", source, err)
	}
	return aside, nil
}

// moveDatabase renames a database and, where they stand, the two files of its write-ahead log, which
// SQLite finds by the database's name.
func moveDatabase(from, to string) error {
	if _, err := os.Lstat(to); err == nil {
		return fmt.Errorf("setting the database aside as %s: a file is already there", to)
	}
	if err := os.Rename(from, to); err != nil {
		return fmt.Errorf("setting the database aside as %s: %w", to, err)
	}
	for _, ending := range []string{"-wal", "-shm"} {
		if err := os.Rename(from+ending, to+ending); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("setting the database's log aside as %s: %w", to+ending, err)
		}
	}
	return nil
}

// sameFile reports whether two paths name one file. A path that names none is no one's same.
func sameFile(a, b string) (bool, error) {
	first, err := os.Stat(a)
	if err != nil {
		return false, err
	}
	second, err := os.Stat(b)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return os.SameFile(first, second), nil
}

// copyWhole writes a copy of a file, for its user alone, and fails where one is already there.
func copyWhole(from, to string) (err error) {
	source, err := os.Open(from) // #nosec G304 -- the file an operator names to the restore command, checked as a database before this
	if err != nil {
		return err
	}
	defer source.Close()
	// #nosec G304 -- a name of this file's making in the data folder
	target, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, dataFileMode)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, target.Close()) }()
	if _, err := io.Copy(target, source); err != nil {
		return err
	}
	return target.Sync()
}
