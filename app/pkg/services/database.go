package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"modernc.org/sqlite"
)

const (
	databaseFile   = "linkwy.db"
	databaseDriver = "sqlite"        // modernc.org/sqlite: SQLite in pure Go, so no build needs a C compiler
	busyTimeout    = 5 * time.Second // how long a writer waits for the one before it
	dataDirMode    = 0o700           // the data folder and the database are their user's alone
	dataFileMode   = 0o600
)

// Database is Linkwy's one SQLite file and the pool every read and write goes through.
type Database struct {
	// Path is the database file's place on disk.
	Path string
	// DB is the pool. Readers run together; a write takes the lock when it starts, so writers queue.
	DB *sql.DB
	// SchemaVersion is the newest migration the file holds.
	SchemaVersion string
}

// OpenDatabase opens the database in dir, making the folder and the file on a first start, and brings its schema
// up to the program's with the migrations in files. It fails with ErrNewerData on a file a newer Linkwy wrote.
func OpenDatabase(ctx context.Context, dir string, files fs.FS) (*Database, error) {
	if err := os.MkdirAll(dir, dataDirMode); err != nil {
		return nil, fmt.Errorf("making the data folder %s: %w", dir, err)
	}
	path := filepath.Join(dir, databaseFile)
	if err := touch(dir, databaseFile); err != nil {
		return nil, err
	}
	db, err := sql.Open(databaseDriver, dataSourceName(path))
	if err != nil {
		return nil, fmt.Errorf("opening the database %s: %w", path, err)
	}
	database := &Database{Path: path, DB: db}
	if err := db.PingContext(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("opening the database %s: %w", path, err), db.Close())
	}
	if err := database.migrate(ctx, files); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return database, nil
}

// Close closes the pool; SQLite folds its write-ahead log into the file as the last connection goes.
func (d *Database) Close() error {
	if err := d.DB.Close(); err != nil {
		return fmt.Errorf("closing the database %s: %w", d.Path, err)
	}
	return nil
}

// touch makes the file in the folder where there is none, so that the database is born readable by its user
// alone: SQLite would make it with the system's default, and gives its write-ahead log the mode of the file it
// finds. The file is opened through the folder, so no name can reach outside it.
func touch(dir, name string) (err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("opening the data folder %s: %w", dir, err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	file, err := root.OpenFile(name, os.O_CREATE|os.O_RDWR, dataFileMode)
	if err != nil {
		return fmt.Errorf("making %s in %s: %w", name, dir, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("making %s in %s: %w", name, dir, err)
	}
	return nil
}

// dataSourceName returns the address the driver opens the file by. The waiting time comes first, so that even
// the switch to the write-ahead log waits its turn; every transaction then takes the write lock as it begins,
// since one that reads first and writes later is refused at once when another writer is ahead of it.
func dataSourceName(path string) string {
	query := url.Values{}
	query.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", busyTimeout.Milliseconds()))
	query.Add("_pragma", "journal_mode(WAL)")
	query.Add("_pragma", "foreign_keys(1)")
	query.Set("_txlock", "immediate")
	query.Set("_time_format", "sqlite")
	slashed := filepath.ToSlash(path)
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed // a Windows path opens on its drive's letter
	}
	return (&url.URL{Scheme: "file", Path: slashed, RawQuery: query.Encode()}).String()
}

// IsBusy reports whether err is SQLite giving up on a lock: a writer that waited the whole busy timeout.
func IsBusy(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code()&0xff == sqliteBusy
}

// sqliteBusy is SQLite's own result code for a database that is locked by another connection.
const sqliteBusy = 5
