package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/catalog"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// TransferRepository reads the portable formats with all queries scoped to an owner.
type TransferRepository struct{ orm *ent.Client }

// NewTransferRepository returns the portable content reader on orm.
func NewTransferRepository(orm *ent.Client) *TransferRepository { return &TransferRepository{orm: orm} }

func (r *TransferRepository) exportDocuments(ctx context.Context, userID int, kind domain.DocumentType) ([]domain.TransferDocument, error) {
	docs, err := r.orm.Document.Query().Where(document.UserID(userID), document.DocumentTypeEQ(kind), document.DocumentStateNEQ(domain.DocumentStateDeleted)).Order(ent.Asc(document.FieldCreatedAt), ent.Asc(document.FieldID)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading exported documents: %w", err)
	}
	ids := make([]uuid.UUID, len(docs))
	for i, doc := range docs {
		ids[i] = doc.UUID
	}
	tags, err := NewTagRepository(r.orm).ListTagsOfDocuments(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	rows := make([]domain.TransferDocument, 0, len(docs))
	for _, doc := range docs {
		row := transferDocument(doc)
		for _, tag := range tags[doc.UUID] {
			row.Tags = append(row.Tags, tag.Name)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func transferDocument(doc *ent.Document) domain.TransferDocument {
	row := domain.TransferDocument{Type: doc.DocumentType, Title: doc.Title, Description: doc.Description, CreatedAt: doc.CreatedAt, UpdatedAt: doc.UpdatedAt}
	// Older imports may have stored fields belonging to another kind. Portable exports follow the kind.
	switch doc.DocumentType {
	case domain.DocumentTypeLink:
		row.URL, row.Domain = doc.URL, doc.Domain
	case domain.DocumentTypeNote:
		row.Content = doc.Content
	}
	return row
}

// ExportLinks returns live links and their tag names.
func (r *TransferRepository) ExportLinks(ctx context.Context, userID int) (domain.LinksFile, error) {
	rows, err := r.exportDocuments(ctx, userID, domain.DocumentTypeLink)
	return domain.LinksFile{ExportedAt: time.Now().UTC(), Total: len(rows), Links: rows}, err
}

// ExportNotes returns live Markdown notes and their tag names.
func (r *TransferRepository) ExportNotes(ctx context.Context, userID int) (domain.NotesFile, error) {
	rows, err := r.exportDocuments(ctx, userID, domain.DocumentTypeNote)
	return domain.NotesFile{ExportedAt: time.Now().UTC(), Total: len(rows), Notes: rows}, err
}

// SavedAddresses returns identities for the user's live saved addresses, in bounded SQL batches.
func (r *TransferRepository) SavedAddresses(ctx context.Context, userID int, addresses []string) (map[string]uuid.UUID, error) {
	found := map[string]uuid.UUID{}
	for start := 0; start < len(addresses); start += 500 {
		rows, err := r.orm.Document.Query().Where(document.UserID(userID), document.DocumentTypeEQ(domain.DocumentTypeLink), document.DocumentStateNEQ(domain.DocumentStateDeleted), document.URLIn(addresses[start:min(start+500, len(addresses))]...)).Order(ent.Asc(document.FieldID)).All(ctx)
		if err != nil {
			return nil, fmt.Errorf("reading saved addresses: %w", err)
		}
		for _, row := range rows {
			if _, ok := found[row.URL]; !ok {
				found[row.URL] = row.UUID
			}
		}
	}
	return found, nil
}

// ExportCatalogs returns the live tree with rules, tags and live document memberships.
func (r *TransferRepository) ExportCatalogs(ctx context.Context, userID int) (domain.CatalogsFile, error) {
	rows, err := r.orm.Catalog.Query().Where(catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateActive)).Order(ent.Asc(catalog.FieldOrder), ent.Asc(catalog.FieldID)).All(ctx)
	if err != nil {
		return domain.CatalogsFile{}, fmt.Errorf("reading exported catalogs: %w", err)
	}
	notes := map[int]domain.TransferDocument{}
	children := map[int][]*ent.Catalog{}
	for _, row := range rows {
		parent := 0
		if row.ParentCatalogID != nil {
			parent = *row.ParentCatalogID
		}
		children[parent] = append(children[parent], row)
	}
	var tree func(int) ([]domain.TransferCatalog, error)
	tree = func(parent int) ([]domain.TransferCatalog, error) {
		result := make([]domain.TransferCatalog, 0, len(children[parent]))
		for _, row := range children[parent] {
			item := domain.TransferCatalog{Name: row.Name, Color: row.Color, Icon: row.Icon, Level: row.Level}
			memberships, err := row.QueryTagLinks().WithTag().All(ctx)
			if err != nil {
				return nil, fmt.Errorf("reading catalog tags: %w", err)
			}
			for _, membership := range memberships {
				if membership.Edges.Tag.UserID == userID {
					item.Tags = append(item.Tags, membership.Edges.Tag.Name)
				}
			}
			rules, err := NewRuleRepository(r.orm).ListRulesOf(ctx, userID, domain.RuleTarget{Kind: domain.RuleTypeCatalog, UUID: row.UUID})
			if err != nil {
				return nil, err
			}
			for _, rule := range rules {
				item.Rules = append(item.Rules, domain.TransferRule{MatchType: rule.MatchType, MatchPattern: rule.MatchPattern, IsActive: rule.IsActive})
			}
			membershipsDocs, err := row.QueryDocumentLinks().WithDocument().Order(ent.Asc("order"), ent.Asc("id")).All(ctx)
			if err != nil {
				return nil, fmt.Errorf("reading catalog documents: %w", err)
			}
			for _, membership := range membershipsDocs {
				doc := membership.Edges.Document
				if doc.UserID != userID || doc.DocumentState == domain.DocumentStateDeleted {
					continue
				}
				itemDoc, captured := notes[doc.ID]
				if !captured {
					itemDoc = transferDocument(doc)
					tags, err := NewTagRepository(r.orm).ListTagsOfDocument(ctx, userID, doc.UUID)
					if err != nil {
						return nil, err
					}
					for _, tag := range tags {
						itemDoc.Tags = append(itemDoc.Tags, tag.Name)
					}
					if doc.DocumentType == domain.DocumentTypeNote {
						itemDoc.NoteID = fmt.Sprintf("note-%d", len(notes)+1)
						// Each later membership uses the complete first representation, including its tags.
						notes[doc.ID] = itemDoc
					}
				}
				item.Documents = append(item.Documents, itemDoc)
			}
			item.Subcatalogs, err = tree(row.ID)
			if err != nil {
				return nil, err
			}
			result = append(result, item)
		}
		return result, nil
	}
	roots, err := tree(0)
	return domain.CatalogsFile{ExportedAt: time.Now().UTC(), Version: "1", Total: len(rows), Catalogs: roots}, err
}

// ExportWorkpod returns only an owned live workpod and its visible lines.
func (r *TransferRepository) ExportWorkpod(ctx context.Context, userID int, id uuid.UUID) (domain.WorkpodFile, error) {
	pod, err := workpodIn(ctx, r.orm, userID, id)
	if err != nil {
		return domain.WorkpodFile{}, err
	}
	lines, err := workpodLines(ctx, r.orm, userID, pod.ID)
	if err != nil {
		return domain.WorkpodFile{}, err
	}
	file := domain.WorkpodFile{Name: pod.Name, Color: pod.Color, Icon: pod.Icon, ExportedAt: time.Now().UTC()}
	for i, line := range lines {
		row := transferDocument(line.Edges.Document)
		row.Order = i
		if row.Type != domain.DocumentTypeHeader {
			tags, err := NewTagRepository(r.orm).ListTagsOfDocument(ctx, userID, line.Edges.Document.UUID)
			if err != nil {
				return file, err
			}
			for _, tag := range tags {
				row.Tags = append(row.Tags, tag.Name)
			}
		}
		file.Documents = append(file.Documents, row)
	}
	return file, nil
}
