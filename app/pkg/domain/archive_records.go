package domain

import (
	"time"

	"github.com/google/uuid"
)

// ArchiveFormat is the number of the archive's format this program writes. A format once released is read
// by every later Linkwy: a change that an older reader could not follow takes the next number.
const ArchiveFormat = 2

// ArchiveManifest is the archive's first file: what wrote it, when, and how much it holds.
type ArchiveManifest struct {
	// Format is the number of the format the archive is written in.
	Format int `json:"format"`
	// AppVersion is the version of the program that wrote it.
	AppVersion string `json:"app_version"`
	// Edition is the edition that wrote it.
	Edition Edition `json:"edition"`
	// WrittenAt is when it was written.
	WrittenAt time.Time `json:"written_at"`
	// Counts is how many of each kind it holds.
	Counts ArchiveCounts `json:"counts"`
}

// ArchiveCounts is how many objects of each kind an archive holds, the Trash's among them.
type ArchiveCounts struct {
	Links      int `json:"links"`
	Notes      int `json:"notes"`
	Catalogs   int `json:"catalogs"`
	Tags       int `json:"tags"`
	Rules      int `json:"rules"`
	Workpods   int `json:"workpods"`
	Workspaces int `json:"workspaces"`
	Pins       int `json:"pins"`
	SiteIcons  int `json:"site_icons"`
	Themes     int `json:"themes"`
	Snippets   int `json:"snippets"`
	IconPacks  int `json:"icon_packs"`
}

// ArchivePlace is one place an object stands in — a catalog, a tag — and its position there.
type ArchivePlace struct {
	UUID  uuid.UUID `json:"uuid"`
	Order int       `json:"order"`
}

// ArchiveLink is a link: its address and words, its state and dates, and the catalogs and tags it is in.
type ArchiveLink struct {
	// Content is the page copy, stored separately as pages/{uuid}.md in format 2.
	Content     string         `json:"-"`
	UUID        uuid.UUID      `json:"uuid"`
	URL         string         `json:"url"`
	Title       string         `json:"title"`
	Heading     string         `json:"heading"`
	Description string         `json:"description"`
	State       DocumentState  `json:"state"`
	Source      DocumentSource `json:"source"`
	// Edited says its user wrote its words, which a later fetch leaves alone.
	Edited     bool           `json:"edited"`
	Order      int            `json:"order"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	LastUsedAt *time.Time     `json:"last_used_at,omitempty"`
	DeletedAt  *time.Time     `json:"deleted_at,omitempty"`
	Catalogs   []ArchivePlace `json:"catalogs"`
	Tags       []ArchivePlace `json:"tags"`
}

// ArchiveNote is a note; its Markdown stands in a file of its own, notes/{uuid}.md.
type ArchiveNote struct {
	UUID      uuid.UUID      `json:"uuid"`
	Title     string         `json:"title"`
	State     DocumentState  `json:"state"`
	Source    DocumentSource `json:"source"`
	Order     int            `json:"order"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt *time.Time     `json:"deleted_at,omitempty"`
	Catalogs  []ArchivePlace `json:"catalogs"`
	Tags      []ArchivePlace `json:"tags"`
	// Content is the note's Markdown, as stored.
	Content string `json:"-"`
}

// ArchiveCatalog is a catalog, under its parent's UUID where it has one.
type ArchiveCatalog struct {
	UUID      uuid.UUID      `json:"uuid"`
	Parent    *uuid.UUID     `json:"parent,omitempty"`
	Name      string         `json:"name"`
	Color     Color          `json:"color"`
	Icon      string         `json:"icon"`
	Order     int            `json:"order"`
	State     CatalogState   `json:"state"`
	Source    CatalogSource  `json:"source"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt *time.Time     `json:"deleted_at,omitempty"`
	Tags      []ArchivePlace `json:"tags"`
}

// ArchiveTag is a tag.
type ArchiveTag struct {
	UUID        uuid.UUID `json:"uuid"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Color       Color     `json:"color"`
	Icon        string    `json:"icon"`
	Order       int       `json:"order"`
	Source      TagSource `json:"source"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ArchiveRule is a rule, with the catalog or the tag it files into.
type ArchiveRule struct {
	UUID      uuid.UUID     `json:"uuid"`
	Type      RuleType      `json:"type"`
	Target    uuid.UUID     `json:"target"`
	MatchType RuleMatchType `json:"match_type"`
	Pattern   string        `json:"pattern"`
	Active    bool          `json:"active"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// ArchiveHeader is a header among a workpod's lines.
type ArchiveHeader struct {
	UUID        uuid.UUID `json:"uuid"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ArchiveLine is one line of a workpod: a link or a note, by its UUID, or a header.
type ArchiveLine struct {
	Document *uuid.UUID     `json:"document,omitempty"`
	Header   *ArchiveHeader `json:"header,omitempty"`
}

// ArchiveWorkpod is a workpod with its lines in their order.
type ArchiveWorkpod struct {
	UUID      uuid.UUID     `json:"uuid"`
	Name      string        `json:"name"`
	Color     Color         `json:"color"`
	Icon      string        `json:"icon"`
	State     WorkpodState  `json:"state"`
	Source    WorkpodSource `json:"source"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
	// ChangedAt is the last time a line was added, moved or taken out.
	ChangedAt *time.Time     `json:"changed_at,omitempty"`
	DeletedAt *time.Time     `json:"deleted_at,omitempty"`
	Tags      []ArchivePlace `json:"tags"`
	Lines     []ArchiveLine  `json:"lines"`
}

// ArchiveCard is a workpod on a workspace's board.
type ArchiveCard struct {
	Workpod uuid.UUID            `json:"workpod"`
	Size    WorkpodSize          `json:"size"`
	Limit   WorkpodDocumentLimit `json:"limit"`
	Color   Color                `json:"color"`
	Order   int                  `json:"order"`
}

// ArchiveWorkspace is a workspace with its cards.
type ArchiveWorkspace struct {
	UUID      uuid.UUID       `json:"uuid"`
	Name      string          `json:"name"`
	Color     Color           `json:"color"`
	Icon      string          `json:"icon"`
	Order     int             `json:"order"`
	State     WorkspaceState  `json:"state"`
	Source    WorkspaceSource `json:"source"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	DeletedAt *time.Time      `json:"deleted_at,omitempty"`
	Cards     []ArchiveCard   `json:"cards"`
}

// ArchivePin is a pin, by the kind and the UUID of what it pins.
type ArchivePin struct {
	UUID      uuid.UUID `json:"uuid"`
	Type      PinType   `json:"type"`
	Target    PinTarget `json:"target"`
	Object    uuid.UUID `json:"object"`
	CreatedAt time.Time `json:"created_at"`
}

// ArchiveDashboardGroup is one group of the Dashboard, by the kind it pins, and whether it shows. The
// groups stand in an archive in their order.
type ArchiveDashboardGroup struct {
	Kind    PinType `json:"kind"`
	Visible bool    `json:"visible"`
}

// ArchiveAppearance is the appearance's choices: the mode, the theme, the quick settings, the snippets
// switched on in their order, and the icon pack.
type ArchiveAppearance struct {
	Mode          AppearanceMode `json:"mode"`
	Theme         string         `json:"theme"`
	AccentColor   string         `json:"accent_color"`
	FontInterface string         `json:"font_interface"`
	FontText      string         `json:"font_text"`
	FontMonospace string         `json:"font_monospace"`
	FontSize      int            `json:"font_size"`
	Snippets      []string       `json:"snippets"`
	IconPack      string         `json:"icon_pack"`
	NoteWidth     NoteWidth      `json:"note_width"`
	NoteSpacing   NoteSpacing    `json:"note_spacing"`
	NoteHeadings  NoteHeadings   `json:"note_headings"`
	NoteCode      NoteCode       `json:"note_code"`
}

// ArchiveServices is the two services' switches. No key is ever part of an archive.
type ArchiveServices struct {
	UseIconService bool `json:"use_icon_service"`
	CheckUpdates   bool `json:"check_updates"`
}

// ArchiveSettings is what an account chose that is no object: nothing of it is a secret or a path of one
// computer.
type ArchiveSettings struct {
	Dashboard  []ArchiveDashboardGroup `json:"dashboard"`
	Appearance ArchiveAppearance       `json:"appearance"`
	Services   ArchiveServices         `json:"services"`
}

// ArchiveFile is one file an archive carries as it is: a snippet, or a file of a theme or an icon pack.
type ArchiveFile struct {
	Name string
	Data []byte
}

// ArchiveFolder is a theme or an icon pack: its folder's name and its files.
type ArchiveFolder struct {
	Name  string
	Files []ArchiveFile
}

// ArchiveIcon is a site's icon: the site, the ending of the kind of picture it is, and its bytes.
type ArchiveIcon struct {
	Site      string
	Extension string
	Data      []byte
	// ContentType is the kind of picture the bytes are, as whoever read them found it; an archive's file
	// carries the ending alone.
	ContentType string
}

// ArchiveImport is what an import of an archive is told beside the archive itself.
type ArchiveImport struct {
	// Replace empties the account's library first, inside the import's transaction: the restore.
	Replace bool
	// Trusted says, by its address, which links stand on a trusted site: worked out again, never read
	// from the archive.
	Trusted map[string]bool
	// Reported names the links the account's Safe Browsing check reports, which are left out.
	Reported map[uuid.UUID]bool
	// Icons are the sites' icons to keep where a site has none: the archive's, each checked to be the
	// picture its ending says. A server is given none.
	Icons []ArchiveIcon
}

// ArchiveImported is what an import of an archive wrote.
type ArchiveImported struct {
	// Counts is how many of each kind were written.
	Counts ArchiveCounts
	// Fetch names the links whose page is still to be fetched: those the archive holds no title of.
	Fetch []uuid.UUID
	// Sites are the sites of the links written that have no icon yet.
	Sites []string
	// Renamed counts the objects that took a new UUID, another object holding theirs.
	Renamed int
}

// Archive is everything a Linkwy archive holds: an account's whole library, live and in the Trash, what
// the account chose, and the files of its look. It is the export, the import and the daily backup.
type Archive struct {
	Manifest   ArchiveManifest
	Links      []ArchiveLink
	Notes      []ArchiveNote
	Catalogs   []ArchiveCatalog
	Tags       []ArchiveTag
	Rules      []ArchiveRule
	Workpods   []ArchiveWorkpod
	Workspaces []ArchiveWorkspace
	Pins       []ArchivePin
	Settings   ArchiveSettings
	SiteIcons  []ArchiveIcon
	Themes     []ArchiveFolder
	Snippets   []ArchiveFile
	IconPacks  []ArchiveFolder
}

// Counts returns how many of each kind the archive holds.
func (a *Archive) Counts() ArchiveCounts {
	return ArchiveCounts{
		Links: len(a.Links), Notes: len(a.Notes), Catalogs: len(a.Catalogs), Tags: len(a.Tags), Rules: len(a.Rules),
		Workpods: len(a.Workpods), Workspaces: len(a.Workspaces), Pins: len(a.Pins), SiteIcons: len(a.SiteIcons),
		Themes: len(a.Themes), Snippets: len(a.Snippets), IconPacks: len(a.IconPacks),
	}
}
