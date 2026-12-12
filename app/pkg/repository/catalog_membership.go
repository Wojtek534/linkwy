package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/catalog"
	"github.com/wojtek534/linkwy/app/ent/catalogtotag"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/ent/documenttocatalog"
	"github.com/wojtek534/linkwy/app/ent/tag"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func catalogDocument(ctx context.Context, orm *ent.Client, userID int, id uuid.UUID) (*ent.Document, error) {
	record, err := orm.Document.Query().Where(document.UserID(userID), document.UUID(id), document.DocumentTypeIn(domain.DocumentTypeLink, domain.DocumentTypeNote), document.DocumentStateNEQ(domain.DocumentStateDeleted)).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting document to file: %w", err)
	}
	return record, nil
}

// AddDocuments files the user's documents in a catalog, leaving existing memberships alone.
func (r *CatalogRepository) AddDocuments(ctx context.Context, userID int, id uuid.UUID, ids []uuid.UUID) error {
	return r.catalogTransaction(ctx, func(orm *ent.Client) error {
		target, err := catalogIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		for _, documentID := range ids {
			record, err := catalogDocument(ctx, orm, userID, documentID)
			if err != nil {
				return err
			}
			exists, err := orm.DocumentToCatalog.Query().Where(documenttocatalog.CatalogID(target.ID), documenttocatalog.DocumentID(record.ID)).Exist(ctx)
			if err != nil {
				return fmt.Errorf("checking catalog membership: %w", err)
			}
			if exists {
				continue
			}
			if _, err := orm.DocumentToCatalog.Create().SetCatalogID(target.ID).SetDocumentID(record.ID).Save(ctx); err != nil {
				return fmt.Errorf("filing document: %w", err)
			}
		}
		return nil
	})
}

// RemoveDocument removes only this catalog's membership of the user's document.
func (r *CatalogRepository) RemoveDocument(ctx context.Context, userID int, id, documentID uuid.UUID) error {
	return r.catalogTransaction(ctx, func(orm *ent.Client) error {
		target, err := catalogIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		record, err := catalogDocument(ctx, orm, userID, documentID)
		if err != nil {
			return err
		}
		if _, err := orm.DocumentToCatalog.Delete().Where(documenttocatalog.CatalogID(target.ID), documenttocatalog.DocumentID(record.ID)).Exec(ctx); err != nil {
			return fmt.Errorf("removing document from catalog: %w", err)
		}
		return nil
	})
}

// ListCatalogsOfDocument lists active catalogs of a document, after checking the document's owner.
func (r *CatalogRepository) ListCatalogsOfDocument(ctx context.Context, userID int, id uuid.UUID) ([]*ent.Catalog, error) {
	record, err := catalogDocument(ctx, r.orm, userID, id)
	if err != nil {
		return nil, err
	}
	records, err := r.orm.Catalog.Query().Where(catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateActive), catalog.HasDocumentLinksWith(documenttocatalog.DocumentID(record.ID))).Order(catalog.ByOrder(), catalog.ByName()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing document catalogs: %w", err)
	}
	return records, nil
}

// SetCatalogTags replaces a catalog's tags atomically, accepting only the user's tags.
func (r *CatalogRepository) SetCatalogTags(ctx context.Context, userID int, id uuid.UUID, ids []uuid.UUID) error {
	return r.catalogTransaction(ctx, func(orm *ent.Client) error {
		target, err := catalogIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		tags, err := orm.Tag.Query().Where(tag.UserID(userID), tag.UUIDIn(ids...)).All(ctx)
		if err != nil {
			return fmt.Errorf("reading catalog tags: %w", err)
		}
		unique := map[uuid.UUID]bool{}
		for _, id := range ids {
			unique[id] = true
		}
		if len(tags) != len(unique) {
			return &ent.NotFoundError{}
		}
		if _, err := orm.CatalogToTag.Delete().Where(catalogtotag.CatalogID(target.ID)).Exec(ctx); err != nil {
			return fmt.Errorf("clearing catalog tags: %w", err)
		}
		for _, record := range tags {
			if _, err := orm.CatalogToTag.Create().SetCatalogID(target.ID).SetTagID(record.ID).Save(ctx); err != nil {
				return fmt.Errorf("tagging catalog: %w", err)
			}
		}
		return nil
	})
}

// SetDocumentCatalogs replaces editable active memberships, preserving hidden memberships for restore.
func (r *CatalogRepository) SetDocumentCatalogs(ctx context.Context, userID int, id uuid.UUID, ids []uuid.UUID) error {
	return r.catalogTransaction(ctx, func(orm *ent.Client) error {
		record, err := catalogDocument(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		targets := make(map[int]bool, len(ids))
		for _, id := range ids {
			target, err := catalogIn(ctx, orm, userID, id)
			if err != nil {
				return err
			}
			targets[target.ID] = true
		}
		if _, err := orm.DocumentToCatalog.Delete().Where(documenttocatalog.DocumentID(record.ID), documenttocatalog.HasCatalogWith(catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateActive))).Exec(ctx); err != nil {
			return fmt.Errorf("clearing document catalogs: %w", err)
		}
		for target := range targets {
			if _, err := orm.DocumentToCatalog.Create().SetDocumentID(record.ID).SetCatalogID(target).Save(ctx); err != nil {
				return fmt.Errorf("saving document catalogs: %w", err)
			}
		}
		return nil
	})
}

// CountDocumentsInCatalogs counts distinct active documents in owned active catalogs.
func (r *CatalogRepository) CountDocumentsInCatalogs(ctx context.Context, userID int, ids []int) (int, error) {
	count, err := r.orm.Document.Query().Where(document.UserID(userID), document.DocumentStateNEQ(domain.DocumentStateDeleted), document.HasCatalogLinksWith(documenttocatalog.HasCatalogWith(catalog.UserID(userID), catalog.IDIn(ids...), catalog.CatalogStateEQ(domain.CatalogStateActive)))).Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("counting catalog items: %w", err)
	}
	return count, nil
}

// RemoveDocuments removes a selection from one catalog in a single transaction.
func (r *CatalogRepository) RemoveDocuments(ctx context.Context, userID int, id uuid.UUID, ids []uuid.UUID) error {
	return r.catalogTransaction(ctx, func(orm *ent.Client) error {
		target, err := catalogIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		records := make([]int, 0, len(ids))
		for _, id := range ids {
			record, err := catalogDocument(ctx, orm, userID, id)
			if err != nil {
				return err
			}
			records = append(records, record.ID)
		}
		if _, err := orm.DocumentToCatalog.Delete().Where(documenttocatalog.CatalogID(target.ID), documenttocatalog.DocumentIDIn(records...)).Exec(ctx); err != nil {
			return fmt.Errorf("removing catalog items: %w", err)
		}
		return nil
	})
}

// CatalogContents batches the three direct counts for the visible page.
func (r *CatalogRepository) CatalogContents(ctx context.Context, userID int, ids []int) (map[int]adapter.CatalogContents, error) {
	result := make(map[int]adapter.CatalogContents, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var children []struct {
		ParentCatalogID int `json:"parent_catalog_id"`
		Count           int
	}
	err := r.orm.Catalog.Query().Where(catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateActive), catalog.ParentCatalogIDIn(ids...)).GroupBy(catalog.FieldParentCatalogID).Aggregate(ent.Count()).Scan(ctx, &children)
	if err != nil {
		return nil, fmt.Errorf("counting subcatalogs: %w", err)
	}
	for _, c := range children {
		result[c.ParentCatalogID] = adapter.CatalogContents{Catalogs: c.Count}
	}
	for _, kind := range []domain.DocumentType{domain.DocumentTypeLink, domain.DocumentTypeNote} {
		var rows []struct {
			CatalogID int `json:"catalog_id"`
			Count     int
		}
		err := r.orm.DocumentToCatalog.Query().Where(documenttocatalog.CatalogIDIn(ids...), documenttocatalog.HasCatalogWith(catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateActive)), documenttocatalog.HasDocumentWith(document.UserID(userID), document.DocumentTypeEQ(kind), document.DocumentStateNEQ(domain.DocumentStateDeleted))).GroupBy(documenttocatalog.FieldCatalogID).Aggregate(ent.Count()).Scan(ctx, &rows)
		if err != nil {
			return nil, fmt.Errorf("counting catalog contents: %w", err)
		}
		for _, row := range rows {
			c := result[row.CatalogID]
			if kind == domain.DocumentTypeLink {
				c.Links = row.Count
			} else {
				c.Notes = row.Count
			}
			result[row.CatalogID] = c
		}
	}
	return result, nil
}
