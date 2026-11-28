// Package main is the migrate command, a developer's tool run from the app's folder. `migrate diff {name}` writes
// the next migration: the difference between the migrations so far, replayed on an empty database in memory, and
// ent/schema. `migrate hash` renews the folder's checksums after a migration was added to by hand.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"

	atlas "ariga.io/atlas/sql/migrate"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/schema"
	_ "modernc.org/sqlite" // registers the sqlite driver, the same one the program runs on

	"github.com/wojtek534/linkwy/app/ent/migrate"
)

const (
	migrationsDir = "ent/migrate/migrations"
	// An empty database in memory, shared by the pool's connections, with foreign keys on as Ent asks.
	replayDatabase = "file:migrate?mode=memory&cache=shared&_pragma=foreign_keys(1)"
	usage          = "usage: migrate diff {name} | migrate hash"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
}

// run carries out the command the arguments name.
func run(ctx context.Context, args []string) error {
	dir, err := atlas.NewLocalDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("opening %s: %w", migrationsDir, err)
	}
	switch {
	case len(args) == 2 && args[0] == "diff":
		return diff(ctx, dir, args[1])
	case len(args) == 1 && args[0] == "hash":
		return hash(dir)
	default:
		return errors.New(usage)
	}
}

// diff writes the migration that takes the migrations so far to ent/schema, named by the present time and name.
// It writes nothing when the two already agree.
func diff(ctx context.Context, dir *atlas.LocalDir, name string) (err error) {
	db, err := sql.Open("sqlite", replayDatabase)
	if err != nil {
		return fmt.Errorf("opening the database in memory: %w", err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	options := []schema.MigrateOption{
		schema.WithDir(dir),
		schema.WithMigrationMode(schema.ModeReplay),
		schema.WithDialect(dialect.SQLite),
		schema.WithFormatter(atlas.DefaultFormatter),
	}
	if err := migrate.NewSchema(entsql.OpenDB(dialect.SQLite, db)).NamedDiff(ctx, name, options...); err != nil {
		return fmt.Errorf("writing the migration %q: %w", name, err)
	}
	return nil
}

// hash writes the folder's checksum file anew, so that a migration added to by hand is taken as it now stands.
func hash(dir *atlas.LocalDir) error {
	sum, err := dir.Checksum()
	if err != nil {
		return fmt.Errorf("summing %s: %w", migrationsDir, err)
	}
	if err := atlas.WriteSumFile(dir, sum); err != nil {
		return fmt.Errorf("writing the checksums of %s: %w", migrationsDir, err)
	}
	return nil
}
