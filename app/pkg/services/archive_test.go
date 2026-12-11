package services

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/ent/tag"
	"github.com/wojtek534/linkwy/app/ent/user"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/seed"
)

// newArchiveContainer returns a container of the edition on a data folder of its own, shut down when the
// test ends. Its tasks are never started: nothing a test imports is fetched.
func newArchiveContainer(t *testing.T, edition domain.Edition) *Container {
	t.Helper()
	t.Setenv("LW_DATA_DIR", t.TempDir())
	t.Setenv("LW_EDITION", string(edition))
	c, err := NewContainer(t.Context(), "test")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, c.Shutdown(context.WithoutCancel(t.Context()))) })
	return c
}

// newAccount returns a new account of a server.
func newAccount(t *testing.T, c *Container, email string) *ent.User {
	t.Helper()
	account, err := c.ORM.User.Create().SetEmail(email).Save(t.Context())
	require.NoError(t, err)
	return account
}

// A 1×1 PNG, which is what its bytes say it is.
var onePixelPNG = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89\x00\x00\x00\rIDATx\x9cc\xf8\xcf\xc0\x00\x00\x03\x01\x01\x00\xc9\xfe\x92\xef\x00\x00\x00\x00IEND\xaeB`\x82")

// fillLibrary gives the account a library with an object of every kind an archive holds: catalogs three
// deep, tags, a rule of each kind, links and notes in catalogs and tags and in the Trash, a workpod with a
// header among its lines, a workspace that shows it, pins, a Dashboard in an order of its own, an
// appearance, a site's icon, and a theme, a snippet and an icon pack of its own.
func fillLibrary(t *testing.T, c *Container, owner *ent.User) {
	t.Helper()
	ctx, orm, id := t.Context(), c.ORM, owner.ID
	day := time.Date(2026, 11, 3, 9, 30, 0, 0, time.UTC)
	gone := day.Add(48 * time.Hour)

	reading, err := orm.Tag.Create().SetUserID(id).SetName("Reading").SetDescription("To read later").SetColor(domain.ColorBlue).SetIcon("tag").SetOrder(1).Save(ctx)
	require.NoError(t, err)
	work, err := orm.Tag.Create().SetUserID(id).SetName("Praca").SetColor(domain.ColorOrange).SetOrder(2).SetTagSource(domain.TagSourceTemplate).Save(ctx)
	require.NoError(t, err)
	dev, err := orm.Catalog.Create().SetUserID(id).SetName("Dev").SetColor(domain.ColorTeal).SetIcon("catalog").SetOrder(1).Save(ctx)
	require.NoError(t, err)
	golang, err := orm.Catalog.Create().SetUserID(id).SetName("Go").SetParentCatalogID(dev.ID).SetLevel(1).SetColor(domain.ColorBlue).SetIcon("🐹").Save(ctx)
	require.NoError(t, err)
	specs, err := orm.Catalog.Create().SetUserID(id).SetName("Specifications").SetParentCatalogID(golang.ID).SetLevel(2).SetCatalogSource(domain.CatalogSourceImport).Save(ctx)
	require.NoError(t, err)
	old, err := orm.Catalog.Create().SetUserID(id).SetName("Old").SetCatalogState(domain.CatalogStateDeleted).SetDeletedAt(gone).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, orm.CatalogToTag.Create().SetCatalogID(dev.ID).SetTagID(work.ID).SetOrder(3).Exec(ctx))

	link := func(address, title string) *ent.DocumentCreate {
		return orm.Document.Create().SetUserID(id).SetDocumentType(domain.DocumentTypeLink).SetURL(address).SetDomain(domain.SiteOf(address)).
			SetTitle(title).SetCreatedAt(day).SetUpdatedAt(day.Add(time.Hour))
	}
	spec, err := link("https://go.dev/ref/spec", "The Go Programming Language Specification").SetHeader("Introduction").
		SetDescription("The reference manual — zażółć gęślą jaźń.").SetHasDocumentChanged(true).SetIsTrusted(true).SetLastUsedAt(day.Add(3 * time.Hour)).SetOrder(4).Save(ctx)
	require.NoError(t, err)
	example, err := link("https://gobyexample.com/", "Go by Example").SetDocumentSource(domain.DocumentSourceExtension).Save(ctx)
	require.NoError(t, err)
	_, err = link("https://example.org/Some/Path?q=1", "").SetDocumentState(domain.DocumentStateProcessing).Save(ctx)
	require.NoError(t, err)
	trashed, err := link("https://go.dev/ref/spec", "An older copy").SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(gone).Save(ctx)
	require.NoError(t, err)
	note, err := orm.Document.Create().SetUserID(id).SetDocumentType(domain.DocumentTypeNote).SetTitle("Questions").
		SetContent("# Questions\n\n- [ ] Why *this*?\r\n\nTabs\tand a trailing space \n").SetCreatedAt(day).SetUpdatedAt(day).SetDocumentSource(domain.DocumentSourceImport).Save(ctx)
	require.NoError(t, err)
	lost, err := orm.Document.Create().SetUserID(id).SetDocumentType(domain.DocumentTypeNote).SetTitle("Thrown away").SetContent("gone").
		SetDocumentState(domain.DocumentStateDeleted).SetDeletedAt(gone).SetCreatedAt(day).SetUpdatedAt(day).Save(ctx)
	require.NoError(t, err)
	for i, row := range []*ent.Document{spec, example, note, trashed} {
		require.NoError(t, orm.DocumentToCatalog.Create().SetDocumentID(row.ID).SetCatalogID(specs.ID).SetOrder(i+1).Exec(ctx))
	}
	require.NoError(t, orm.DocumentToCatalog.Create().SetDocumentID(spec.ID).SetCatalogID(old.ID).Exec(ctx))
	require.NoError(t, orm.DocumentToTag.Create().SetDocumentID(spec.ID).SetTagID(reading.ID).SetOrder(7).Exec(ctx))
	require.NoError(t, orm.DocumentToTag.Create().SetDocumentID(note.ID).SetTagID(work.ID).Exec(ctx))
	require.NoError(t, orm.DocumentToTag.Create().SetDocumentID(lost.ID).SetTagID(work.ID).Exec(ctx))

	require.NoError(t, orm.Rule.Create().SetUserID(id).SetRuleType(domain.RuleTypeCatalog).SetObjectID(golang.ID).SetMatchPattern("go.dev").Exec(ctx))
	require.NoError(t, orm.Rule.Create().SetUserID(id).SetRuleType(domain.RuleTypeTag).SetObjectID(reading.ID).SetMatchType(domain.RuleMatchTypeURL).
		SetMatchPattern("github.com/*/issues/*").SetIsActive(false).Exec(ctx))

	header, err := orm.Document.Create().SetUserID(id).SetDocumentType(domain.DocumentTypeHeader).SetTitle("First").SetDescription("What to open first").
		SetCreatedAt(day).SetUpdatedAt(day).Save(ctx)
	require.NoError(t, err)
	pod, err := orm.Workpod.Create().SetUserID(id).SetName("Morning").SetColor(domain.ColorPurple).SetIcon("workpod").SetLastDocumentChangeAt(day).Save(ctx)
	require.NoError(t, err)
	podGone, err := orm.Workpod.Create().SetUserID(id).SetName("Evening").SetWorkpodState(domain.WorkpodStateDeleted).SetDeletedAt(gone).Save(ctx)
	require.NoError(t, err)
	for i, row := range []*ent.Document{header, spec, note, example} {
		require.NoError(t, orm.DocumentToWorkpod.Create().SetDocumentID(row.ID).SetWorkpodID(pod.ID).SetOrder(i).Exec(ctx))
	}
	require.NoError(t, orm.WorkpodToTag.Create().SetWorkpodID(pod.ID).SetTagID(reading.ID).SetOrder(2).Exec(ctx))
	board, err := orm.Workspace.Create().SetUserID(id).SetName("Daily").SetColor(domain.ColorGreen).SetOrder(1).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, orm.WorkpodToWorkspace.Create().SetWorkpodID(pod.ID).SetWorkspaceID(board.ID).SetWorkpodSize(domain.WorkpodSizeHalf).SetColor(domain.ColorRed).SetOrder(1).Exec(ctx))
	require.NoError(t, orm.WorkpodToWorkspace.Create().SetWorkpodID(podGone.ID).SetWorkspaceID(board.ID).SetOrder(2).Exec(ctx))

	for kind, object := range map[domain.PinType]int{domain.PinTypeLink: spec.ID, domain.PinTypeNote: note.ID, domain.PinTypeCatalog: dev.ID, domain.PinTypeWorkspace: board.ID, domain.PinTypeWorkpod: pod.ID} {
		require.NoError(t, orm.Pin.Create().SetUserID(id).SetPinType(kind).SetObjectID(object).SetCreatedAt(day).Exec(ctx))
	}
	groups := []domain.DashboardGroup{{Kind: domain.PinTypeWorkpod, Visible: true}, {Kind: domain.PinTypeNote}, {Kind: domain.PinTypeLink, Visible: true}, {Kind: domain.PinTypeCatalog, Visible: true}, {Kind: domain.PinTypeWorkspace}}
	require.NoError(t, c.Repository.PinRepository.SaveDashboard(ctx, id, groups))
	require.NoError(t, c.Repository.AppearanceRepository.SetMode(ctx, id, domain.AppearanceModeDark))
	require.NoError(t, c.Repository.AppearanceRepository.SetNote(ctx, id, domain.NoteDisplay{Width: domain.NoteWidthWide, Spacing: domain.NoteSpacingLoose, Headings: domain.NoteHeadingsSmall, Code: domain.NoteCodePlain}))
	require.NoError(t, c.Repository.AppearanceRepository.SetQuick(ctx, id, domain.AppearanceParams{AccentColor: "#147187", FontText: "IBM Plex Sans", FontSize: 15}))
	require.NoError(t, c.Repository.AppearanceRepository.SetSnippets(ctx, id, []string{"wide.css"}))
	require.NoError(t, c.Repository.UserSettingRepository.SetIconService(ctx, id, true))
	sealed, err := c.Secrets.Seal("a key that must never leave")
	require.NoError(t, err)
	require.NoError(t, c.Repository.UserSettingRepository.SetSafeBrowsingKey(ctx, id, sealed))
	setting, err := c.Repository.UserSettingRepository.GetUserSetting(ctx, id)
	require.NoError(t, err)
	require.NoError(t, c.ORM.UserSetting.UpdateOne(setting).SetBackupDir("/Users/anna/Backups").SetStartAtLogin(true).ClearSafeBrowsingKey().Exec(ctx))

	require.NoError(t, c.Repository.SiteRepository.SaveIcon(ctx, "go.dev", "png", "image/png", onePixelPNG))
	_, err = NewThemes(c.Appearance, false).Install(ctx, owner.UUID, []ZipEntry{
		{Name: ThemeManifest, Data: []byte(`{"name":"Dusk","version":"1.0.0","author":"Anna"}`)},
		{Name: ThemeStylesheet, Data: []byte(".theme-dark { --color-surface: #101216; }\n")},
	})
	require.NoError(t, err)
	own := c.Appearance.Own(owner.UUID)
	require.NoError(t, c.Appearance.WriteFile(own, AppearanceSnippets, []byte(".lw-shell { --shell-gap: 2rem; }\n"), "wide.css"))
	_, err = c.IconPacks.Install(owner.UUID, own, []ZipEntry{
		{Name: ThemeManifest, Data: []byte(`{"name":"Lines","version":"1.0.0","author":"Anna","licence":"MIT"}`)},
		{Name: "catalog.svg", Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M3 3h18v18H3z"/></svg>`)},
	})
	require.NoError(t, err)
}

// exported returns the account's archive as its export writes it, and as its reader reads that back.
func exported(t *testing.T, c *Container, owner *ent.User) ([]byte, *domain.Archive) {
	t.Helper()
	var written bytes.Buffer
	require.NoError(t, c.Archives.Export(t.Context(), owner, &written))
	archive, err := c.Archives.Read(bytes.NewReader(written.Bytes()), int64(written.Len()))
	require.NoError(t, err)
	return written.Bytes(), archive
}

// It needs the database: a library moves between the editions whole, every object under its own UUID.
func TestArchives_ALibraryMovesFromTheDesktopToAServerAndBack(t *testing.T) {
	desktop := newArchiveContainer(t, domain.EditionDesktop)
	fillLibrary(t, desktop, desktop.LocalUser)
	packed, archive := exported(t, desktop, desktop.LocalUser)

	assert.Equal(t, domain.ArchiveCounts{Links: 4, Notes: 2, Catalogs: 4, Tags: 2, Rules: 2, Workpods: 2, Workspaces: 1, Pins: 5, SiteIcons: 1, Themes: 1, Snippets: 1, IconPacks: 1}, archive.Manifest.Counts)
	assert.Equal(t, domain.ArchiveFormat, archive.Manifest.Format)
	assert.Equal(t, domain.EditionDesktop, archive.Manifest.Edition)
	for _, secret := range []string{"a key that must never leave", "/Users/anna/Backups", "backup", "start_at_login", "safe_browsing", "password", desktop.LocalUser.Email} {
		assert.NotContains(t, string(packed), secret, "the archive's bytes name %q", secret)
	}
	for _, workpod := range archive.Workpods {
		if workpod.Name == "Morning" {
			require.Len(t, workpod.Lines, 4)
			assert.Equal(t, "First", workpod.Lines[0].Header.Title, "a workpod's lines stand in their order, a header among them")
		}
	}
	for _, note := range archive.Notes {
		if note.Title == "Questions" {
			assert.Equal(t, "# Questions\n\n- [ ] Why *this*?\r\n\nTabs\tand a trailing space \n", note.Content, "a note's Markdown, byte for byte")
		}
	}

	server := newArchiveContainer(t, domain.EditionServer)
	anna := newAccount(t, server, "anna@example.com")
	empty, err := server.Archives.Empty(t.Context(), anna.ID)
	require.NoError(t, err)
	require.True(t, empty)
	result, err := server.Archives.Import(t.Context(), anna, archive, false)
	require.NoError(t, err)
	assert.Equal(t, domain.ArchiveCounts{Links: 4, Notes: 2, Catalogs: 4, Tags: 2, Rules: 2, Workpods: 2, Workspaces: 1, Pins: 5}, result.Written.Counts, "a server keeps no icon from an archive")
	assert.Zero(t, result.Written.Renamed, "every UUID was free, and every object kept its own")
	assert.Equal(t, []string{"example.org", "go.dev", "gobyexample.com"}, result.Written.Sites, "and queues the icon of each site instead")
	assert.Len(t, result.Written.Fetch, 1, "the link the archive has no title of is fetched")
	assert.Equal(t, [3]int{1, 1, 1}, [3]int{result.Themes, result.Snippets, result.IconPacks})
	assert.Empty(t, result.LeftOut)
	hasIcon, err := server.Repository.SiteRepository.HasIcon(t.Context(), "go.dev")
	require.NoError(t, err)
	assert.False(t, hasIcon)
	var queued int
	require.NoError(t, server.Database.DB.QueryRowContext(t.Context(), `SELECT count(*) FROM backlite_tasks WHERE queue = 'site.icon'`).Scan(&queued))
	assert.Equal(t, 3, queued, "one task a site, written with the import")
	first, err := server.ORM.User.Query().Where(user.ID(anna.ID)).Only(t.Context())
	require.NoError(t, err)
	assert.False(t, first.IsFirstLogin, "the first run ends")
	spec, err := server.ORM.Document.Query().Where(document.UserID(anna.ID), document.Title("The Go Programming Language Specification")).Only(t.Context())
	require.NoError(t, err)
	assert.True(t, spec.IsTrusted, "the trusted mark is worked out again: go.dev is on the built-in list")
	assert.Equal(t, "go.dev", spec.Domain)

	_, again := exported(t, server, anna)
	again.Manifest.WrittenAt, archive.Manifest.WrittenAt = time.Time{}, time.Time{}
	archive.Manifest.Edition, archive.Manifest.Counts.SiteIcons, archive.SiteIcons = domain.EditionServer, 0, nil
	assert.Equal(t, archive, again, "exported again, the same records: counts, words, orders, places, pins and the Trash")

	// And back: the desktop keeps the archive's icon of a site that has none.
	back := newArchiveContainer(t, domain.EditionDesktop)
	_, withIcon := exported(t, desktop, desktop.LocalUser)
	result, err = back.Archives.Import(t.Context(), back.LocalUser, withIcon, false)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Written.Counts.SiteIcons)
	assert.Equal(t, []string{"example.org", "gobyexample.com"}, result.Written.Sites)
	hasIcon, err = back.Repository.SiteRepository.HasIcon(t.Context(), "go.dev")
	require.NoError(t, err)
	assert.True(t, hasIcon)
}

// It needs the database: an archive goes into an empty library alone, once, and whole or not at all.
func TestArchives_Import_IntoAnEmptyLibraryOrInPlaceOfOne(t *testing.T) {
	source := newArchiveContainer(t, domain.EditionDesktop)
	fillLibrary(t, source, source.LocalUser)
	_, archive := exported(t, source, source.LocalUser)

	c := newArchiveContainer(t, domain.EditionServer)
	ctx := t.Context()
	anna, ben := newAccount(t, c, "anna@example.com"), newAccount(t, c, "ben@example.com")
	countOf := func(owner *ent.User) int {
		count, err := c.ORM.Document.Query().Where(document.UserID(owner.ID)).Count(ctx)
		require.NoError(t, err)
		return count
	}

	require.NoError(t, c.ORM.Tag.Create().SetUserID(anna.ID).SetName("Mine").Exec(ctx))
	_, err := c.Archives.Import(ctx, anna, archive, false)
	require.ErrorIs(t, err, domain.ErrLibraryNotEmpty, "a library with one tag")
	assert.Zero(t, countOf(anna))

	const requests = 6
	var (
		wait   sync.WaitGroup
		lock   sync.Mutex
		passed int
	)
	for range requests {
		wait.Go(func() {
			_, err := c.Archives.Import(ctx, ben, archive, false)
			lock.Lock()
			defer lock.Unlock()
			if err == nil {
				passed++
			} else {
				assert.ErrorIs(t, err, domain.ErrLibraryNotEmpty)
			}
		})
	}
	wait.Wait()
	assert.Equal(t, 1, passed, "of the imports sent at once into one empty library, one passed")
	assert.Equal(t, 7, countOf(ben), "four links, two notes and a header, once")

	result, err := c.Archives.Import(ctx, anna, archive, true)
	require.NoError(t, err, "in place of a library")
	assert.Equal(t, 7, countOf(anna))
	mine, err := c.ORM.Tag.Query().Where(tag.UserID(anna.ID), tag.Name("Mine")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, mine, "what the library held is gone")
	assert.Positive(t, result.Written.Renamed, "another account holds the archive's UUIDs: this one's objects took new ones")
	assert.Equal(t, 7, countOf(ben), "and the other account's library is as it was")

	// A replace that fails at its last records leaves the library as it was: the emptying is rolled back.
	broken := *archive
	twice := archive.Pins[len(archive.Pins)-1]
	twice.UUID = uuid.New()
	broken.Pins = append(append([]domain.ArchivePin{}, archive.Pins...), twice) // one object pinned twice, which the pins' index refuses
	before, _ := exported(t, c, anna)
	_, err = c.Archives.Import(ctx, anna, &broken, true)
	require.Error(t, err)
	after, _ := exported(t, c, anna)
	_, wantRecords := readBack(t, c, before)
	_, gotRecords := readBack(t, c, after)
	wantRecords.Manifest.WrittenAt, gotRecords.Manifest.WrittenAt = time.Time{}, time.Time{}
	assert.Equal(t, wantRecords, gotRecords)
}

// readBack reads an archive's bytes with the container's reader.
func readBack(t *testing.T, c *Container, packed []byte) ([]byte, *domain.Archive) {
	t.Helper()
	archive, err := c.Archives.Read(bytes.NewReader(packed), int64(len(packed)))
	require.NoError(t, err)
	return packed, archive
}

// It needs the database: the seeded library of 10,000 links and 1,000 notes is imported in one
// transaction in under the five seconds another writer waits for the lock.
func TestArchives_Import_TheSeededLibraryInUnderFiveSeconds(t *testing.T) {
	source := newArchiveContainer(t, domain.EditionDesktop)
	require.NoError(t, seed.Populate(t.Context(), source.ORM, source.LocalUser.ID))
	_, archive := exported(t, source, source.LocalUser)
	require.Equal(t, seed.Links, archive.Manifest.Counts.Links)
	require.Equal(t, seed.Notes, archive.Manifest.Counts.Notes)

	c := newArchiveContainer(t, domain.EditionDesktop)
	started := time.Now()
	result, err := c.Archives.Import(t.Context(), c.LocalUser, archive, false)
	took := time.Since(started)
	require.NoError(t, err)
	assert.Equal(t, seed.Links, result.Written.Counts.Links)
	assert.Less(t, took, 5*time.Second, "the import held the lock for %s", took)

	_, again := exported(t, c, c.LocalUser)
	again.Manifest.WrittenAt, archive.Manifest.WrittenAt = time.Time{}, time.Time{}
	assert.Equal(t, archive, again)
	held, err := c.ORM.Document.Query().Where(document.UserID(c.LocalUser.ID), document.UUID(uuid.MustParse(archive.Links[0].UUID.String()))).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, held)
}

// It needs the database: a row left in a state the app does not write is exported as an archive that can
// be read back, so that no such row stands between a library and its backup.
func TestArchives_Export_WritesWhatItsOwnReaderTakes(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionDesktop)
	ctx, id := t.Context(), c.LocalUser.ID
	changed := time.Date(2026, 11, 3, 9, 30, 0, 0, time.UTC)
	require.NoError(t, c.ORM.Catalog.Create().SetUserID(id).SetName("In the Trash with no day").SetCatalogState(domain.CatalogStateDeleted).SetUpdatedAt(changed).Exec(ctx))
	require.NoError(t, c.ORM.Workpod.Create().SetUserID(id).SetName("Out of the Trash with a day").SetDeletedAt(changed).Exec(ctx))
	gone, err := c.ORM.Tag.Create().SetUserID(id).SetName("Gone").Save(ctx)
	require.NoError(t, err)
	require.NoError(t, c.ORM.Rule.Create().SetUserID(id).SetRuleType(domain.RuleTypeTag).SetObjectID(gone.ID).SetMatchPattern("go.dev").Exec(ctx))
	require.NoError(t, c.ORM.Pin.Create().SetUserID(id).SetPinType(domain.PinTypeCatalog).SetObjectID(987654).Exec(ctx))
	require.NoError(t, c.ORM.Document.Create().SetUserID(id).SetDocumentType(domain.DocumentTypeHeader).SetTitle("A header of no workpod").Exec(ctx))
	require.NoError(t, c.ORM.Tag.DeleteOne(gone).Exec(ctx))

	_, archive := exported(t, c, c.LocalUser)
	require.Len(t, archive.Catalogs, 1)
	require.NotNil(t, archive.Catalogs[0].DeletedAt)
	assert.Equal(t, changed, *archive.Catalogs[0].DeletedAt, "the day it last changed")
	require.Len(t, archive.Workpods, 1)
	assert.Nil(t, archive.Workpods[0].DeletedAt)
	assert.Empty(t, archive.Rules, "a rule that files into nothing is left out")
	assert.Empty(t, archive.Pins, "and a pin of nothing")
}

// It needs two databases: every stored copy, including Trash and multibyte text at the byte limit,
// survives export, validated reading and import. A format 1 archive still imports without copies.
func TestArchives_PageCopiesRoundTripAndLegacyImport(t *testing.T) {
	source := newArchiveContainer(t, domain.EditionDesktop)
	fillLibrary(t, source, source.LocalUser)
	rows, err := source.ORM.Document.Query().Where(document.UserID(source.LocalUser.ID), document.DocumentTypeEQ(domain.DocumentTypeLink)).All(t.Context())
	require.NoError(t, err)
	for i, row := range rows {
		content := fmt.Sprintf("# Article %d\r\n\nZażółć gęślą jaźń.  \n\tExact bytes.\n", i)
		if i == 0 {
			content = strings.Repeat("ż", domain.LinkCopyMax/2)
		}
		require.NoError(t, source.ORM.Document.UpdateOne(row).SetContent(content).Exec(t.Context()))
	}
	_, archive := exported(t, source, source.LocalUser)
	destination := newArchiveContainer(t, domain.EditionDesktop)
	_, err = destination.Archives.Import(t.Context(), destination.LocalUser, archive, false)
	require.NoError(t, err)
	_, again := exported(t, destination, destination.LocalUser)
	require.Len(t, again.Links, len(archive.Links))
	for i := range archive.Links {
		assert.Equal(t, archive.Links[i].Content, again.Links[i].Content)
	}
	// Clear the format 2 addition and rewrite the actual manifest bytes as a format 1 exporter did.
	for i := range archive.Links {
		archive.Links[i].Content = ""
	}
	legacy := repacked(t, packed(t, archive), func(name string, content []byte) (string, []byte, bool) {
		if name == domain.ArchiveManifestFile {
			content = bytes.Replace(content, []byte(`"format":2`), []byte(`"format":1`), 1)
		}
		return name, content, true
	})
	old, err := destination.Archives.Read(bytes.NewReader(legacy), int64(len(legacy)))
	require.NoError(t, err)
	_, err = destination.Archives.Import(t.Context(), destination.LocalUser, old, true)
	require.NoError(t, err)
	_, again = exported(t, destination, destination.LocalUser)
	for _, link := range again.Links {
		assert.Empty(t, link.Content)
	}
}
