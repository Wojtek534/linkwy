package repository

import (
	"context"
	"fmt"
	"time"
	"unicode/utf8"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/catalog"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/ent/documenttocatalog"
	"github.com/wojtek534/linkwy/app/ent/documenttotag"
	"github.com/wojtek534/linkwy/app/ent/predicate"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// DocumentRepository reads and writes links and notes through Ent, each for its own user alone.
type DocumentRepository struct {
	orm *ent.Client
	now func() time.Time
}

// NewDocumentRepository returns a DocumentRepository on the given client.
func NewDocumentRepository(orm *ent.Client) *DocumentRepository {
	return &DocumentRepository{orm: orm, now: func() time.Time { return time.Now().UTC() }}
}

// CreateLink checks params and saves a link in the state that waits for its page. The check for an address its
// user already has and the write stand in one transaction, so two saves at once make one link; the second
// fails with domain.ErrLinkExists.
func (r *DocumentRepository) CreateLink(ctx context.Context, userID int, params domain.LinkCreateParams) (created *ent.Document, err error) {
	if err := validate(params); err != nil {
		return nil, fmt.Errorf("creating the link %q: %w", params.Address, err)
	}
	source := params.Source
	if source == "" {
		source = domain.DocumentSourceDefault
	}
	tx, err := r.orm.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating the link %q: %w", params.Address, err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback() // the first error is the one to report
		}
	}()
	exists, err := tx.Document.Query().
		Where(
			document.UserID(userID),
			document.DocumentTypeEQ(domain.DocumentTypeLink),
			document.DocumentStateNEQ(domain.DocumentStateDeleted),
			document.URL(params.Address),
		).
		Exist(ctx)
	if err != nil {
		return nil, fmt.Errorf("looking for the link %q: %w", params.Address, err)
	}
	if exists {
		return nil, fmt.Errorf("creating the link %q: %w", params.Address, domain.ErrLinkExists)
	}
	created, err = tx.Document.Create().
		SetUserID(userID).
		SetDocumentType(domain.DocumentTypeLink).
		SetDocumentState(domain.DocumentStateProcessing).
		SetDocumentSource(source).
		SetURL(params.Address).
		SetDomain(domain.SiteOf(params.Address)).
		SetIsTrusted(params.Trusted).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating the link %q: %w", params.Address, err)
	}
	if err = fileDocument(ctx, tx.Client(), userID, created.ID, params.Filing); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("creating the link %q: %w", params.Address, err)
	}
	return created, nil
}

// MatchingIDs reads only the keys, with the same scope as a page of the list.
func (r *DocumentRepository) MatchingIDs(ctx context.Context, userID int, filter domain.DocumentFilter) ([]uuid.UUID, error) {
	query := r.orm.Document.Query().Where(listed(userID, filter)...)
	if filter.Type != "" {
		query = query.Where(document.DocumentTypeEQ(filter.Type))
	}
	var ids []uuid.UUID
	if err := query.Order(ordered(filter.Sort)...).Select(document.FieldUUID).Scan(ctx, &ids); err != nil {
		return nil, fmt.Errorf("reading selection: %w", err)
	}
	return ids, nil
}

// GetDocuments returns one page of the list the filter names, in the filter's order.
func (r *DocumentRepository) GetDocuments(ctx context.Context, userID int, filter domain.DocumentFilter) ([]*ent.Document, error) {
	query := r.orm.Document.Query().Where(listed(userID, filter)...)
	if filter.Type != "" {
		query = query.Where(document.DocumentTypeEQ(filter.Type))
	}
	page := max(filter.Page, 1)
	documents, err := query.
		WithCatalogLinks(func(q *ent.DocumentToCatalogQuery) {
			q.Where(documenttocatalog.HasCatalogWith(catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateActive))).Select(documenttocatalog.FieldDocumentID)
		}).
		Order(ordered(filter.Sort)...).
		Offset((page - 1) * domain.DocumentPageSize).
		Limit(domain.DocumentPageSize).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the documents of user %d: %w", userID, err)
	}
	return documents, nil
}

// CountDocuments returns how many links and how many notes the filter's list holds, whichever type it is
// narrowed to and whichever page is asked for.
func (r *DocumentRepository) CountDocuments(ctx context.Context, userID int, filter domain.DocumentFilter) (domain.DocumentCounts, error) {
	var counts domain.DocumentCounts
	var groups []struct {
		DocumentType domain.DocumentType `json:"document_type"`
		Count        int                 `json:"count"`
	}
	err := r.orm.Document.Query().Where(listed(userID, filter)...).
		GroupBy(document.FieldDocumentType).Aggregate(ent.Count()).Scan(ctx, &groups)
	if err != nil {
		return counts, fmt.Errorf("counting the documents of user %d: %w", userID, err)
	}
	for _, group := range groups {
		switch group.DocumentType {
		case domain.DocumentTypeLink:
			counts.Links = group.Count
		case domain.DocumentTypeNote:
			counts.Notes = group.Count
		}
	}
	return counts, nil
}

// GetDocumentByUUID returns the user's document of that UUID and type; its error wraps Ent's not-found error
// when the user has none, it is of another type, or it waits in the Trash.
func (r *DocumentRepository) GetDocumentByUUID(ctx context.Context, userID int, id uuid.UUID, documentType domain.DocumentType) (*ent.Document, error) {
	record, err := r.orm.Document.Query().
		Where(
			document.UUID(id),
			document.UserID(userID),
			document.DocumentTypeEQ(documentType),
			document.DocumentStateNEQ(domain.DocumentStateDeleted),
		).
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting %s %s: %w", documentType, id, err)
	}
	return record, nil
}

// UpdateLink checks params and writes a link's title and description as its user gave them, and marks the
// link as changed by hand, so a later fetch leaves both alone.
func (r *DocumentRepository) UpdateLink(ctx context.Context, userID int, id uuid.UUID, params domain.LinkUpdateParams) (*ent.Document, error) {
	if err := validate(params); err != nil {
		return nil, fmt.Errorf("updating the link %s: %w", id, err)
	}
	record, err := r.GetDocumentByUUID(ctx, userID, id, domain.DocumentTypeLink)
	if err != nil {
		return nil, err
	}
	updated, err := r.orm.Document.UpdateOne(record).
		SetTitle(params.Title).
		SetDescription(params.Description).
		SetHasDocumentChanged(true).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("updating the link %s: %w", id, err)
	}
	return updated, nil
}

// SetFetched keeps fetched metadata only while the owned link is live. The write checks the current
// edit flag, so a user's title and description survive even an edit made after the initial read.
func (r *DocumentRepository) SetFetched(ctx context.Context, userID int, id uuid.UUID, facts domain.LinkFacts) error {
	record, err := r.GetDocumentByUUID(ctx, userID, id, domain.DocumentTypeLink)
	if err != nil {
		return err
	}
	update := r.orm.Document.Update().
		Where(document.ID(record.ID), document.UUID(id), document.UserID(userID), document.DocumentTypeEQ(domain.DocumentTypeLink), document.DocumentStateNEQ(domain.DocumentStateDeleted)).
		SetDocumentState(domain.DocumentStateActive)
	if facts.Heading != "" {
		update.SetHeader(domain.Clip(facts.Heading, domain.LinkTitleMax))
	}
	// CASE evaluates the stored edit flag in the same statement as the live-state predicate.
	update.Modify(func(u *sql.UpdateBuilder) {
		if facts.Title != "" {
			u.Set(document.FieldTitle, sql.Expr("CASE WHEN has_document_changed = FALSE THEN ? ELSE title END", domain.Clip(facts.Title, domain.LinkTitleMax)))
		}
		if facts.Description != "" {
			u.Set(document.FieldDescription, sql.Expr("CASE WHEN has_document_changed = FALSE THEN ? ELSE description END", domain.Clip(facts.Description, domain.LinkDescriptionMax)))
		}
	})
	n, err := update.Save(ctx)
	if err != nil {
		return fmt.Errorf("keeping what the page of link %s said: %w", id, err)
	}
	if n != 1 {
		return &ent.NotFoundError{}
	}
	return nil
}

// MarkProcessing sets the user's links among ids to wait for their page again, and returns the UUIDs of those
// it set: a UUID that is another user's, a note's or in the Trash is passed over.
func (r *DocumentRepository) MarkProcessing(ctx context.Context, userID int, ids []uuid.UUID) ([]uuid.UUID, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	own := []predicate.Document{
		document.UserID(userID),
		document.UUIDIn(ids...),
		document.DocumentTypeEQ(domain.DocumentTypeLink),
		document.DocumentStateNEQ(domain.DocumentStateDeleted),
	}
	found, err := r.orm.Document.Query().Where(own...).Select(document.FieldUUID).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("finding the links of user %d to fetch again: %w", userID, err)
	}
	if err := r.orm.Document.Update().Where(own...).SetDocumentState(domain.DocumentStateProcessing).Exec(ctx); err != nil {
		return nil, fmt.Errorf("marking the links of user %d to fetch again: %w", userID, err)
	}
	marked := make([]uuid.UUID, 0, len(found))
	for _, record := range found {
		marked = append(marked, record.UUID)
	}
	return marked, nil
}

// HasSite reports whether the user has a link on the site that is not in the Trash: an icon is a site's, kept
// once, and shown to a user only for a site of theirs.
func (r *DocumentRepository) HasSite(ctx context.Context, userID int, site string) (bool, error) {
	has, err := r.orm.Document.Query().
		Where(
			document.UserID(userID),
			document.DocumentTypeEQ(domain.DocumentTypeLink),
			document.Domain(site),
			document.DocumentStateNEQ(domain.DocumentStateDeleted),
		).
		Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("looking for a link on %s: %w", site, err)
	}
	return has, nil
}

// MarkUsed records that a link was opened now; its error wraps Ent's not-found error when the user has none.
func (r *DocumentRepository) MarkUsed(ctx context.Context, userID int, id uuid.UUID) error {
	record, err := r.GetDocumentByUUID(ctx, userID, id, domain.DocumentTypeLink)
	if err != nil {
		return err
	}
	if err := r.orm.Document.UpdateOne(record).SetLastUsedAt(r.now()).Exec(ctx); err != nil {
		return fmt.Errorf("marking the link %s as used: %w", id, err)
	}
	return nil
}

// MarkDeleted moves the user's links and notes among ids to the Trash, with the day, and returns how many it
// moved: a UUID that is another user's, or already there, is passed over.
func (r *DocumentRepository) MarkDeleted(ctx context.Context, userID int, ids []uuid.UUID) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	moved, err := r.orm.Document.Update().
		Where(
			document.UserID(userID),
			document.UUIDIn(ids...),
			document.DocumentTypeIn(domain.DocumentTypeLink, domain.DocumentTypeNote),
			document.DocumentStateNEQ(domain.DocumentStateDeleted),
		).
		SetDocumentState(domain.DocumentStateDeleted).
		SetDeletedAt(r.now()).
		Save(ctx)
	if err != nil {
		return 0, fmt.Errorf("deleting the documents of user %d: %w", userID, err)
	}
	return moved, nil
}

// listed returns what every row of a filter's list must be: its user's, a link or a note, out of the Trash,
// and in the place the filter names.
func listed(userID int, filter domain.DocumentFilter) []predicate.Document {
	where := []predicate.Document{
		document.UserID(userID),
		document.DocumentTypeIn(domain.DocumentTypeLink, domain.DocumentTypeNote),
		document.DocumentStateNEQ(domain.DocumentStateDeleted),
	}
	if filter.Unsorted {
		where = append(where, document.Not(document.HasCatalogLinksWith(documenttocatalog.HasCatalogWith(catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateActive)))))
	}
	if filter.WithoutTags {
		where = append(where, document.Not(document.HasTagLinks()))
	}
	if filter.CatalogID != 0 {
		where = append(where, document.HasCatalogLinksWith(documenttocatalog.CatalogID(filter.CatalogID)))
	}
	if filter.TagID != 0 {
		where = append(where, document.HasTagLinksWith(documenttotag.TagID(filter.TagID)))
	}
	if text := searchText(filter.Text); text != "" {
		if utf8.RuneCountInString(text) < 3 {
			where = append(where, func(s *sql.Selector) {
				s.Where(sql.ExprP("linkwy_contains_fold("+s.C(document.FieldTitle)+",?)>0", text))
			})
		} else {
			where = append(where, func(s *sql.Selector) {
				// MATCH can supply rowids directly from its posting list. Reading unindexed
				// fields would fetch the stored content of every hit. The outer query
				// already restricts documents to their owner and live state.
				offset := domain.SearchRowID(domain.SearchKindDocument, 0)
				span := domain.SearchRowID(domain.SearchKindDocument, 1) - offset
				indexed := sql.ExprP(s.C(document.FieldID)+" IN (SELECT rowid / ? FROM search WHERE search MATCH ? AND rowid % ? = ?)", span, searchPhrase(text), span, offset)
				// The title path shares the short-query folding even when the index misses a newer case pair.
				s.Where(sql.Or(indexed, sql.ExprP("linkwy_contains_fold("+s.C(document.FieldTitle)+",?)>0", text)))
			})
		}
	}
	return where
}

// ordered returns the order a sort names; every order ends on the row's number, so two pages never share a row.
func ordered(sort domain.DocumentSort) []document.OrderOption {
	var first document.OrderOption
	switch sort {
	case domain.DocumentSortOldest:
		first = document.ByCreatedAt()
	case domain.DocumentSortNameAsc:
		first = document.ByTitle()
	case domain.DocumentSortNameDesc:
		first = document.ByTitle(sql.OrderDesc())
	case domain.DocumentSortSiteAsc:
		first = document.ByDomain()
	case domain.DocumentSortSiteDesc:
		first = document.ByDomain(sql.OrderDesc())
	case domain.DocumentSortUsed:
		first = document.ByLastUsedAt(sql.OrderDesc())
	case domain.DocumentSortNewest:
		first = document.ByCreatedAt(sql.OrderDesc())
	default:
		first = document.ByCreatedAt(sql.OrderDesc())
	}
	return []document.OrderOption{first, document.ByID(sql.OrderDesc())}
}

// CreateNote saves the user's Markdown source without trimming its significant whitespace.
func (r *DocumentRepository) CreateNote(ctx context.Context, userID int, params domain.NoteParams) (*ent.Document, error) {
	if err := validNote(params); err != nil {
		return nil, err
	}
	var record *ent.Document
	err := NewTagRepository(r.orm).transaction(ctx, func(orm *ent.Client) error {
		var err error
		record, err = orm.Document.Create().SetUserID(userID).SetDocumentType(domain.DocumentTypeNote).SetTitle(params.Title).SetContent(params.Content).Save(ctx)
		if err != nil {
			return fmt.Errorf("creating note: %w", err)
		}
		return fileDocument(ctx, orm, userID, record.ID, params.Filing)
	})
	if err != nil {
		return nil, err
	}
	return record.Unwrap(), nil
}

func fileDocument(ctx context.Context, orm *ent.Client, userID, documentID int, filing domain.Filing) error {
	if filing.Catalog != "" {
		id, err := uuid.Parse(filing.Catalog)
		if err != nil {
			return &ent.NotFoundError{}
		}
		target, err := catalogIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		if err := orm.DocumentToCatalog.Create().SetDocumentID(documentID).SetCatalogID(target.ID).Exec(ctx); err != nil {
			return err
		}
	}
	if filing.Tag != "" {
		id, err := uuid.Parse(filing.Tag)
		if err != nil {
			return &ent.NotFoundError{}
		}
		target, err := tagIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		return orm.DocumentToTag.Create().SetDocumentID(documentID).SetTagID(target.ID).Exec(ctx)
	}
	return nil
}

func validNote(params domain.NoteParams) error {
	if err := validate(params); err != nil {
		return fmt.Errorf("validating note: %w", err)
	}
	if len(params.Title) > 250 || len(params.Content) > 50000 {
		return domain.NewValidationError("The title or text exceeds the note's limit.")
	}
	return nil
}

// SaveNote checks ownership before validating, then uses a single version-conditional update. The transaction
// also keeps its returned version and content together, even if another tab immediately saves again.
func (r *DocumentRepository) SaveNote(ctx context.Context, userID int, id uuid.UUID, version int, title, content string) (*ent.Document, error) {
	var saved *ent.Document
	err := NewTagRepository(r.orm).transaction(ctx, func(orm *ent.Client) error {
		record, err := NewDocumentRepository(orm).GetDocumentByUUID(ctx, userID, id, domain.DocumentTypeNote)
		if err != nil {
			return err
		}
		if err := validNote(domain.NoteParams{Title: title, Content: content}); err != nil {
			return err
		}
		changed, err := orm.Document.Update().Where(document.UserID(userID), document.ID(record.ID), document.DocumentTypeEQ(domain.DocumentTypeNote), document.DocumentStateNEQ(domain.DocumentStateDeleted), document.Version(version)).SetTitle(title).SetContent(content).SetUpdatedAt(r.now()).AddVersion(1).Save(ctx)
		if err != nil {
			return fmt.Errorf("saving note: %w", err)
		}
		if changed == 0 {
			return domain.ErrNoteStale
		}
		saved, err = orm.Document.Get(ctx, record.ID)
		if err != nil {
			return fmt.Errorf("reading saved note: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return saved.Unwrap(), nil
}

// ListLinkIDs snapshots owned live links in stable ID order before a bulk job mutates or re-reads them.
func (r *DocumentRepository) ListLinkIDs(ctx context.Context, userID int) ([]uuid.UUID, error) {
	records, err := r.orm.Document.Query().Where(document.UserID(userID), document.DocumentTypeEQ(domain.DocumentTypeLink), document.DocumentStateNEQ(domain.DocumentStateDeleted)).Select(document.FieldUUID).Order(document.ByID()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("snapshotting links: %w", err)
	}
	ids := make([]uuid.UUID, 0, len(records))
	for _, record := range records {
		ids = append(ids, record.UUID)
	}
	return ids, nil
}

// RecentDocuments returns up to n live documents, newest first or links actually used, most recently first.
func (r *DocumentRepository) RecentDocuments(ctx context.Context, userID int, sort domain.DocumentSort, n int) ([]*ent.Document, error) {
	if n < 1 || n > domain.DocumentPageSize {
		return nil, domain.NewValidationError("Choose a recent-item limit from 1 to 50.")
	}
	q := r.orm.Document.Query().Where(document.UserID(userID), document.DocumentTypeIn(domain.DocumentTypeLink, domain.DocumentTypeNote), document.DocumentStateNEQ(domain.DocumentStateDeleted))
	switch sort {
	case domain.DocumentSortUsed:
		q.Where(document.DocumentTypeEQ(domain.DocumentTypeLink), document.LastUsedAtNotNil()).Order(ent.Desc(document.FieldLastUsedAt), ent.Desc(document.FieldID))
	case domain.DocumentSortNewest:
		q.Order(ent.Desc(document.FieldCreatedAt), ent.Desc(document.FieldID))
	default:
		return nil, domain.NewValidationError("Choose Recently used or Recently added.")
	}
	records, err := q.Limit(n).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing recent documents: %w", err)
	}
	return records, nil
}

// SetPageCopy replaces only the content of an owned live link in a single conditional update.
func (r *DocumentRepository) SetPageCopy(ctx context.Context, userID int, id uuid.UUID, markdown string) error {
	if len(markdown) > domain.LinkCopyMax || !utf8.ValidString(markdown) {
		return domain.NewValidationError("The page copy exceeds its limit or is not UTF-8.")
	}
	n, err := r.orm.Document.Update().Where(document.UserID(userID), document.UUID(id), document.DocumentTypeEQ(domain.DocumentTypeLink), document.DocumentStateNEQ(domain.DocumentStateDeleted)).SetContent(markdown).Save(ctx)
	if err != nil {
		return fmt.Errorf("keeping the copy of link %s: %w", id, err)
	}
	if n != 1 {
		return &ent.NotFoundError{}
	}
	return nil
}
