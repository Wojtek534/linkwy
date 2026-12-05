package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/documenttoworkpod"
	"github.com/wojtek534/linkwy/app/ent/tag"
	"github.com/wojtek534/linkwy/app/ent/workpod"
	"github.com/wojtek534/linkwy/app/ent/workpodtotag"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// ListWorkpodsOfDocument returns its live owned workpods after checking the document's owner and kind.
func (r *WorkpodRepository) ListWorkpodsOfDocument(ctx context.Context, userID int, id uuid.UUID) ([]*ent.Workpod, error) {
	doc, err := catalogDocument(ctx, r.orm, userID, id)
	if err != nil {
		return nil, err
	}
	records, err := r.orm.Workpod.Query().Where(workpod.UserID(userID), workpod.WorkpodStateEQ(domain.WorkpodStateActive), workpod.HasDocumentLinksWith(documenttoworkpod.DocumentID(doc.ID))).Order(workpod.ByName(), workpod.ByID()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing document workpods: %w", err)
	}
	return records, nil
}

// SetDocumentWorkpods changes active memberships, preserving retained lines and their order for restore.
func (r *WorkpodRepository) SetDocumentWorkpods(ctx context.Context, userID int, id uuid.UUID, ids []uuid.UUID) error {
	return r.transaction(ctx, func(orm *ent.Client) error {
		doc, err := catalogDocument(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		targets := map[int]*ent.Workpod{}
		for _, id := range ids {
			target, err := workpodIn(ctx, orm, userID, id)
			if err != nil {
				return err
			}
			targets[target.ID] = target
		}
		lines, err := orm.DocumentToWorkpod.Query().Where(documenttoworkpod.DocumentID(doc.ID), documenttoworkpod.HasWorkpodWith(workpod.UserID(userID), workpod.WorkpodStateEQ(domain.WorkpodStateActive))).All(ctx)
		if err != nil {
			return fmt.Errorf("reading document workpods: %w", err)
		}
		for _, line := range lines {
			if _, keep := targets[line.WorkpodID]; keep {
				delete(targets, line.WorkpodID)
				continue
			}
			if err := orm.DocumentToWorkpod.DeleteOneID(line.ID).Exec(ctx); err != nil {
				return fmt.Errorf("removing document membership: %w", err)
			}
			if err := touchWorkpod(ctx, orm, userID, line.WorkpodID); err != nil {
				return err
			}
		}
		for _, target := range targets {
			if err := appendWorkpodLine(ctx, orm, userID, target.ID, doc.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

// SetWorkpodTags replaces tags atomically, refusing any tag owned by another user.
func (r *WorkpodRepository) SetWorkpodTags(ctx context.Context, userID int, id uuid.UUID, ids []uuid.UUID) error {
	return r.transaction(ctx, func(orm *ent.Client) error {
		record, err := workpodIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		chosen := map[int]bool{}
		for _, id := range ids {
			item, err := orm.Tag.Query().Where(tag.UUID(id), tag.UserID(userID)).Only(ctx)
			if err != nil {
				return fmt.Errorf("getting workpod tag: %w", err)
			}
			chosen[item.ID] = true
		}
		if _, err := orm.WorkpodToTag.Delete().Where(workpodtotag.WorkpodID(record.ID)).Exec(ctx); err != nil {
			return fmt.Errorf("clearing workpod tags: %w", err)
		}
		for id := range chosen {
			if _, err := orm.WorkpodToTag.Create().SetWorkpodID(record.ID).SetTagID(id).Save(ctx); err != nil {
				return fmt.Errorf("tagging workpod: %w", err)
			}
		}
		return nil
	})
}
