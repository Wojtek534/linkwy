package repository

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// SearchRepository reads the existing trigram index; the migration's triggers own its contents.
type SearchRepository struct{ orm *ent.Client }

// NewSearchRepository returns a search store on the same connection pool as the object stores.
func NewSearchRepository(orm *ent.Client) *SearchRepository { return &SearchRepository{orm: orm} }

// searchPhrase makes the entire input a literal FTS phrase. Quotes are doubled inside a phrase, so *, NEAR,
// column names and boolean operators never become syntax. Values reach SQL only as bound parameters.
func searchPhrase(text string) string { return `"` + strings.ReplaceAll(text, `"`, `""`) + `"` }

// searchText is shared by the palette and source lists, including their length and whitespace rules.
func searchText(text string) string { return strings.TrimSpace(domain.Clip(text, 500)) }

// Search returns up to limit matches per display group, ranked with names before body matches. Kinds name
// indexed object types; documents produce separate link and note groups. The result remains globally ranked.
func (r *SearchRepository) Search(ctx context.Context, userID int, text string, kinds []domain.SearchKind, limit int) ([]domain.SearchResult, error) {
	text = searchText(text)
	if text == "" {
		return nil, nil
	}
	for _, kind := range kinds {
		if !kind.IsValid() {
			return nil, domain.NewValidationError("Unknown search kind.")
		}
	}
	limit = min(max(limit, 1), 50)
	var results []domain.SearchResult
	for _, kind := range domain.SearchKinds {
		if len(kinds) > 0 && !slices.Contains(kinds, kind) {
			continue
		}
		types := []domain.DocumentType{""}
		if kind == domain.SearchKindDocument {
			types = []domain.DocumentType{domain.DocumentTypeLink, domain.DocumentTypeNote}
		}
		for _, typ := range types {
			found, err := r.group(ctx, userID, text, kind, typ, limit)
			if err != nil {
				return nil, err
			}
			results = append(results, found...)
		}
	}
	sortSearchResults(results, text)
	return results, nil
}

// Both statements are fixed SQL. The title predicate keeps punctuation literal, including % and _.
const searchObjects = `SELECT search.rowid, search.kind, search.object_id,
 COALESCE(d.uuid,c.uuid,w.uuid), COALESCE(d.document_type,''), COALESCE(search.title,''),
 COALESCE(d.domain,''), COALESCE(c.color,w.color,''), %s
 FROM search
 LEFT JOIN documents d ON search.kind='document' AND d.id=search.object_id AND d.user_id=search.user_id AND d.document_state<>'deleted'
 LEFT JOIN catalogs c ON search.kind='catalog' AND c.id=search.object_id AND c.user_id=search.user_id AND c.catalog_state='active'
 LEFT JOIN workpods w ON search.kind='workpod' AND w.id=search.object_id AND w.user_id=search.user_id AND w.workpod_state='active'
 WHERE search.user_id=? AND search.kind=? AND (?='' OR d.document_type=?)
 AND COALESCE(d.uuid,c.uuid,w.uuid) IS NOT NULL AND %s
 ORDER BY CASE WHEN linkwy_contains_fold(search.title,?)>0 THEN 0 ELSE 1 END, 9, search.rowid LIMIT ?`

// A document hit needs only its posting rowid and rank from FTS. Read its owned
// display fields from documents, avoiding the stored article text on each match.
const searchDocumentHits = `SELECT search.rowid, 'document', d.id, d.uuid,
 d.document_type, COALESCE(d.title,''), COALESCE(d.domain,''), '', bm25(search,10.0,2.0,1.0,1.0,4.0,1.0)
 FROM search CROSS JOIN documents d
 WHERE search MATCH ? AND search.rowid % ? = ? AND d.id = search.rowid / ?
 AND d.user_id=? AND d.document_state<>'deleted' AND d.document_type=?
 ORDER BY CASE WHEN linkwy_contains_fold(d.title,?)>0 THEN 0 ELSE 1 END, 9, search.rowid LIMIT ?`

// Name candidates come from the owned source table, ordered by its primary key. Scanning the virtual
// index and sorting joined rows would visit every matching title even when only eight are requested.
const searchDocumentNames = `SELECT id*?+?, ?, id, uuid, document_type, COALESCE(title,''), COALESCE(domain,''), '', 0.0
 FROM documents WHERE user_id=? AND document_state<>'deleted' AND document_type=?
 AND linkwy_contains_fold(title,?)>0 ORDER BY id LIMIT ?`

const searchCatalogNames = `SELECT id*?+?, ?, id, uuid, '', name, '', COALESCE(color,''), 0.0
 FROM catalogs WHERE user_id=? AND catalog_state='active'
 AND linkwy_contains_fold(name,?)>0 ORDER BY id LIMIT ?`

const searchWorkpodNames = `SELECT id*?+?, ?, id, uuid, '', name, '', COALESCE(color,''), 0.0
 FROM workpods WHERE user_id=? AND workpod_state='active'
 AND linkwy_contains_fold(name,?)>0 ORDER BY id LIMIT ?`

func searchNameQuery(userID int, text string, kind domain.SearchKind, typ domain.DocumentType, limit int) (string, []any) {
	offset := domain.SearchRowID(kind, 0)
	span := domain.SearchRowID(kind, 1) - offset
	args := []any{span, offset, kind, userID}
	query := searchWorkpodNames
	switch kind {
	case domain.SearchKindDocument:
		query = searchDocumentNames
		args = append(args, typ)
	case domain.SearchKindCatalog:
		query = searchCatalogNames
	}
	return query, append(args, text, limit)
}

func (r *SearchRepository) groupMatches(ctx context.Context, userID int, text string, kind domain.SearchKind, typ domain.DocumentType, limit int, fullText bool) ([]domain.SearchResult, error) {
	// Only fixed statements and constant fragments choose SQL; every input is a bound parameter.
	query := fmt.Sprintf(searchObjects, "bm25(search,10.0,2.0,1.0,1.0,4.0,1.0)", "search MATCH ?")
	term := searchPhrase(text)
	args := []any{userID, kind, typ, typ, term, text, limit}
	if !fullText {
		query, args = searchNameQuery(userID, text, kind, typ, limit)
	} else if kind == domain.SearchKindDocument {
		offset := domain.SearchRowID(kind, 0)
		span := domain.SearchRowID(kind, 1) - offset
		query, args = searchDocumentHits, []any{term, span, offset, span, userID, typ, text, limit}
	}
	rows, err := r.orm.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("searching user %d: %w", userID, err)
	}
	defer rows.Close()
	var results []domain.SearchResult
	for rows.Next() {
		var result domain.SearchResult
		var rowID int64
		if err := rows.Scan(&rowID, &result.Kind, &result.ID, &result.UUID, &result.DocumentType, &result.Title, &result.Domain, &result.Color, &result.Rank); err != nil {
			return nil, fmt.Errorf("reading search result: %w", err)
		}
		if rowID != domain.SearchRowID(result.Kind, result.ID) {
			return nil, fmt.Errorf("invalid search row %d", rowID)
		}
		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading search results: %w", err)
	}
	return results, nil
}

// group supplements the index with the same folded title predicate used for short queries. Unicode case
// pairs newer than the index's tables must remain candidates. Merge before limiting so title hits win over
// indexed body hits, and retain the weighted rank for anything the index already found.
func (r *SearchRepository) group(ctx context.Context, userID int, text string, kind domain.SearchKind, typ domain.DocumentType, limit int) ([]domain.SearchResult, error) {
	fullText := utf8.RuneCountInString(text) >= 3
	names, err := r.groupMatches(ctx, userID, text, kind, typ, limit, false)
	if err != nil || !fullText {
		return names, err
	}
	// Catalog and workpod index rows contain only names. With no owned name candidate they cannot add
	// a body hit, so do not scan a broad document posting list for these empty groups.
	if kind != domain.SearchKindDocument && len(names) == 0 {
		return nil, nil
	}
	hits, err := r.groupMatches(ctx, userID, text, kind, typ, limit, true)
	if err != nil {
		return nil, err
	}
	seen := make(map[int]bool, len(hits))
	for _, hit := range hits {
		seen[hit.ID] = true
	}
	for _, name := range names {
		if !seen[name.ID] {
			hits = append(hits, name)
		}
	}
	sortSearchResults(hits, text)
	return hits[:min(limit, len(hits))], nil
}

func sortSearchResults(results []domain.SearchResult, text string) {
	sort.SliceStable(results, func(i, j int) bool {
		left := domain.SearchContains(results[i].Title, text)
		right := domain.SearchContains(results[j].Title, text)
		if left != right {
			return left
		}
		return results[i].Rank < results[j].Rank
	})
}
