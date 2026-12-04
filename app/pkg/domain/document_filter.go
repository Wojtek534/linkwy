package domain

import "slices"

// DocumentPageSize is how many links and notes one page of a list holds.
const DocumentPageSize = 50

// DocumentSort is the order a list of links and notes stands in.
type DocumentSort string

// The orders a list can stand in; the first is the one a list opens in.
const (
	DocumentSortNewest   DocumentSort = "newest"
	DocumentSortOldest   DocumentSort = "oldest"
	DocumentSortNameAsc  DocumentSort = "name"
	DocumentSortNameDesc DocumentSort = "name-desc"
	DocumentSortSiteAsc  DocumentSort = "site"
	DocumentSortSiteDesc DocumentSort = "site-desc"
	DocumentSortUsed     DocumentSort = "used"
)

// DocumentSorts lists every DocumentSort, in the order a list offers them.
var DocumentSorts = []DocumentSort{
	DocumentSortNewest,
	DocumentSortOldest,
	DocumentSortNameAsc,
	DocumentSortNameDesc,
	DocumentSortSiteAsc,
	DocumentSortSiteDesc,
	DocumentSortUsed,
}

// IsValid reports whether s is one of the DocumentSorts.
func (s DocumentSort) IsValid() bool {
	return slices.Contains(DocumentSorts, s)
}

// Label returns the words a list names the order by.
func (s DocumentSort) Label() string {
	switch s {
	case DocumentSortOldest:
		return "Oldest first"
	case DocumentSortNameAsc:
		return "Name (A-Z)"
	case DocumentSortNameDesc:
		return "Name (Z-A)"
	case DocumentSortSiteAsc:
		return "Site (A-Z)"
	case DocumentSortSiteDesc:
		return "Site (Z-A)"
	case DocumentSortUsed:
		return "Recently used"
	case DocumentSortNewest:
		return "Newest first"
	default:
		return "Newest first"
	}
}

// DocumentFilter says which of a user's links and notes a list holds, in which order, and which page of them.
// Its zero value is All items: every link and note, newest first, from the first.
type DocumentFilter struct {
	// Text narrows this source with literal full-text matching; under three characters searches names.
	Text string
	// Type narrows the list to links or to notes; empty holds both.
	Type DocumentType
	// Unsorted keeps what stands in no catalog, and WithoutTags what carries no tag.
	Unsorted    bool
	WithoutTags bool
	// CatalogID and TagID keep what stands in that catalog or carries that tag; zero names none.
	CatalogID int
	TagID     int
	Sort      DocumentSort
	// Page counts from one; anything less is the first.
	Page int
}

// DocumentCounts is how many links and how many notes a list holds, whatever type it is narrowed to.
type DocumentCounts struct {
	Links int
	Notes int
}

// Total returns the links and the notes together.
func (c DocumentCounts) Total() int {
	return c.Links + c.Notes
}
