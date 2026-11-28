package services

import (
	"context"
	"errors"
	"fmt"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"

	"github.com/wojtek534/linkwy/app/config"
	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/migrate/migrations"
)

// Container holds everything the program builds once at its start and shares from then on.
type Container struct {
	// Config is the settings the program started with.
	Config config.Config
	// Database is the SQLite file and its pool.
	Database *Database
	// ORM is Ent's client on the same pool.
	ORM *ent.Client
}

// NewContainer builds the container in the start's order: the settings are read, the data folder is opened, a
// file from a newer Linkwy stops the start, and a pending migration runs after the file is copied aside. A
// container that could not be built is closed again before the error is returned.
func NewContainer(ctx context.Context) (*Container, error) {
	c := new(Container)
	var err error
	if c.Config, err = config.Load(); err != nil {
		return nil, err
	}
	dir, err := c.Config.DataDir()
	if err != nil {
		return nil, err
	}
	if c.Database, err = OpenDatabase(ctx, dir, migrations.Files); err != nil {
		return nil, err
	}
	c.ORM = ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, c.Database.DB)))
	return c, nil
}

// Shutdown closes what the container holds, the database last.
func (c *Container) Shutdown() error {
	var err error
	if c.ORM != nil {
		// Ent's client closes the pool it was given, which is the database's own.
		if closeErr := c.ORM.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("closing the database %s: %w", c.Database.Path, closeErr))
		}
	} else if c.Database != nil {
		err = errors.Join(err, c.Database.Close())
	}
	return err
}
