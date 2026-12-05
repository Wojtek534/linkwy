package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/ent/documenttoworkpod"
	"github.com/wojtek534/linkwy/app/ent/predicate"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func liveWorkpodDocument(userID int) predicate.DocumentToWorkpod {
	return documenttoworkpod.HasDocumentWith(document.UserID(userID), document.DocumentStateNEQ(domain.DocumentStateDeleted))
}

func workpodLines(ctx context.Context, orm *ent.Client, userID, workpodID int) ([]*ent.DocumentToWorkpod, error) {
	lines, err := orm.DocumentToWorkpod.Query().Where(documenttoworkpod.WorkpodID(workpodID), liveWorkpodDocument(userID)).WithDocument().Order(documenttoworkpod.ByOrder(), documenttoworkpod.ByID()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing workpod lines: %w", err)
	}
	return lines, nil
}

// ListLines returns active owned documents in the workpod's persisted line order.
func (r *WorkpodRepository) ListLines(ctx context.Context, userID int, id uuid.UUID) ([]*ent.DocumentToWorkpod, error) {
	record, err := workpodIn(ctx, r.orm, userID, id)
	if err != nil {
		return nil, err
	}
	return workpodLines(ctx, r.orm, userID, record.ID)
}

func appendWorkpodLine(ctx context.Context, orm *ent.Client, userID, workpodID, documentID int) error {
	last, err := orm.DocumentToWorkpod.Query().Where(documenttoworkpod.WorkpodID(workpodID)).Order(ent.Desc(documenttoworkpod.FieldOrder), ent.Desc(documenttoworkpod.FieldID)).First(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return fmt.Errorf("reading last workpod line: %w", err)
	}
	order := 0
	if last != nil {
		order = last.Order + 1
	}
	if _, err := orm.DocumentToWorkpod.Create().SetWorkpodID(workpodID).SetDocumentID(documentID).SetOrder(order).Save(ctx); err != nil {
		return fmt.Errorf("adding workpod line: %w", err)
	}
	return touchWorkpod(ctx, orm, userID, workpodID)
}

// AddDocuments appends links and notes atomically, refusing duplicate or unowned documents.
func (r *WorkpodRepository) AddDocuments(ctx context.Context, userID int, id uuid.UUID, ids []uuid.UUID) error {
	return r.transaction(ctx, func(orm *ent.Client) error {
		record, err := workpodIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		for _, id := range ids {
			doc, err := catalogDocument(ctx, orm, userID, id)
			if err != nil {
				return err
			}
			exists, err := orm.DocumentToWorkpod.Query().Where(documenttoworkpod.WorkpodID(record.ID), documenttoworkpod.DocumentID(doc.ID)).Exist(ctx)
			if err != nil {
				return fmt.Errorf("checking workpod membership: %w", err)
			}
			if exists {
				return domain.NewValidationError("This item is already in the workpod.")
			}
			if err := appendWorkpodLine(ctx, orm, userID, record.ID, doc.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

func headerParamsValid(params domain.HeaderParams) error {
	if strings.TrimSpace(params.Title) == "" || len(params.Title) > 250 || len(params.Description) > 2000 {
		return domain.NewValidationError("Give the header a title of at most 250 bytes and a description of at most 2,000 bytes.")
	}
	return nil
}

// AddHeader creates a private header document and its only line in one transaction.
func (r *WorkpodRepository) AddHeader(ctx context.Context, userID int, id uuid.UUID, params domain.HeaderParams) (*ent.Document, error) {
	if err := headerParamsValid(params); err != nil {
		return nil, err
	}
	var created *ent.Document
	err := r.transaction(ctx, func(orm *ent.Client) error {
		record, err := workpodIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		created, err = orm.Document.Create().SetUserID(userID).SetDocumentType(domain.DocumentTypeHeader).SetTitle(strings.TrimSpace(params.Title)).SetDescription(strings.Join(strings.Fields(params.Description), " ")).Save(ctx)
		if err != nil {
			return fmt.Errorf("creating header: %w", err)
		}
		return appendWorkpodLine(ctx, orm, userID, record.ID, created.ID)
	})
	if err != nil {
		return nil, err
	}
	return created.Unwrap(), nil
}

// UpdateHeader changes only a header that belongs to this workpod and user.
func (r *WorkpodRepository) UpdateHeader(ctx context.Context, userID int, id, header uuid.UUID, params domain.HeaderParams) error {
	return r.transaction(ctx, func(orm *ent.Client) error {
		record, err := workpodIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		doc, err := orm.Document.Query().Where(document.UserID(userID), document.UUID(header), document.DocumentTypeEQ(domain.DocumentTypeHeader), document.DocumentStateNEQ(domain.DocumentStateDeleted), document.HasWorkpodLinksWith(documenttoworkpod.WorkpodID(record.ID))).Only(ctx)
		if err != nil {
			return fmt.Errorf("getting workpod header: %w", err)
		}
		if err := headerParamsValid(params); err != nil {
			return err
		}
		if _, err := doc.Update().SetTitle(strings.TrimSpace(params.Title)).SetDescription(strings.Join(strings.Fields(params.Description), " ")).Save(ctx); err != nil {
			return fmt.Errorf("updating header: %w", err)
		}
		return touchWorkpod(ctx, orm, userID, record.ID)
	})
}

// RemoveLine deletes the membership; a header is deleted permanently, while links and notes remain.
func (r *WorkpodRepository) RemoveLine(ctx context.Context, userID int, id, lineID uuid.UUID) error {
	return r.transaction(ctx, func(orm *ent.Client) error {
		record, err := workpodIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		line, err := orm.DocumentToWorkpod.Query().Where(documenttoworkpod.WorkpodID(record.ID), documenttoworkpod.UUID(lineID), liveWorkpodDocument(userID)).WithDocument().Only(ctx)
		if err != nil {
			return fmt.Errorf("getting workpod line: %w", err)
		}
		if err := orm.DocumentToWorkpod.DeleteOneID(line.ID).Exec(ctx); err != nil {
			return fmt.Errorf("removing workpod line: %w", err)
		}
		if line.Edges.Document.DocumentType == domain.DocumentTypeHeader {
			if _, err := orm.Document.Delete().Where(document.UserID(userID), document.ID(line.DocumentID), document.DocumentTypeEQ(domain.DocumentTypeHeader)).Exec(ctx); err != nil {
				return fmt.Errorf("removing header: %w", err)
			}
		}
		return touchWorkpod(ctx, orm, userID, record.ID)
	})
}

// OrderLines saves a complete permutation of visible line UUIDs, refusing duplicates and foreign IDs.
func (r *WorkpodRepository) OrderLines(ctx context.Context, userID int, id uuid.UUID, ids []uuid.UUID) error {
	return r.transaction(ctx, func(orm *ent.Client) error {
		record, err := workpodIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		lines, err := workpodLines(ctx, orm, userID, record.ID)
		if err != nil {
			return err
		}
		owned := map[uuid.UUID]int{}
		for _, line := range lines {
			owned[line.UUID] = line.ID
		}
		for _, id := range ids {
			if _, ok := owned[id]; !ok {
				return &ent.NotFoundError{}
			}
		}
		if len(ids) != len(lines) {
			return domain.NewValidationError("Order every line in this workpod.")
		}
		for order, id := range ids {
			line, ok := owned[id]
			if !ok {
				return domain.NewValidationError("Each line must occur once.")
			}
			delete(owned, id)
			if _, err := orm.DocumentToWorkpod.Update().Where(documenttoworkpod.ID(line), documenttoworkpod.WorkpodID(record.ID), liveWorkpodDocument(userID)).SetOrder(order).Save(ctx); err != nil {
				return fmt.Errorf("ordering workpod lines: %w", err)
			}
		}
		return touchWorkpod(ctx, orm, userID, record.ID)
	})
}
