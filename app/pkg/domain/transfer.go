package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode"
)

// ImportMaxItems bounds the number of records in one imported file.
const ImportMaxItems = 10000

// ImportKind names a portable content format.
type ImportKind string

// The kinds understood by the content importer.
const (
	ImportLinks    ImportKind = "links"
	ImportNotes    ImportKind = "notes"
	ImportCatalogs ImportKind = "catalogs"
	ImportWorkpod  ImportKind = "workpod"
)

// TransferDocument is a portable link, Markdown note or workpod header.
type TransferDocument struct {
	// NoteID identifies repeated copies of one note within this file, never a stored UUID.
	NoteID      string       `json:"note_id,omitempty" yaml:"-"`
	Type        DocumentType `json:"type,omitempty"`
	URL         string       `json:"url,omitempty"`
	Domain      string       `json:"domain,omitempty"`
	Title       string       `json:"title" yaml:"title"`
	Description string       `json:"description,omitempty"`
	Content     string       `json:"content,omitempty"`
	CreatedAt   time.Time    `json:"created_at" yaml:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at" yaml:"updated_at"`
	Tags        []string     `json:"tags,omitempty" yaml:"tags"`
	Order       int          `json:"order,omitempty"`
	CatalogPath []string     `json:"-" yaml:"-"`
	Refusal     string       `json:"-" yaml:"-"`
	Truncated   int          `json:"-" yaml:"-"`
}

// LinksFile is Linkwy's links JSON format.
type LinksFile struct {
	ExportedAt time.Time          `json:"exported_at"`
	Total      int                `json:"total"`
	Links      []TransferDocument `json:"links"`
}

// NotesFile is Linkwy's Markdown notes JSON format.
type NotesFile struct {
	ExportedAt time.Time          `json:"exported_at"`
	Total      int                `json:"total"`
	Notes      []TransferDocument `json:"notes"`
}

// TransferRule is a catalog's portable filing rule.
type TransferRule struct {
	MatchType    RuleMatchType `json:"match_type"`
	MatchPattern string        `json:"match_pattern"`
	IsActive     bool          `json:"is_active"`
}

// TransferCatalog is a portable catalog tree, with its memberships.
type TransferCatalog struct {
	Truncated   int                `json:"-"`
	Name        string             `json:"name"`
	Color       Color              `json:"color"`
	Icon        string             `json:"icon"`
	Level       int                `json:"level"`
	Tags        []string           `json:"tags"`
	Rules       []TransferRule     `json:"rules"`
	Documents   []TransferDocument `json:"documents"`
	Subcatalogs []TransferCatalog  `json:"subcatalogs"`
}

// CatalogsFile is Linkwy's catalogs JSON format.
type CatalogsFile struct {
	ExportedAt time.Time         `json:"exported_at"`
	Version    string            `json:"version"`
	Total      int               `json:"total"`
	Catalogs   []TransferCatalog `json:"catalogs"`
}

// WorkpodFile is one workpod with its lines in order.
type WorkpodFile struct {
	Truncated  int                `json:"-"`
	Name       string             `json:"name"`
	Color      Color              `json:"color"`
	Icon       string             `json:"icon"`
	ExportedAt time.Time          `json:"exported_at"`
	Documents  []TransferDocument `json:"documents"`
}

// ImportFile is a fully read file; preview and confirmation use the same normalized records.
type ImportFile struct {
	CatalogPaths [][]string
	Kind         ImportKind
	Documents    []TransferDocument
	Catalogs     []TransferCatalog
	Workpod      *WorkpodFile
}

// ImportRow describes a previewed record and why it will be kept or refused.
type ImportRow struct{ Title, Status, Reason string }

// ImportPlan counts the changes a preview would make, without writing them.
type ImportPlan struct {
	RowCount                                                                  int
	Kind                                                                      ImportKind
	New, Existing, Refused, Truncated, Catalogs, Tags, Rules, Notes, Workpods int
	Rows                                                                      []ImportRow
}

// ImportResult is the committed import's counts and whether its optional security check failed.
type ImportResult struct {
	ImportPlan
	Unchecked bool
}

// CSVCell escapes formula starts and doubles leading apostrophes for a marked Linkwy CSV.
func CSVCell(text string) string {
	if text != "" && strings.ContainsRune("'=+-@\t\r", rune(text[0])) {
		return "'" + text
	}
	return text
}

// NoteFileName returns an ASCII portable file name unique within taken, ignoring case.
func NoteFileName(title string, taken map[string]bool) string {
	var b strings.Builder
	for _, r := range title {
		if r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune(" _-", r)) {
			b.WriteRune(r)
		}
		if b.Len() >= 80 {
			break
		}
	}
	base := strings.Trim(b.String(), " .")
	if base == "" {
		base = "Note"
	}
	// A prefix keeps Windows device names and leading punctuation out of the archive.
	base = "note-" + base
	name := base + ".md"
	for i := 2; taken[strings.ToLower(name)]; i++ {
		name = fmt.Sprintf("%s-%d.md", base, i)
	}
	taken[strings.ToLower(name)] = true
	return name
}
