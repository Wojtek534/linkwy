package domain

import (
	"slices"
	"strings"
	"unicode"

	"github.com/google/uuid"
)

// SearchKind is the kind of object a row of the full-text index stands for.
type SearchKind string

// The kinds of object the full-text index holds.
const (
	SearchKindDocument SearchKind = "document"
	SearchKindCatalog  SearchKind = "catalog"
	SearchKindWorkpod  SearchKind = "workpod"
)

// SearchKinds lists every SearchKind.
var SearchKinds = []SearchKind{
	SearchKindDocument,
	SearchKindCatalog,
	SearchKindWorkpod,
}

// IsValid reports whether k is one of the SearchKinds.
func (k SearchKind) IsValid() bool {
	return slices.Contains(SearchKinds, k)
}

// Values returns every SearchKind as a plain string, which is how a schema's column lists them.
func (SearchKind) Values() []string {
	return Values(SearchKinds)
}

// searchRowSpan is the room every object's number takes in the index's row numbers: one row for each kind,
// with one to spare. The migration's triggers write the same figure.
const searchRowSpan = 4

// SearchRowID returns the row of the full-text index that stands for the object of the given kind and number:
// the three kinds share one index, so each takes its own row beside an object's number. It returns 0 for a kind
// the index does not hold.
func SearchRowID(kind SearchKind, id int) int64 {
	offset := slices.Index(SearchKinds, kind) + 1
	if offset == 0 {
		return 0
	}
	return int64(id)*searchRowSpan + int64(offset)
}

// SearchResult is a live indexed object, with its display facts and weighted full-text rank.
type SearchResult struct {
	Kind         SearchKind
	ID           int
	UUID         uuid.UUID
	DocumentType DocumentType
	Title        string
	Domain       string
	Color        Color
	Rank         float64
}

// SearchContains compares literal text using Unicode simple folding. It preserves one rune per input rune,
// including the sigma and compatibility-letter equivalences needed on either side of the trigram boundary.
func SearchContains(text, term string) bool {
	return strings.Contains(searchFold(text), searchFold(term))
}

func searchFold(text string) string {
	return strings.Map(func(r rune) rune {
		// ASCII's least member is uppercase, including classes with Kelvin sign or long s.
		if r < 128 {
			if r >= 'a' && r <= 'z' {
				return r - ('a' - 'A')
			}
			return r
		}
		least := r
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			least = min(least, next)
		}
		return least
	}, text)
}
