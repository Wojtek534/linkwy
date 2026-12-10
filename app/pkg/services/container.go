package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"

	"github.com/wojtek534/linkwy/app/config"
	"github.com/wojtek534/linkwy/app/data"
	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/migrate/migrations"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/funcmap"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/repository"
	"github.com/wojtek534/linkwy/app/pkg/tasks"
	"github.com/wojtek534/linkwy/app/static"
	"github.com/wojtek534/linkwy/app/templates"
)

const (
	// logDir is the folder of the data folder the desktop's log is written into.
	logDir = "logs"
	// developmentVersion is the version of a build that no release set: the one a developer runs.
	developmentVersion = "dev"
)

// Repository holds the stores, each behind the interface handlers and services see it by.
type Repository struct {
	// UserRepository manages the persisted first-run flag.
	UserRepository adapter.UserRepository
	// TrashRepository manages deleted objects and retention.
	TrashRepository adapter.TrashRepository
	// PinRepository manages pins and Dashboard preferences.
	PinRepository adapter.PinRepository
	// WorkspaceRepository manages boards and their cards.
	WorkspaceRepository adapter.WorkspaceRepository
	// WorkpodRepository manages ordered workpods and their memberships.
	WorkpodRepository adapter.WorkpodRepository
	// SearchRepository searches live objects in the user’s library.
	SearchRepository adapter.SearchRepository
	// RuleRepository manages rules on catalogs and tags.
	RuleRepository adapter.RuleRepository
	// TagRepository manages tags and their memberships.
	TagRepository adapter.TagRepository
	// CatalogRepository manages the catalog tree and document memberships.
	CatalogRepository adapter.CatalogRepository
	// PlaceRepository reads the places a sidebar lists and the object a page is about.
	PlaceRepository adapter.PlaceRepository
	// DocumentRepository reads and writes links and notes.
	DocumentRepository adapter.DocumentRepository
	// UserSettingRepository reads and writes a user's own switches and keys.
	UserSettingRepository adapter.UserSettingRepository
	// SiteRepository keeps what belongs to a site for every user alike: its icon, its place on the trusted list.
	SiteRepository adapter.SiteRepository
	// AppearanceRepository reads and writes how a user made Linkwy look.
	AppearanceRepository adapter.AppearanceRepository
}

// Container holds everything the program builds once at its start and shares from then on.
type Container struct {
	// Templates are the validated first-run catalog and tag choices.
	Templates *Templates
	// Version is the build's version.
	Version string
	// Config is the settings the program started with.
	Config config.Config
	// DataDir is the folder that holds the database and everything beside it.
	DataDir string
	// Database is the SQLite file and its pool.
	Database *Database
	// ORM is Ent's client on the same pool.
	ORM *ent.Client
	// Repository is the stores on that client.
	Repository Repository
	// EncryptionKey encrypts what Linkwy stores for later use; it never leaves the program.
	EncryptionKey []byte
	// LocalUser is the desktop's one user; a server has none.
	LocalUser *ent.User
	// Tasks is the task queue and the schedules.
	Tasks *tasks.Service
	// Secrets seals what Linkwy stores for later use, under the encryption key.
	Secrets *SecretBox
	// Fetcher makes every request Linkwy sends out.
	Fetcher *Fetcher
	// Rules files links through matching rules.
	Rules *Rules
	// Links saves a link from its address and fetches its page.
	Links *Links
	// LinkSecurity checks addresses before links to them are saved: one, or a file's worth at once.
	LinkSecurity *LinkSecurity
	// Backups keeps and restores the daily archives.
	Backups *Backups
	// Archives writes an account's whole library as one archive and reads one back.
	Archives *Archives
	// Transfer previews and imports portable content.
	Transfer *Transfer
	// Uploads keeps a file a user sent between its preview and what is done with it.
	Uploads *Uploads
	// Development says this is no release: a build that carries no version of its own. Only then does the
	// program answer on its development pages.
	Development bool
	// Appearance keeps the files of themes, snippets and icon packs in the data folder.
	Appearance *AppearanceStore
	// Icons is the icon pack the pages print from.
	Icons *Icons
	// IconPacks keeps the installed icon packs and gives each request the icons its account draws with.
	IconPacks *IconPacks
	// Static is the files a page loads, and the tag their addresses carry.
	Static *Static
	// Routes gives a template a route's address; the router fills it in.
	Routes *funcmap.Routes
	// Renderer prints the pages.
	Renderer *Renderer

	logFile *logx.DailyFile
}

// NewContainer builds the container in the start's order. The settings are read and the data folder opened; a
// file from a newer Linkwy stops the start, and a pending migration runs after the file is copied aside; the
// task queue's tables are installed; on a first start the encryption key is made, and on the desktop the local
// user. A container that could not be built is closed again before the error is returned.
func NewContainer(ctx context.Context, version string) (c *Container, err error) {
	c = &Container{Version: version, Development: version == developmentVersion, Routes: new(funcmap.Routes)}
	defer func() {
		if err != nil {
			err = errors.Join(err, c.Shutdown(ctx))
			c = nil
		}
	}()
	if c.Config, err = config.Load(); err != nil {
		return c, err
	}
	if c.DataDir, err = c.Config.DataDir(); err != nil {
		return c, err
	}
	if err = c.initLog(); err != nil {
		return c, err
	}
	if c.Database, err = OpenDatabase(ctx, c.DataDir, migrations.Files); err != nil {
		return c, err
	}
	c.ORM = ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, c.Database.DB)))
	c.Repository.UserRepository = repository.NewUserRepository(c.ORM)
	c.Repository.TrashRepository = repository.NewTrashRepository(c.ORM)
	c.Repository.PinRepository = repository.NewPinRepository(c.ORM)
	c.Repository.WorkspaceRepository = repository.NewWorkspaceRepository(c.ORM)
	c.Repository.WorkpodRepository = repository.NewWorkpodRepository(c.ORM)
	c.Repository.SearchRepository = repository.NewSearchRepository(c.ORM)
	c.Repository.RuleRepository = repository.NewRuleRepository(c.ORM)
	c.Repository.TagRepository = repository.NewTagRepository(c.ORM)
	c.Repository.CatalogRepository = repository.NewCatalogRepository(c.ORM)
	c.Repository.PlaceRepository = repository.NewPlaceRepository(c.ORM)
	c.Repository.DocumentRepository = repository.NewDocumentRepository(c.ORM)
	c.Repository.UserSettingRepository = repository.NewUserSettingRepository(c.ORM)
	c.Repository.SiteRepository = repository.NewSiteRepository(c.ORM)
	c.Repository.AppearanceRepository = repository.NewAppearanceRepository(c.ORM)
	if c.Templates, err = NewTemplates(data.Files, c.Database.DB); err != nil {
		return c, err
	}
	if c.Tasks, err = tasks.New(c.Database.DB, logx.With("part", "tasks")); err != nil {
		return c, err
	}
	if err = tasks.RegisterTrashEmpty(c.Tasks, c.Repository.TrashRepository); err != nil { //nolint:contextcheck // Every scheduled execution owns its bounded context, independent of startup.
		return c, err
	}
	if c.Uploads, err = NewUploads(c.DataDir); err != nil {
		return c, err
	}
	if err = tasks.RegisterUploadsSweep(c.Tasks, c.Uploads); err != nil { //nolint:contextcheck // Every scheduled execution owns its bounded context, independent of startup.
		return c, err
	}
	if c.EncryptionKey, err = LoadEncryptionKey(c.DataDir); err != nil {
		return c, err
	}
	if c.Config.Edition == domain.EditionDesktop {
		if c.LocalUser, err = EnsureLocalUser(ctx, c.ORM); err != nil {
			return c, err
		}
	}
	if err = c.initLinks(); err != nil {
		return c, err
	}
	if c.Appearance, err = NewAppearanceStore(c.DataDir, c.Config.Edition, shippedThemes()); err != nil {
		return c, err
	}
	if c.Icons, err = NewIcons(data.Files, BuiltInIconPack); err != nil {
		return c, err
	}
	if c.Static, err = NewStatic(static.Files); err != nil {
		return c, err
	}
	if c.Renderer, err = NewRenderer(templates.Files, funcmap.New(c.Icons, c.Static, c.Routes)); err != nil {
		return c, err
	}
	c.IconPacks = NewIconPacks(c.Appearance, c.Icons, c.Repository.AppearanceRepository)
	c.Renderer.UsePacks(c.IconPacks.ForRequest)
	c.Archives = NewArchives(c)
	c.Backups = NewBackups(c)
	if cleanupErr := c.Backups.SweepPreviews(time.Now()); cleanupErr != nil {
		logx.Warn("backup preview cleanup will be retried", "error", cleanupErr)
	}
	if err = tasks.RegisterBackupDaily(c.Tasks, c.Backups); err != nil { //nolint:contextcheck // Each scheduled execution owns its bounded context.
		return c, err
	}
	if c.Config.Edition == domain.EditionServer {
		if err = c.Tasks.Schedule("accounts.retention", "15 3 * * *", func(ctx context.Context) error { return c.RunAccountRetention(ctx, time.Now()) }); err != nil { //nolint:contextcheck // Each scheduled execution owns its bounded context.
			return c, err
		}
	}
	logx.Info("linkwy is ready", "version", version, "edition", string(c.Config.Edition), "schema", c.Database.SchemaVersion)
	return c, nil
}

// shippedThemes returns the themes built into the program, a folder a theme, or nil while it ships none.
func shippedThemes() fs.FS {
	themes, err := fs.Sub(data.Files, string(AppearanceThemes))
	if err != nil {
		return nil
	}
	if _, err := fs.Stat(themes, "."); err != nil {
		return nil
	}
	return themes
}

// initLinks builds what saves a link: the fetcher, which is the program's one way out to the network, the
// check on the built-in list of trusted sites, and the service whose queue fetches a saved link's page.
func (c *Container) initLinks() error {
	var err error
	if c.Secrets, err = NewSecretBox(c.EncryptionKey); err != nil {
		return err
	}
	c.Fetcher = NewFetcher(c.Config.Edition, c.Config.Port())
	if c.LinkSecurity, err = NewLinkSecurity(data.Files, c.Repository.SiteRepository, c.Repository.UserSettingRepository, c.Secrets, c.Fetcher, c.Version); err != nil {
		return err
	}
	RegisterSiteIconTask(c.Tasks, NewSiteIcons(c.Repository.SiteRepository, c.Fetcher), c.Repository.UserSettingRepository)
	c.Transfer = NewTransfer(c)
	c.Rules = NewRules(c.Repository.RuleRepository, c.Repository.DocumentRepository, c.Repository.CatalogRepository, c.Repository.TagRepository, c.Tasks)
	c.Links = NewLinks(c.Repository.DocumentRepository, c.Repository.UserSettingRepository, c.LinkSecurity,
		NewMetadata(c.Fetcher), NewSiteIcons(c.Repository.SiteRepository, c.Fetcher), c.Tasks, c.Database.DB)
	return nil
}

// initLog sets where the log goes: JSON lines to standard output on a server, for whatever collects them; text
// on the desktop, to the terminal and to one file a day in the data folder.
func (c *Container) initLog() error {
	level, err := c.Config.LogLevel()
	if err != nil {
		return err
	}
	if c.Config.Edition == domain.EditionServer {
		logx.Init(os.Stdout, logx.FormatJSON, level)
		return nil
	}
	if c.logFile, err = logx.NewDailyFile(filepath.Join(c.DataDir, logDir)); err != nil {
		return err
	}
	logx.Init(io.MultiWriter(os.Stderr, c.logFile), logx.FormatText, level)
	return nil
}

// Shutdown stops and closes what the container holds, in the reverse of the order it was built in: the tasks
// first, the database after them, the log last. It does so even where ctx is already done.
func (c *Container) Shutdown(ctx context.Context) error {
	var err error
	if c.Tasks != nil {
		err = errors.Join(err, c.Tasks.Stop(ctx))
	}
	if c.ORM != nil {
		// Ent's client closes the pool it was given, which is the database's own.
		if closeErr := c.ORM.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("closing the database %s: %w", c.Database.Path, closeErr))
		}
	} else if c.Database != nil {
		err = errors.Join(err, c.Database.Close())
	}
	if c.Uploads != nil {
		err = errors.Join(err, c.Uploads.Close())
	}
	if c.logFile != nil {
		err = errors.Join(err, c.logFile.Close())
	}
	return err
}
