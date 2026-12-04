package adapter

import (
	"context"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// SearchRepository searches the user's live objects. Limit applies to each palette group: links, notes,
// catalogs and workpods. Empty kinds searches all indexed kinds; empty text returns no results.
type SearchRepository interface {
	Search(context.Context, int, string, []domain.SearchKind, int) ([]domain.SearchResult, error)
}
