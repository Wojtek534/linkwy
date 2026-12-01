// Package main is the sample command, a developer's tool run from the app's folder. It puts a small library
// into a development run's data — a few catalogs, tags, a workspace with its workpods, a link and a note — so
// that the places of the app can be opened before the features that fill them are built. It adds the sample
// once: a library that already has a catalog is left as it is.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/catalog"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

// developmentVersion is the version of a build no release set, which is the one that answers on its
// development pages.
const developmentVersion = "dev"

func main() {
	ctx := context.Background()
	c, err := services.NewContainer(ctx, developmentVersion)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sample:", err)
		os.Exit(1)
	}
	err = errors.Join(run(ctx, c, os.Stdout), c.Shutdown(ctx))
	if err != nil {
		fmt.Fprintln(os.Stderr, "sample:", err)
		os.Exit(1)
	}
}

// run adds the sample to the library of the desktop's local user and prints what it made, with the addresses
// of the two pages no list leads to yet. A server has no local user, so it has no library to add to.
func run(ctx context.Context, c *services.Container, out io.Writer) error {
	if c.LocalUser == nil {
		return errors.New("the sample is the desktop edition's: a server has no local user")
	}
	has, err := c.ORM.Catalog.Query().Where(catalog.UserID(c.LocalUser.ID)).Exist(ctx)
	if err != nil {
		return fmt.Errorf("reading the library: %w", err)
	}
	if has {
		_, err = fmt.Fprintf(out, "sample: the library in %s already has catalogs; nothing was added\n", c.DataDir)
		return err
	}
	tx, err := c.ORM.Tx(ctx)
	if err != nil {
		return fmt.Errorf("starting the sample: %w", err)
	}
	link, note, err := add(ctx, tx.Client(), c.LocalUser)
	if err != nil {
		return errors.Join(err, tx.Rollback())
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("saving the sample: %w", err)
	}
	_, err = fmt.Fprintf(out, "sample: added 6 catalogs, 10 tags, 2 workspaces, 3 workpods, a link and a note to %s\n  the link's page: /link/%s\n  the note's page: /note/%s\n", c.DataDir, link.UUID, note.UUID)
	return err
}

// add writes the sample for the user and returns its link and its note.
func add(ctx context.Context, orm *ent.Client, owner *ent.User) (link, note *ent.Document, err error) {
	newCatalog := func(name string, color domain.Color, order int, parent *ent.Catalog) (*ent.Catalog, error) {
		create := orm.Catalog.Create().SetUser(owner).SetName(name).SetColor(color).SetOrder(order)
		if parent != nil {
			create.SetParent(parent).SetLevel(parent.Level + 1)
		}
		return create.Save(ctx)
	}
	if _, err = newCatalog("Articles", domain.ColorPurple, 0, nil); err != nil {
		return nil, nil, fmt.Errorf("adding a catalog: %w", err)
	}
	golang, err := newCatalog("Go", domain.ColorTeal, 1, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("adding a catalog: %w", err)
	}
	movies, err := newCatalog("Movies", domain.ColorRed, 2, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("adding a catalog: %w", err)
	}
	for order, under := range []struct {
		name   string
		parent *ent.Catalog
	}{{"Talks", golang}, {"Tools", golang}, {"Documentaries", movies}} {
		if _, err = newCatalog(under.name, under.parent.Color, order, under.parent); err != nil {
			return nil, nil, fmt.Errorf("adding a catalog: %w", err)
		}
	}
	for order, tag := range []struct {
		name  string
		color domain.Color
	}{
		{"Linkwy", domain.ColorBlack}, {"Reading", domain.ColorBlue}, {"Travel", domain.ColorOrange}, {"Finance", domain.ColorGreen},
		{"Health", domain.ColorPink}, {"AI", domain.ColorDarkGray}, {"Movies", domain.ColorRed}, {"Buy ideas", domain.ColorBrown},
		{"Marketing", domain.ColorYellow}, {"Blog", domain.ColorGray},
	} {
		if err = orm.Tag.Create().SetUser(owner).SetName(tag.name).SetColor(tag.color).SetOrder(order).Exec(ctx); err != nil {
			return nil, nil, fmt.Errorf("adding a tag: %w", err)
		}
	}
	work, err := orm.Workspace.Create().SetUser(owner).SetName("Work").SetColor(domain.ColorBlue).SetOrder(0).Save(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("adding a workspace: %w", err)
	}
	if err = orm.Workspace.Create().SetUser(owner).SetName("Home").SetColor(domain.ColorGreen).SetOrder(1).Exec(ctx); err != nil {
		return nil, nil, fmt.Errorf("adding a workspace: %w", err)
	}
	for order, name := range []string{"Release 1.0", "Reading list"} {
		workpod, err := orm.Workpod.Create().SetUser(owner).SetName(name).SetColor(domain.ColorOrange).Save(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("adding a workpod: %w", err)
		}
		if err = orm.WorkpodToWorkspace.Create().SetWorkpod(workpod).SetWorkspace(work).SetOrder(order).Exec(ctx); err != nil {
			return nil, nil, fmt.Errorf("placing a workpod on its board: %w", err)
		}
	}
	// A workpod on no board: only All workpods will lead to it.
	if err = orm.Workpod.Create().SetUser(owner).SetName("Ideas").Exec(ctx); err != nil {
		return nil, nil, fmt.Errorf("adding a workpod: %w", err)
	}
	link, err = orm.Document.Create().SetUser(owner).SetDocumentType(domain.DocumentTypeLink).
		SetTitle("The Go Programming Language").SetURL("https://go.dev/").SetDomain("go.dev").Save(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("adding a link: %w", err)
	}
	note, err = orm.Document.Create().SetUser(owner).SetDocumentType(domain.DocumentTypeNote).
		SetTitle("Questions for the accountant").SetContent("- What changes next year?").Save(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("adding a note: %w", err)
	}
	return link, note, nil
}
