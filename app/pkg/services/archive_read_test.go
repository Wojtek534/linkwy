package services

import (
	"archive/zip"
	"bytes"
	"io"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// smallArchive returns an archive with a record of every kind, each naming the others by their UUIDs.
func smallArchive() *domain.Archive {
	day := time.Date(2026, 11, 3, 9, 30, 0, 0, time.UTC)
	gone := day.Add(24 * time.Hour)
	id := func(n byte) uuid.UUID { return uuid.UUID{15: n} }
	parent, link, note, header := id(1), id(10), id(11), id(12)
	return &domain.Archive{
		Manifest: domain.ArchiveManifest{AppVersion: "1.0.0", Edition: domain.EditionDesktop, WrittenAt: day},
		Tags:     []domain.ArchiveTag{{UUID: id(20), Name: "Reading", Color: domain.ColorBlue, Source: domain.TagSourceDefault, CreatedAt: day, UpdatedAt: day}},
		Catalogs: []domain.ArchiveCatalog{
			{UUID: parent, Name: "Dev", Color: domain.ColorTeal, State: domain.CatalogStateActive, Source: domain.CatalogSourceDefault, CreatedAt: day, UpdatedAt: day, Tags: []domain.ArchivePlace{{UUID: id(20), Order: 1}}},
			{UUID: id(2), Parent: &parent, Name: "Go", Icon: "🐹", State: domain.CatalogStateDeleted, Source: domain.CatalogSourceImport, CreatedAt: day, UpdatedAt: day, DeletedAt: &gone, Tags: []domain.ArchivePlace{}},
		},
		Links: []domain.ArchiveLink{{
			UUID: link, URL: "https://go.dev/ref/spec", Title: "The Go Programming Language Specification", Heading: "Introduction", Description: "The manual.",
			State: domain.DocumentStateActive, Source: domain.DocumentSourceDefault, Edited: true, Order: 3, CreatedAt: day, UpdatedAt: day, LastUsedAt: &gone,
			Catalogs: []domain.ArchivePlace{{UUID: id(2), Order: 2}}, Tags: []domain.ArchivePlace{{UUID: id(20)}},
		}},
		Notes: []domain.ArchiveNote{{
			UUID: note, Title: "Questions", Content: "# Questions\r\n\n- [ ] one\n", State: domain.DocumentStateActive, Source: domain.DocumentSourceImport,
			CreatedAt: day, UpdatedAt: day, Catalogs: []domain.ArchivePlace{}, Tags: []domain.ArchivePlace{},
		}},
		Rules: []domain.ArchiveRule{{UUID: id(30), Type: domain.RuleTypeCatalog, Target: parent, MatchType: domain.RuleMatchTypeDomain, Pattern: "go.dev", Active: true, CreatedAt: day, UpdatedAt: day}},
		Workpods: []domain.ArchiveWorkpod{{
			UUID: id(40), Name: "Morning", Color: domain.ColorPurple, State: domain.WorkpodStateActive, Source: domain.WorkpodSourceDefault, CreatedAt: day, UpdatedAt: day, ChangedAt: &day,
			Tags:  []domain.ArchivePlace{{UUID: id(20), Order: 4}},
			Lines: []domain.ArchiveLine{{Header: &domain.ArchiveHeader{UUID: header, Title: "First", Description: "Open these", CreatedAt: day, UpdatedAt: day}}, {Document: &link}, {Document: &note}},
		}},
		Workspaces: []domain.ArchiveWorkspace{{
			UUID: id(50), Name: "Daily", Color: domain.ColorGreen, Order: 1, State: domain.WorkspaceStateActive, Source: domain.WorkspaceSourceDefault, CreatedAt: day, UpdatedAt: day,
			Cards: []domain.ArchiveCard{{Workpod: id(40), Size: domain.WorkpodSizeHalf, Limit: domain.WorkpodDocumentLimitUnlimited, Color: domain.ColorRed, Order: 1}},
		}},
		Pins: []domain.ArchivePin{{UUID: id(60), Type: domain.PinTypeNote, Target: domain.PinTargetDashboard, Object: note, CreatedAt: day}},
		Settings: domain.ArchiveSettings{
			Dashboard:  []domain.ArchiveDashboardGroup{{Kind: domain.PinTypeNote, Visible: true}, {Kind: domain.PinTypeLink}, {Kind: domain.PinTypeCatalog, Visible: true}, {Kind: domain.PinTypeWorkspace}, {Kind: domain.PinTypeWorkpod, Visible: true}},
			Appearance: domain.ArchiveAppearance{Mode: domain.AppearanceModeDark, Theme: "Dusk", AccentColor: "#147187", FontSize: 15, Snippets: []string{"wide.css"}, IconPack: "Lines"},
			Services:   domain.ArchiveServices{UseIconService: true},
		},
		SiteIcons: []domain.ArchiveIcon{{Site: "go.dev", Extension: "png", Data: onePixelPNG}},
		Themes:    []domain.ArchiveFolder{{Name: "Dusk", Files: []domain.ArchiveFile{{Name: "manifest.json", Data: []byte(`{"name":"Dusk"}`)}, {Name: "theme.css", Data: []byte(".theme-dark {}")}}}},
		Snippets:  []domain.ArchiveFile{{Name: "wide.css", Data: []byte(".lw-shell {}")}},
		IconPacks: []domain.ArchiveFolder{{Name: "Lines", Files: []domain.ArchiveFile{{Name: "catalog.svg", Data: []byte("<svg/>")}, {Name: "manifest.json", Data: []byte(`{"name":"Lines"}`)}}}},
	}
}

// packed returns the archive as WriteArchive writes it.
func packed(t *testing.T, archive *domain.Archive) []byte {
	t.Helper()
	var out bytes.Buffer
	require.NoError(t, domain.WriteArchive(&out, archive))
	return out.Bytes()
}

// repacked returns an archive's bytes with each entry passed through change, which returns the entry's
// name and content as they are to stand, or keep false to leave it out; then the extra entries.
func repacked(t *testing.T, source []byte, change func(name string, content []byte) (string, []byte, bool), extra ...zipped) []byte {
	t.Helper()
	from, err := zip.NewReader(bytes.NewReader(source), int64(len(source)))
	require.NoError(t, err)
	var out bytes.Buffer
	to := zip.NewWriter(&out)
	write := func(name string, content []byte, mode fs.FileMode) {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		if mode != 0 {
			header.SetMode(mode)
		}
		entry, err := to.CreateHeader(header)
		require.NoError(t, err)
		_, err = entry.Write(content)
		require.NoError(t, err)
	}
	for _, file := range from.File {
		opened, err := file.Open()
		require.NoError(t, err)
		content, err := io.ReadAll(opened)
		require.NoError(t, err)
		require.NoError(t, opened.Close())
		name, changed, keep := file.Name, content, true
		if change != nil {
			name, changed, keep = change(file.Name, content)
		}
		if keep {
			write(name, changed, 0)
		}
	}
	for _, entry := range extra {
		write(entry.name, []byte(entry.content), entry.mode)
	}
	require.NoError(t, to.Close())
	return out.Bytes()
}

func TestReadArchive_ReadsBackWhatWasWritten(t *testing.T) {
	archive := smallArchive()
	written := packed(t, archive)
	require.True(t, IsArchive(bytes.NewReader(written), int64(len(written))))

	read, err := ReadArchive(bytes.NewReader(written), int64(len(written)), NewArchiveLimits(1<<20))
	require.NoError(t, err)
	archive.Manifest.Format, archive.Manifest.Counts = domain.ArchiveFormat, archive.Counts()
	assert.Equal(t, archive, read, "a record of each kind, written and read back the same")

	notes := newZip(t, zipped{name: "note-One.md", content: "# One"})
	assert.False(t, IsArchive(notes, notes.Size()), "a .zip of notes is no archive")
	assert.False(t, IsArchive(strings.NewReader("URL,Title\n"), 10), "nor is a file that is no .zip")
}

func TestReadArchive_RefusesWhatIsNoArchiveAndWritesNothing(t *testing.T) {
	whole := packed(t, smallArchive())
	replace := func(name, content string) func(string, []byte) (string, []byte, bool) {
		return func(entry string, kept []byte) (string, []byte, bool) {
			if entry == name {
				return entry, []byte(content), true
			}
			return entry, kept, true
		}
	}
	edit := func(name, old, with string) func(string, []byte) (string, []byte, bool) {
		return func(entry string, kept []byte) (string, []byte, bool) {
			if entry == name {
				require.Contains(t, string(kept), old)
				return entry, []byte(strings.Replace(string(kept), old, with, 1)), true
			}
			return entry, kept, true
		}
	}
	rename := func(name, to string) func(string, []byte) (string, []byte, bool) {
		return func(entry string, kept []byte) (string, []byte, bool) {
			if entry == name {
				return to, kept, to != ""
			}
			return entry, kept, true
		}
	}
	note := "notes/00000000-0000-0000-0000-00000000000b.md"
	limits := NewArchiveLimits(1 << 20)
	small := limits
	small.JSON = 200
	tests := []struct {
		name    string
		archive []byte
		limits  ArchiveLimits
		want    string
	}{
		{name: "a climbing path", archive: repacked(t, whole, nil, zipped{name: "../../linkwy.key", content: "x"}), want: "climbs out"},
		{name: "a climb inside a theme", archive: repacked(t, whole, nil, zipped{name: "themes/Dusk/../../../linkwy.key", content: "x"}), want: "climbs out"},
		{name: "an absolute path", archive: repacked(t, whole, nil, zipped{name: "/etc/passwd", content: "x"}), want: "no plain path"},
		{name: "a backslash for a slash", archive: repacked(t, whole, nil, zipped{name: `themes\Dusk\x.css`, content: "x"}), want: "no plain path"},
		{name: "a link", archive: repacked(t, whole, nil, zipped{name: "themes/Dusk/paper.png", content: "/data/linkwy.key", mode: fs.ModeSymlink | 0o777}), want: "a link or a device"},
		{name: "a device", archive: repacked(t, whole, nil, zipped{name: "snippets/a.css", content: "x", mode: fs.ModeDevice | 0o666}), want: "a link or a device"},
		{name: "a file an archive does not carry", archive: repacked(t, whole, nil, zipped{name: "linkwy.db", content: "x"}), want: "nothing an archive carries"},
		{name: "a folder an archive does not carry", archive: repacked(t, whole, nil, zipped{name: "users/7/themes/Dusk/theme.css", content: "x"}), want: "nothing an archive carries"},
		{name: "a theme's file by a hidden name", archive: repacked(t, whole, nil, zipped{name: "themes/Dusk/.htaccess", content: "x"}), want: "no file of a theme"},
		{name: "a snippet that is no stylesheet", archive: repacked(t, whole, nil, zipped{name: "snippets/run.js", content: "x"}), want: "no snippet"},
		{name: "two entries of one name", archive: repacked(t, whole, nil, zipped{name: "LINKS.json", content: "[]"}), want: "two entries"},
		{name: "a bomb: a megabyte from a few bytes", archive: repacked(t, whole, nil, zipped{name: "themes/Dusk/big.css", content: strings.Repeat("a", 1<<20)}), want: "the archive may hold"},
		{name: "a file past its kind's size", archive: repacked(t, whole, nil, zipped{name: "themes/Dusk/big.css", content: strings.Repeat("a", 6<<20)}), want: "kind may"},
		{name: "a JSON file past its limit", archive: whole, limits: small, want: "kind may"},
		{name: "a note past a note's size", archive: repacked(t, whole, replace(note, strings.Repeat("a", archiveNote+1))), want: "more than its kind may"},
		{name: "a note past 50,000 characters", archive: repacked(t, whole, replace(note, strings.Repeat("a", domain.NoteContentMax+1))), want: "the note"},
		{name: "a field its shape lacks", archive: repacked(t, whole, edit("links.json", `"edited":true`, `"edited":true,"is_admin":true`)), want: "not what its kind's file holds"},
		{name: "something after its value", archive: repacked(t, whole, edit("tags.json", `]`, `] []`)), want: "after its value"},
		{name: "a newer format", archive: repacked(t, whole, edit("manifest.json", `"format":2`, `"format":3`)), want: "newer Linkwy"},
		{name: "a newer format with fields this reader does not know", archive: repacked(t, whole, replace("manifest.json", `{"format":7,"sealed":true}`)), want: "newer Linkwy"},
		{name: "no format", archive: repacked(t, whole, replace("manifest.json", `{}`)), want: "names no format"},
		{name: "no manifest", archive: repacked(t, whole, rename("manifest.json", "")), want: "no manifest"},
		{name: "a kind's file missing", archive: repacked(t, whole, rename("pins.json", "")), want: "has no pins.json"},
		{name: "a note with no file", archive: repacked(t, whole, rename(note, "")), want: "has no file"},
		{name: "a file with no note", archive: repacked(t, whole, nil, zipped{name: "notes/00000000-0000-0000-0000-0000000000ff.md", content: "x"}), want: "does not name"},
		{name: "a note's file by another name", archive: repacked(t, whole, nil, zipped{name: "notes/Questions.md", content: "x"}), want: "no note's file"},
		{name: "counts that are not the manifest's", archive: repacked(t, whole, replace("pins.json", `[]`)), want: "manifest counts"},
		{name: "a reference to a missing UUID", archive: repacked(t, whole, edit("rules.json", `"target":"00000000-0000-0000-0000-000000000001"`, `"target":"00000000-0000-0000-0000-0000000000aa"`)), want: "does not hold"},
		{name: "an icon of no kind of picture", archive: repacked(t, whole, rename("site-icons/go.dev.png", "site-icons/go.dev.svg")), want: "not one an archive carries"},
		{name: "not a zip", archive: []byte("not a zip at all"), want: "cannot be read"},
		{name: "past the packed size", archive: whole, limits: ArchiveLimits{Packed: int64(len(whole)) - 1}, want: "the most is"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			use := tt.limits
			if use.Packed == 0 {
				use = limits
			}
			if use.Packed < int64(len(tt.archive)) && tt.want != "the most is" {
				use.Packed = int64(len(tt.archive))
			}
			archive, err := ReadArchive(bytes.NewReader(tt.archive), int64(len(tt.archive)), use)
			require.Error(t, err)
			assert.Nil(t, archive)
			require.ErrorContains(t, err, tt.want)
			if strings.Contains(tt.want, "newer") {
				require.ErrorIs(t, err, ErrArchiveNewer)
			} else {
				require.ErrorIs(t, err, domain.ErrArchive)
			}
		})
	}
}

// An entry that declares a small size and unpacks to more is counted as it is read, not as it says.
func TestReadArchive_CountsWhatAnEntryUnpacksTo(t *testing.T) {
	whole := packed(t, smallArchive())
	limits := NewArchiveLimits(1 << 20)
	limits.Unpacked = 4 << 10
	_, err := ReadArchive(bytes.NewReader(whole), int64(len(whole)), limits)
	require.NoError(t, err, "the archive fits its budget")
	grown := repacked(t, whole, nil, zipped{name: "themes/Dusk/paper.css", content: strings.Repeat("a", 5<<10)})
	_, err = ReadArchive(bytes.NewReader(grown), int64(len(grown)), limits)
	require.ErrorIs(t, err, domain.ErrArchive, "a file that takes the archive past what may be unpacked")
}

func TestReadArchive_PageCopiesAndFormatOne(t *testing.T) {
	archive := smallArchive()
	archive.Links[0].Content = "# Page\r\n\nZażółć gęślą jaźń.  \n\tExact bytes.\n"
	whole := packed(t, archive)
	read, err := ReadArchive(bytes.NewReader(whole), int64(len(whole)), NewArchiveLimits(1<<20))
	require.NoError(t, err)
	require.Equal(t, archive.Links[0].Content, read.Links[0].Content)
	page := domain.ArchivePagesDir + archive.Links[0].UUID.String() + domain.ArchiveNoteEnding
	cases := []struct {
		name  string
		extra zipped
	}{
		{"orphan", zipped{name: "pages/00000000-0000-0000-0000-0000000000ff.md", content: "orphan"}},
		{"climbing", zipped{name: "pages/../outside.md", content: "escape"}},
		{"duplicate", zipped{name: page, content: "again"}},
		{"over byte limit", zipped{name: "pages/00000000-0000-0000-0000-0000000000ff.md", content: strings.Repeat("ż", domain.LinkCopyMax/2+1)}},
		{"invalid UTF-8", zipped{name: "pages/00000000-0000-0000-0000-0000000000ff.md", content: "\xff"}},
		{"bad name", zipped{name: "pages/article.md", content: "text"}},
		{"symbolic link", zipped{name: "pages/00000000-0000-0000-0000-0000000000ff.md", content: "target", mode: fs.ModeSymlink | 0600}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bad := repacked(t, whole, nil, tc.extra)
			_, err := ReadArchive(bytes.NewReader(bad), int64(len(bad)), NewArchiveLimits(1<<20))
			require.ErrorIs(t, err, domain.ErrArchive)
		})
	}
	old := repacked(t, whole, func(name string, content []byte) (string, []byte, bool) {
		if name == page {
			return name, content, false
		}
		if name == domain.ArchiveManifestFile {
			content = bytes.Replace(content, []byte(`"format":2`), []byte(`"format":1`), 1)
		}
		return name, content, true
	})
	read, err = ReadArchive(bytes.NewReader(old), int64(len(old)), NewArchiveLimits(1<<20))
	require.NoError(t, err)
	assert.Equal(t, 1, read.Manifest.Format)
	assert.Empty(t, read.Settings.Appearance.NoteWidth)
	assert.Empty(t, read.Settings.Appearance.NoteSpacing)
	assert.Empty(t, read.Settings.Appearance.NoteHeadings)
	assert.Empty(t, read.Settings.Appearance.NoteCode)
	assert.Empty(t, read.Links[0].Content)
	bad := repacked(t, old, nil, zipped{name: page, content: "not in format 1"})
	_, err = ReadArchive(bytes.NewReader(bad), int64(len(bad)), NewArchiveLimits(1<<20))
	require.ErrorIs(t, err, domain.ErrArchive)
}
