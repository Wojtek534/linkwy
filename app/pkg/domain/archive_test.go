package domain

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testArchive returns a small archive that passes its checks: a tag, three catalogs one under the other, a
// link and a note in them, a rule, a workpod with a header, a workspace and a pin.
func testArchive() *Archive {
	day := time.Date(2026, 11, 3, 9, 30, 0, 0, time.UTC)
	id := func(n byte) uuid.UUID { return uuid.UUID{15: n} }
	root, middle, link, note := id(1), id(2), id(10), id(11)
	return &Archive{
		Manifest: ArchiveManifest{Format: ArchiveFormat, AppVersion: "1.0.0", Edition: EditionDesktop, WrittenAt: day},
		Tags:     []ArchiveTag{{UUID: id(20), Name: "Reading", Color: ColorBlue, Source: TagSourceDefault, CreatedAt: day, UpdatedAt: day}},
		Catalogs: []ArchiveCatalog{
			{UUID: root, Name: "Dev", Color: ColorTeal, State: CatalogStateActive, Source: CatalogSourceDefault, CreatedAt: day, UpdatedAt: day},
			{UUID: middle, Parent: &root, Name: "Go", State: CatalogStateActive, Source: CatalogSourceDefault, CreatedAt: day, UpdatedAt: day},
			{UUID: id(3), Parent: &middle, Name: "Specifications", State: CatalogStateActive, Source: CatalogSourceDefault, CreatedAt: day, UpdatedAt: day},
		},
		Links: []ArchiveLink{{UUID: link, URL: "https://go.dev/ref/spec", Title: "The specification", State: DocumentStateActive, Source: DocumentSourceDefault, CreatedAt: day, UpdatedAt: day,
			Catalogs: []ArchivePlace{{UUID: id(3)}}, Tags: []ArchivePlace{{UUID: id(20)}}}},
		Notes: []ArchiveNote{{UUID: note, Title: "Questions", Content: "# Questions\n", State: DocumentStateActive, Source: DocumentSourceDefault, CreatedAt: day, UpdatedAt: day}},
		Rules: []ArchiveRule{{UUID: id(30), Type: RuleTypeTag, Target: id(20), MatchType: RuleMatchTypeDomain, Pattern: "go.dev", Active: true, CreatedAt: day, UpdatedAt: day}},
		Workpods: []ArchiveWorkpod{{UUID: id(40), Name: "Morning", State: WorkpodStateActive, Source: WorkpodSourceDefault, CreatedAt: day, UpdatedAt: day,
			Lines: []ArchiveLine{{Header: &ArchiveHeader{UUID: id(12), Title: "First", CreatedAt: day, UpdatedAt: day}}, {Document: &link}}}},
		Workspaces: []ArchiveWorkspace{{UUID: id(50), Name: "Daily", State: WorkspaceStateActive, Source: WorkspaceSourceDefault, CreatedAt: day, UpdatedAt: day,
			Cards: []ArchiveCard{{Workpod: id(40), Size: WorkpodSizeFull, Limit: WorkpodDocumentLimitUnlimited}}}},
		Pins:      []ArchivePin{{UUID: id(60), Type: PinTypeLink, Target: PinTargetDashboard, Object: link, CreatedAt: day}},
		SiteIcons: []ArchiveIcon{{Site: "go.dev", Extension: "png", Data: []byte("png")}},
	}
}

func TestArchive_Validate_TakesWhatALibraryHolds(t *testing.T) {
	require.NoError(t, testArchive().Validate())
	require.NoError(t, (&Archive{Manifest: ArchiveManifest{Format: 1, Edition: EditionServer}}).Validate(), "an empty library's archive")
}

func TestArchive_Validate_RefusesWhatNoLibraryHolds(t *testing.T) {
	gone := time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC)
	id := func(n byte) uuid.UUID { return uuid.UUID{15: n} }
	tests := []struct {
		name   string
		change func(a *Archive)
		want   string
	}{
		{name: "a format this Linkwy does not read", change: func(a *Archive) { a.Manifest.Format = ArchiveFormat + 1 }, want: "format"},
		{name: "no edition", change: func(a *Archive) { a.Manifest.Edition = "cloud" }, want: "manifest"},
		{name: "a link in a catalog the archive does not hold", change: func(a *Archive) { a.Links[0].Catalogs[0].UUID = id(99) }, want: "does not hold"},
		{name: "a link in a tag the archive does not hold", change: func(a *Archive) { a.Links[0].Tags[0].UUID = id(99) }, want: "does not hold"},
		{name: "a link in one catalog twice", change: func(a *Archive) { a.Links[0].Catalogs = append(a.Links[0].Catalogs, a.Links[0].Catalogs[0]) }, want: "twice"},
		{name: "a rule that files into nothing", change: func(a *Archive) { a.Rules[0].Target = id(1) }, want: "does not hold"},
		{name: "a pin of a missing object", change: func(a *Archive) { a.Pins[0].Object = id(99) }, want: "does not hold"},
		{name: "a pin of the wrong kind", change: func(a *Archive) { a.Pins[0].Type = PinTypeNote }, want: "does not hold"},
		{name: "a workpod's line that names nothing", change: func(a *Archive) { missing := id(99); a.Workpods[0].Lines[1].Document = &missing }, want: "the archive does not"},
		{name: "a line that is a header and a link at once", change: func(a *Archive) { a.Workpods[0].Lines[0].Document = &a.Links[0].UUID }, want: "not one of"},
		{name: "a card of a missing workpod", change: func(a *Archive) { a.Workspaces[0].Cards[0].Workpod = id(99) }, want: "does not hold"},
		{name: "a catalog under a missing parent", change: func(a *Archive) { missing := id(99); a.Catalogs[1].Parent = &missing }, want: "does not hold"},
		{name: "a cycle of catalogs", change: func(a *Archive) { a.Catalogs[0].Parent = &a.Catalogs[2].UUID }, want: "its own ancestor"},
		{name: "a catalog that is its own parent", change: func(a *Archive) { a.Catalogs[0].Parent = &a.Catalogs[0].UUID }, want: "its own ancestor"},
		{name: "a sixth level", change: func(a *Archive) {
			for n := byte(4); n <= 6; n++ {
				parent := id(n - 1)
				a.Catalogs = append(a.Catalogs, ArchiveCatalog{UUID: id(n), Parent: &parent, Name: "Deeper", State: CatalogStateActive, Source: CatalogSourceDefault, CreatedAt: gone, UpdatedAt: gone})
			}
		}, want: "deeper than 5 levels"},
		{name: "a UUID that stands twice", change: func(a *Archive) { a.Notes[0].UUID = a.Links[0].UUID }, want: "stands twice"},
		{name: "a header under a link's UUID", change: func(a *Archive) { a.Workpods[0].Lines[0].Header.UUID = a.Links[0].UUID }, want: "stands twice"},
		{name: "no UUID", change: func(a *Archive) { a.Tags[0].UUID = uuid.Nil }, want: "no UUID"},
		{name: "an address that is none", change: func(a *Archive) { a.Links[0].URL = "javascript:alert(1)" }, want: "no web address"},
		{name: "an address not in order", change: func(a *Archive) { a.Links[0].URL = "HTTPS://Go.dev/ref/spec#top" }, want: "no web address"},
		{name: "two live links of one address", change: func(a *Archive) {
			second := a.Links[0]
			second.UUID = id(13)
			a.Links = append(a.Links, second)
		}, want: "two links"},
		{name: "a title past its length", change: func(a *Archive) { a.Links[0].Title = strings.Repeat("ż", LinkTitleMax+1) }, want: "words"},
		{name: "a state that is none", change: func(a *Archive) { a.Links[0].State = "archived" }, want: "state"},
		{name: "in the Trash with no day", change: func(a *Archive) { a.Links[0].State = DocumentStateDeleted }, want: "Trash"},
		{name: "a day of deleting outside the Trash", change: func(a *Archive) { a.Notes[0].DeletedAt = &gone }, want: "Trash"},
		{name: "a note past 50,000 characters", change: func(a *Archive) { a.Notes[0].Content = strings.Repeat("a", NoteContentMax+1) }, want: "the note"},
		{name: "a colour that is none of the thirteen", change: func(a *Archive) { a.Catalogs[0].Color = "#ff0000" }, want: "colour"},
		{name: "a tag with no colour", change: func(a *Archive) { a.Tags[0].Color = "" }, want: "colour"},
		{name: "an icon that is a path", change: func(a *Archive) { a.Catalogs[0].Icon = "../../secret" }, want: "icon"},
		{name: "two tags of one name", change: func(a *Archive) {
			a.Tags = append(a.Tags, ArchiveTag{UUID: id(21), Name: "READING", Color: ColorRed, Source: TagSourceDefault, CreatedAt: gone, UpdatedAt: gone})
		}, want: "two tags"},
		{name: "a pattern that is none", change: func(a *Archive) { a.Rules[0].Pattern = "go dev" }, want: "pattern"},
		{name: "a card's width that is none", change: func(a *Archive) { a.Workspaces[0].Cards[0].Size = "5_4" }, want: "width"},
		{name: "one object pinned twice", change: func(a *Archive) {
			twice := a.Pins[0]
			twice.UUID = id(61)
			a.Pins = append(a.Pins, twice)
		}, want: "pinned twice"},
		{name: "an accent that is no colour", change: func(a *Archive) { a.Settings.Appearance.AccentColor = "red; } body { display: none" }, want: "appearance"},
		{name: "an unknown note width", change: func(a *Archive) { a.Settings.Appearance.NoteWidth = "normal" }, want: "note display"},
		{name: "an unknown note spacing", change: func(a *Archive) { a.Settings.Appearance.NoteSpacing = "enormous" }, want: "note display"},
		{name: "an unknown note heading", change: func(a *Archive) { a.Settings.Appearance.NoteHeadings = "tiny" }, want: "note display"},
		{name: "a note code injection", change: func(a *Archive) { a.Settings.Appearance.NoteCode = "plain; }" }, want: "note display"},
		{name: "a theme named by a path", change: func(a *Archive) { a.Settings.Appearance.Theme = "../Night" }, want: "plain name"},
		{name: "a snippet that is no stylesheet", change: func(a *Archive) { a.Settings.Appearance.Snippets = []string{"run.js"} }, want: ".css"},
		{name: "half a Dashboard", change: func(a *Archive) { a.Settings.Dashboard = []ArchiveDashboardGroup{{Kind: PinTypeLink}} }, want: "Dashboard"},
		{name: "an icon of an address with colons", change: func(a *Archive) { a.SiteIcons[0].Site = "::1" }, want: "icon"},
		{name: "an icon that is an SVG", change: func(a *Archive) { a.SiteIcons[0].Extension = "svg" }, want: "icon"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			archive := testArchive()
			tt.change(archive)
			err := archive.Validate()
			require.ErrorIs(t, err, ErrArchive)
			assert.ErrorContains(t, err, tt.want)
		})
	}
}

func TestWriteArchive_WritesEveryKindUnderItsOwnName(t *testing.T) {
	archive := testArchive()
	archive.Themes = []ArchiveFolder{{Name: "Dusk", Files: []ArchiveFile{{Name: "theme.css", Data: []byte(".theme-dark {}")}}}}
	archive.Snippets = []ArchiveFile{{Name: "wide.css", Data: []byte(".lw-shell {}")}}
	archive.IconPacks = []ArchiveFolder{{Name: "Lines", Files: []ArchiveFile{{Name: "catalog.svg", Data: []byte("<svg/>")}}}}
	archive.Manifest.Format = 0 // the writer sets the format and the counts, whatever it is given

	var out bytes.Buffer
	require.NoError(t, WriteArchive(&out, archive))
	read, err := zip.NewReader(bytes.NewReader(out.Bytes()), int64(out.Len()))
	require.NoError(t, err)
	names := make([]string, 0, len(read.File))
	for _, file := range read.File {
		names = append(names, file.Name)
		assert.True(t, file.Mode().IsRegular(), "%s is no plain file", file.Name)
	}
	assert.Equal(t, []string{
		"manifest.json", "links.json", "notes.json", "catalogs.json", "tags.json", "rules.json", "workpods.json", "workspaces.json", "pins.json", "settings.json",
		"notes/00000000-0000-0000-0000-00000000000b.md", "site-icons/go.dev.png", "snippets/wide.css", "themes/Dusk/theme.css", "icon-packs/Lines/catalog.svg",
	}, names)
	manifest, err := read.Open("manifest.json")
	require.NoError(t, err)
	var text bytes.Buffer
	_, err = text.ReadFrom(manifest)
	require.NoError(t, err)
	assert.Contains(t, text.String(), `"format":2`)
	assert.Contains(t, text.String(), `"links":1,"notes":1,"catalogs":3,"tags":1,"rules":1,"workpods":1,"workspaces":1,"pins":1,"site_icons":1,"themes":1,"snippets":1,"icon_packs":1`)
}

func TestArchiveSiteFits(t *testing.T) {
	for site, want := range map[string]bool{"go.dev": true, "sub.example-site.co.uk": true, "localhost": true, "192.168.1.10": true, "::1": false, "": false, "a..b": false, "../x": false, "Go.dev": false, "a/b": false} {
		assert.Equal(t, want, ArchiveSiteFits(site), site)
	}
}
