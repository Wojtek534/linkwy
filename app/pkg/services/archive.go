package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/mikestefanello/backlite"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/repository"
)

// ArchiveResult is what an archive's import did.
type ArchiveResult struct {
	// Written is what the import's one transaction wrote.
	Written domain.ArchiveImported
	// Reported counts the links left out because the account's Safe Browsing check reports them.
	Reported int
	// Unchecked says the account's Safe Browsing check could not be made: the links were written unchecked,
	// as a link saved by hand is.
	Unchecked bool
	// Themes, Snippets and IconPacks count the files of a look that were installed.
	Themes, Snippets, IconPacks int
	// AlreadyThere counts the themes, snippets and packs the account could already use under their name.
	AlreadyThere int
	// LeftOut names each theme, snippet or pack that was refused, with the reason.
	LeftOut []string
}

// Archives writes an account's whole library as one Linkwy archive and reads one back: the export, the
// import into an empty library, the restore in place of one, and what the daily backup is made of.
type Archives struct {
	db       *sql.DB
	security *LinkSecurity
	queue    *backlite.Client
	store    *AppearanceStore
	themes   *Themes
	packs    *IconPacks
	edition  domain.Edition
	version  string
	limits   ArchiveLimits
}

// NewArchives returns the archive's service on what the container holds.
func NewArchives(c *Container) *Archives {
	return &Archives{
		db: c.Database.DB, security: c.LinkSecurity, queue: c.Tasks.Client, store: c.Appearance, themes: NewThemes(c.Appearance, false),
		packs: c.IconPacks, edition: c.Config.Edition, version: c.Version, limits: NewArchiveLimits(c.Config.Upload.ImportBytes()),
	}
}

// within runs work on a client that stands in one transaction of the database, committed when work
// returns no error and rolled back when it returns one. The transaction itself is handed over too, for
// the queue's tasks, which are written in it.
func (s *Archives) within(ctx context.Context, options *sql.TxOptions, work func(orm *ent.Client, tx *sql.Tx) error) (err error) {
	tx, err := s.db.BeginTx(ctx, options)
	if err != nil {
		return fmt.Errorf("starting the archive's transaction: %w", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, fmt.Errorf("rolling back the archive's transaction: %w", rollbackErr))
		}
	}()
	orm := ent.NewClient(ent.Driver(&linkSaveDriver{entsql.NewDriver(dialect.SQLite, entsql.Conn{ExecQuerier: tx})}))
	if err = work(orm, tx); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("committing the archive's transaction: %w", err)
	}
	return nil
}

// Read reads an uploaded file as an archive and checks it whole, under the import's limits. It writes
// nothing.
func (s *Archives) Read(file io.ReaderAt, size int64) (*domain.Archive, error) {
	return ReadArchive(file, size, s.limits)
}

// Empty reports whether the account's library holds nothing: whether an archive may be imported into it.
func (s *Archives) Empty(ctx context.Context, userID int) (empty bool, err error) {
	err = s.within(ctx, &sql.TxOptions{ReadOnly: true}, func(orm *ent.Client, _ *sql.Tx) error {
		empty, err = repository.NewArchiveRepository(orm).LibraryEmpty(ctx, userID)
		return err
	})
	return empty, err
}

// Export writes the account's whole library to w as one archive: the library as one read transaction saw
// it, then the account's own themes, snippets and icon packs as the folders they are. The archive is
// checked as an import would check it before a byte is written, so a library that could not be read back
// is found at its export and not at its restore. It holds no secret and no path of one computer.
func (s *Archives) Export(ctx context.Context, owner *ent.User, w io.Writer) error {
	var archive *domain.Archive
	err := s.within(ctx, &sql.TxOptions{ReadOnly: true}, func(orm *ent.Client, _ *sql.Tx) (err error) {
		archive, err = repository.NewArchiveRepository(orm).ExportLibrary(ctx, owner.ID)
		return err
	})
	if err != nil {
		return err
	}
	s.readLook(owner.UUID, archive)
	archive.Manifest = domain.ArchiveManifest{Format: domain.ArchiveFormat, AppVersion: s.version, Edition: s.edition, WrittenAt: time.Now().UTC()}
	if err := archive.Validate(); err != nil {
		return fmt.Errorf("checking the archive before it is written: %w", err)
	}
	return domain.WriteArchive(w, archive)
}

// readLook adds the account's own themes, snippets and icon packs to the archive. A file that cannot be
// read is logged and left out: a library is exported without a theme sooner than not at all.
func (s *Archives) readLook(owner uuid.UUID, archive *domain.Archive) {
	own := s.store.Own(owner)
	folders := func(kind AppearanceKind) []domain.ArchiveFolder {
		var kept []domain.ArchiveFolder
		entries, err := s.store.List(own, kind)
		if err != nil {
			logx.Warn("an archive leaves out a folder of the look: it could not be listed", logx.Err(err), "kind", string(kind))
			return nil
		}
		for _, entry := range entries {
			if !entry.Folder {
				continue
			}
			files, err := s.store.List(own, kind, entry.Name)
			if err != nil {
				logx.Warn("an archive leaves out a theme or an icon pack: it could not be listed", logx.Err(err), "name", entry.Name)
				continue
			}
			folder := domain.ArchiveFolder{Name: entry.Name}
			for _, file := range files {
				if file.Folder {
					continue
				}
				content, _, err := s.store.ReadFile(own, kind, AppearanceFileMax, entry.Name, file.Name)
				if err != nil {
					logx.Warn("an archive leaves out a file of the look: it could not be read", logx.Err(err), "name", entry.Name, "file", file.Name)
					continue
				}
				folder.Files = append(folder.Files, domain.ArchiveFile{Name: file.Name, Data: content})
			}
			if len(folder.Files) > 0 {
				kept = append(kept, folder)
			}
		}
		return kept
	}
	archive.Themes, archive.IconPacks = folders(AppearanceThemes), folders(AppearanceIcons)
	entries, err := s.store.List(own, AppearanceSnippets)
	if err != nil {
		logx.Warn("an archive leaves out the snippets: they could not be listed", logx.Err(err))
		return
	}
	for _, entry := range entries {
		if entry.Folder || !strings.HasSuffix(entry.Name, domain.ArchiveSnippetEnding) {
			continue
		}
		content, _, err := s.store.ReadFile(own, AppearanceSnippets, CSSMaxBytes, entry.Name)
		if err != nil {
			logx.Warn("an archive leaves out a snippet: it could not be read", logx.Err(err), "name", entry.Name)
			continue
		}
		archive.Snippets = append(archive.Snippets, domain.ArchiveFile{Name: entry.Name, Data: content})
	}
}

// Import writes an archive that Read returned as the account's library: into an empty library, or, where
// replace says so, in place of the one the account has. Before the transaction every link's trusted mark
// is worked out again and, where the account has a Safe Browsing key, every address is asked: a reported
// link is left out. One transaction then empties the library where it replaces it, finds it empty or
// fails with domain.ErrLibraryNotEmpty, writes every object and queues what is to be fetched — the page
// of a link the archive has no title of, the icon of a site that has none — so a failure at its last
// record leaves the library as it was. The desktop keeps the archive's icon of a site that has none; a
// server keeps none, since a site's icon is every account's. After the commit the themes, the snippets
// and the icon packs pass their own installers, and one that is refused is named in the result.
func (s *Archives) Import(ctx context.Context, owner *ent.User, archive *domain.Archive, replace bool) (ArchiveResult, error) {
	var result ArchiveResult
	options := domain.ArchiveImport{Replace: replace, Trusted: map[string]bool{}, Reported: map[uuid.UUID]bool{}}
	addresses := make([]string, 0, len(archive.Links))
	for _, link := range archive.Links {
		addresses = append(addresses, link.URL)
	}
	checks, err := s.security.CheckMany(ctx, owner.ID, addresses)
	if err != nil {
		logx.Warn("an archive's links were imported unchecked: their check could not be made", logx.Err(err), "user_id", owner.ID)
		result.Unchecked = true
	}
	for _, link := range archive.Links {
		check := checks[link.URL]
		options.Trusted[link.URL] = check.Trusted
		if check.Reported {
			options.Reported[link.UUID] = true
		}
	}
	result.Reported = len(options.Reported)
	if s.edition == domain.EditionDesktop {
		options.Icons = picturesAmong(archive.SiteIcons)
	}
	err = s.within(ctx, nil, func(orm *ent.Client, tx *sql.Tx) (err error) {
		if result.Written, err = repository.NewArchiveRepository(orm).ImportLibrary(ctx, owner.ID, archive, options); err != nil {
			return err
		}
		for _, id := range result.Written.Fetch {
			if _, err = s.queue.Add(linkFetch{UserID: owner.ID, UUID: id}).Ctx(ctx).Tx(tx).Save(); err != nil {
				return fmt.Errorf("queueing an imported link's fetch: %w", err)
			}
		}
		for _, site := range result.Written.Sites {
			if _, err = s.queue.Add(siteIconTask{UserID: owner.ID, Site: site}).Ctx(ctx).Tx(tx).Save(); err != nil {
				return fmt.Errorf("queueing an imported site's icon: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return ArchiveResult{}, err
	}
	s.queue.Notify()
	s.installLook(ctx, owner.UUID, archive, &result)
	return result, nil
}

// picturesAmong returns the icons that are the kind of picture their ending says, by their bytes, and no
// larger than an icon is kept: what an archive's file says of itself is not taken on its word.
func picturesAmong(icons []domain.ArchiveIcon) []domain.ArchiveIcon {
	var pictures []domain.ArchiveIcon
	for _, icon := range icons {
		contentType := http.DetectContentType(icon.Data)
		if extension, known := iconTypes[contentType]; known && extension == icon.Extension && len(icon.Data) <= siteIconMax {
			icon.ContentType = contentType
			pictures = append(pictures, icon)
		}
	}
	return pictures
}

// installLook passes the archive's themes, snippets and icon packs through their own installers — the
// manifest's reader, the stylesheet's scanner, the drawing's cleaner — into the account's own folders.
// One the account can already use under its name stays as it is; one that is refused is named.
func (s *Archives) installLook(ctx context.Context, owner uuid.UUID, archive *domain.Archive, result *ArchiveResult) {
	own := s.store.Own(owner)
	entriesOf := func(folder domain.ArchiveFolder) []ZipEntry {
		entries := make([]ZipEntry, 0, len(folder.Files))
		for _, file := range folder.Files {
			entries = append(entries, ZipEntry{Name: file.Name, Data: file.Data})
		}
		return entries
	}
	for _, theme := range archive.Themes {
		if _, found := s.store.Find(owner, AppearanceThemes, theme.Name); found {
			result.AlreadyThere++
			continue
		}
		if _, err := s.themes.Install(ctx, owner, entriesOf(theme)); err != nil {
			result.LeftOut = append(result.LeftOut, fmt.Sprintf("The theme %s: %s.", theme.Name, err))
			continue
		}
		result.Themes++
	}
	for _, pack := range archive.IconPacks {
		if _, found := s.store.Find(owner, AppearanceIcons, pack.Name); found {
			result.AlreadyThere++
			continue
		}
		if _, err := s.packs.Install(owner, own, entriesOf(pack)); err != nil {
			result.LeftOut = append(result.LeftOut, fmt.Sprintf("The icon pack %s: %s.", pack.Name, err))
			continue
		}
		result.IconPacks++
	}
	for _, snippet := range archive.Snippets {
		if _, found := s.store.Find(owner, AppearanceSnippets, snippet.Name); found {
			result.AlreadyThere++
			continue
		}
		if err := s.installSnippet(own, snippet); err != nil {
			result.LeftOut = append(result.LeftOut, fmt.Sprintf("The snippet %s: %s.", snippet.Name, err))
			continue
		}
		result.Snippets++
	}
}

// installSnippet scans one snippet and writes it where the account's snippets stand, under the lock a
// snippet's save holds.
func (s *Archives) installSnippet(own AppearanceScope, snippet domain.ArchiveFile) error {
	snippetWrites.Lock()
	defer snippetWrites.Unlock()
	if err := snippetFile(snippet.Name); err != nil {
		return err
	}
	// A concurrent install must never replace a file that arrived after its preview.
	if _, err := s.store.Stamp(own, AppearanceSnippets, snippet.Name); err == nil {
		return ErrSnippetExists
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	if err := ScanCSS(string(snippet.Data)); err != nil {
		return err
	}
	if err := s.store.Room(own, AppearanceSnippets); err != nil {
		return err
	}
	return s.store.WriteFile(own, AppearanceSnippets, snippet.Data, snippet.Name)
}
