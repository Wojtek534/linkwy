package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/catalog"
	"github.com/wojtek534/linkwy/app/ent/catalogtotag"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/ent/documenttotag"
	"github.com/wojtek534/linkwy/app/ent/rule"
	"github.com/wojtek534/linkwy/app/ent/tag"
	"github.com/wojtek534/linkwy/app/ent/workpod"
	"github.com/wojtek534/linkwy/app/ent/workpodtotag"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// DeleteTag removes a user's tag, all its memberships and its rules together, permanently.
func (r *TagRepository) DeleteTag(ctx context.Context, userID int, id uuid.UUID) error {
	return r.transaction(ctx, func(orm *ent.Client) error {
		record, err := tagIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		if _, err := orm.DocumentToTag.Delete().Where(documenttotag.TagID(record.ID)).Exec(ctx); err != nil {
			return fmt.Errorf("removing document tags: %w", err)
		}
		if _, err := orm.CatalogToTag.Delete().Where(catalogtotag.TagID(record.ID)).Exec(ctx); err != nil {
			return fmt.Errorf("removing catalog tags: %w", err)
		}
		if _, err := orm.WorkpodToTag.Delete().Where(workpodtotag.TagID(record.ID)).Exec(ctx); err != nil {
			return fmt.Errorf("removing workpod tags: %w", err)
		}
		if _, err := orm.Rule.Delete().Where(rule.UserID(userID), rule.RuleTypeEQ(domain.RuleTypeTag), rule.ObjectID(record.ID)).Exec(ctx); err != nil {
			return fmt.Errorf("removing tag rules: %w", err)
		}
		if err := orm.Tag.DeleteOne(record).Exec(ctx); err != nil {
			return fmt.Errorf("deleting tag: %w", err)
		}
		return nil
	})
}

// SetDocumentTags replaces a document's tags atomically, accepting only the user's tags and document.
func (r *TagRepository) SetDocumentTags(ctx context.Context, userID int, id uuid.UUID, ids []uuid.UUID) error {
	return r.transaction(ctx, func(orm *ent.Client) error {
		record, err := catalogDocument(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		selected := map[int]bool{}
		for _, id := range ids {
			target, err := tagIn(ctx, orm, userID, id)
			if err != nil {
				return err
			}
			selected[target.ID] = true
		}
		if _, err := orm.DocumentToTag.Delete().Where(documenttotag.DocumentID(record.ID), documenttotag.HasTagWith(tag.UserID(userID))).Exec(ctx); err != nil {
			return fmt.Errorf("clearing document tags: %w", err)
		}
		for target := range selected {
			if _, err := orm.DocumentToTag.Create().SetDocumentID(record.ID).SetTagID(target).Save(ctx); err != nil {
				return fmt.Errorf("saving document tags: %w", err)
			}
		}
		return nil
	})
}

// ChangeDocumentTags adds or removes one tag on a selection, keeping every change in one transaction.
func (r *TagRepository) ChangeDocumentTags(ctx context.Context, userID int, ids []uuid.UUID, id uuid.UUID, add bool) error {
	return r.transaction(ctx, func(orm *ent.Client) error {
		target, err := tagIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		for _, id := range ids {
			record, err := catalogDocument(ctx, orm, userID, id)
			if err != nil {
				return err
			}
			membership := orm.DocumentToTag.Query().Where(documenttotag.DocumentID(record.ID), documenttotag.TagID(target.ID))
			if !add {
				if _, err := orm.DocumentToTag.Delete().Where(documenttotag.DocumentID(record.ID), documenttotag.TagID(target.ID)).Exec(ctx); err != nil {
					return fmt.Errorf("removing selected tag: %w", err)
				}
				continue
			}
			exists, err := membership.Exist(ctx)
			if err != nil {
				return fmt.Errorf("checking selected tag: %w", err)
			}
			if exists {
				continue
			}
			if _, err := orm.DocumentToTag.Create().SetDocumentID(record.ID).SetTagID(target.ID).Save(ctx); err != nil {
				return fmt.Errorf("tagging selection: %w", err)
			}
		}
		return nil
	})
}

// ListTagsOfDocument returns the owned document's tags in the user's tag order.
func (r *TagRepository) ListTagsOfDocument(ctx context.Context, userID int, id uuid.UUID) ([]*ent.Tag, error) {
	if _, err := catalogDocument(ctx, r.orm, userID, id); err != nil {
		return nil, err
	}
	records, err := r.orm.Tag.Query().Where(tag.UserID(userID), tag.HasDocumentLinksWith(documenttotag.HasDocumentWith(document.UUID(id), document.UserID(userID)))).Order(tag.ByOrder(), tag.ByName(), tag.ByID()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing document tags: %w", err)
	}
	return records, nil
}

// ListTagsOfDocuments batches the tags of a page of owned active documents, without a query for each row.
func (r *TagRepository) ListTagsOfDocuments(ctx context.Context, userID int, ids []uuid.UUID) (map[uuid.UUID][]*ent.Tag, error) {
	result := make(map[uuid.UUID][]*ent.Tag, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	records, err := r.orm.Tag.Query().Where(tag.UserID(userID), tag.HasDocumentLinksWith(documenttotag.HasDocumentWith(document.UserID(userID), document.UUIDIn(ids...), document.DocumentStateNEQ(domain.DocumentStateDeleted)))).
		WithDocumentLinks(func(q *ent.DocumentToTagQuery) {
			q.Where(documenttotag.HasDocumentWith(document.UserID(userID), document.UUIDIn(ids...), document.DocumentStateNEQ(domain.DocumentStateDeleted))).WithDocument()
		}).
		Order(tag.ByOrder(), tag.ByName(), tag.ByID()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing page tags: %w", err)
	}
	for _, record := range records {
		for _, link := range record.Edges.DocumentLinks {
			if link.Edges.Document != nil {
				id := link.Edges.Document.UUID
				result[id] = append(result[id], record)
			}
		}
	}
	return result, nil
}

// CountByTag counts active objects carrying the user's tag, plus its rules.
func (r *TagRepository) CountByTag(ctx context.Context, userID int, id uuid.UUID) (domain.TagCounts, error) {
	var counts domain.TagCounts
	record, err := r.GetTagByUUID(ctx, userID, id)
	if err != nil {
		return counts, err
	}
	for _, kind := range []domain.DocumentType{domain.DocumentTypeLink, domain.DocumentTypeNote} {
		n, err := r.orm.Document.Query().Where(document.UserID(userID), document.DocumentTypeEQ(kind), document.DocumentStateNEQ(domain.DocumentStateDeleted), document.HasTagLinksWith(documenttotag.TagID(record.ID))).Count(ctx)
		if err != nil {
			return counts, fmt.Errorf("counting tagged documents: %w", err)
		}
		if kind == domain.DocumentTypeLink {
			counts.Links = n
		} else {
			counts.Notes = n
		}
	}
	counts.Catalogs, err = r.orm.Catalog.Query().Where(catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateActive), catalog.HasTagLinksWith(catalogtotag.TagID(record.ID))).Count(ctx)
	if err != nil {
		return counts, fmt.Errorf("counting tagged catalogs: %w", err)
	}
	counts.Workpods, err = r.orm.Workpod.Query().Where(workpod.UserID(userID), workpod.WorkpodStateEQ(domain.WorkpodStateActive), workpod.HasTagLinksWith(workpodtotag.TagID(record.ID))).Count(ctx)
	if err != nil {
		return counts, fmt.Errorf("counting tagged workpods: %w", err)
	}
	counts.Rules, err = r.orm.Rule.Query().Where(rule.UserID(userID), rule.RuleTypeEQ(domain.RuleTypeTag), rule.ObjectID(record.ID)).Count(ctx)
	if err != nil {
		return counts, fmt.Errorf("counting tag rules: %w", err)
	}
	return counts, nil
}
