package repository

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/catalog"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/ent/documenttoworkpod"
	"github.com/wojtek534/linkwy/app/ent/pin"
	"github.com/wojtek534/linkwy/app/ent/rule"
	"github.com/wojtek534/linkwy/app/ent/workpod"
	"github.com/wojtek534/linkwy/app/ent/workspace"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// GetDeleted returns one owned deleted target, for validating confirmation and Undo addresses.
func (r *TrashRepository) GetDeleted(ctx context.Context, userID int, kind domain.TrashKind, id uuid.UUID) (adapter.TrashItem, error) {
	record, err := trashIn(ctx, r.orm, userID, kind, id)
	return record.TrashItem, err
}

// DeleteForever conditionally removes a deleted owned target, its orphan-prone data and retained pins.
func (r *TrashRepository) DeleteForever(ctx context.Context, userID int, kind domain.TrashKind, id uuid.UUID) error {
	return r.deleteForever(ctx, userID, kind, id, nil)
}

func (r *TrashRepository) deleteForever(ctx context.Context, userID int, kind domain.TrashKind, id uuid.UUID, cutoff *time.Time) error {
	return NewWorkspaceRepository(r.orm).change(ctx, func(orm *ent.Client) error {
		record, err := trashIn(ctx, orm, userID, kind, id)
		if err != nil {
			return err
		}
		if cutoff != nil && record.DeletedAt.After(*cutoff) {
			return &ent.NotFoundError{}
		}
		n := 0
		objectIDs := []int{record.ID}
		switch kind {
		case domain.TrashKindLink, domain.TrashKindNote:
			n, err = orm.Document.Delete().Where(document.UserID(userID), document.ID(record.ID), document.DocumentTypeEQ(domain.DocumentType(kind)), document.DocumentStateEQ(domain.DocumentStateDeleted)).Exec(ctx)
		case domain.TrashKindWorkpod:
			if _, err := orm.Document.Delete().Where(document.UserID(userID), document.DocumentTypeEQ(domain.DocumentTypeHeader), document.HasWorkpodLinksWith(documenttoworkpod.WorkpodID(record.ID))).Exec(ctx); err != nil {
				return fmt.Errorf("removing workpod headers: %w", err)
			}
			n, err = orm.Workpod.Delete().Where(workpod.UserID(userID), workpod.ID(record.ID), workpod.WorkpodStateEQ(domain.WorkpodStateDeleted)).Exec(ctx)
		case domain.TrashKindWorkspace:
			n, err = orm.Workspace.Delete().Where(workspace.UserID(userID), workspace.ID(record.ID), workspace.WorkspaceStateEQ(domain.WorkspaceStateDeleted)).Exec(ctx)
		case domain.TrashKindCatalog:
			tree, treeErr := deletedCatalogTree(ctx, orm, userID, record)
			if treeErr != nil {
				return treeErr
			}
			objectIDs = nil
			for _, item := range tree {
				objectIDs = append(objectIDs, item.ID)
			}
			// Independently deleted descendants survive their parent's permanent deletion and restore at the root.
			if _, err := orm.Catalog.Update().Where(catalog.UserID(userID), catalog.ParentCatalogIDIn(objectIDs...), catalog.IDNotIn(objectIDs...)).ClearParentCatalogID().Save(ctx); err != nil {
				return fmt.Errorf("detaching retained catalogs: %w", err)
			}
			for _, item := range slices.Backward(tree) {
				count, deleteErr := orm.Catalog.Delete().Where(catalog.UserID(userID), catalog.ID(item.ID), catalog.CatalogStateEQ(domain.CatalogStateDeleted), catalog.DeletedAtEQ(record.DeletedAt)).Exec(ctx)
				if deleteErr != nil {
					return fmt.Errorf("removing deleted catalog tree: %w", deleteErr)
				}
				if count != 1 {
					return &ent.NotFoundError{}
				}
			}
			n = 1
			if _, err := orm.Rule.Delete().Where(rule.UserID(userID), rule.RuleTypeEQ(domain.RuleTypeCatalog), rule.ObjectIDIn(objectIDs...)).Exec(ctx); err != nil {
				return fmt.Errorf("removing deleted catalog rules: %w", err)
			}
		}
		if err != nil {
			return fmt.Errorf("deleting object forever: %w", err)
		}
		if n != 1 {
			return &ent.NotFoundError{}
		}
		if _, err := orm.Pin.Delete().Where(pin.UserID(userID), pin.PinTypeEQ(kind.Pin()), pin.ObjectIDIn(objectIDs...)).Exec(ctx); err != nil {
			return fmt.Errorf("removing deleted object pins: %w", err)
		}
		return nil
	})
}

// EmptyTrash removes the user's current Trash without skipping rows as pages shrink.
func (r *TrashRepository) EmptyTrash(ctx context.Context, userID int) error {
	for {
		items, err := r.emptyBatch(ctx, userID)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return nil
		}
		for _, item := range items {
			if err := r.DeleteForever(ctx, userID, item.Kind, item.UUID); err != nil && !ent.IsNotFound(err) {
				return err
			}
		}
	}
}

// EmptyOlderThan removes deleted objects of every user whose deletion time is at or before the cutoff.
func (r *TrashRepository) EmptyOlderThan(ctx context.Context, cutoff time.Time) error {

	// Keyset batches advance even when a selected row was restored or deleted again.
	lastKind, lastID := "", 0
	for {
		targets, err := r.expiredBatch(ctx, cutoff, lastKind, lastID)
		if err != nil {
			return err
		}
		if len(targets) == 0 {
			return nil
		}
		for _, item := range targets {
			if err := r.deleteForever(ctx, item.userID, item.kind, item.uuid, &cutoff); err != nil && !ent.IsNotFound(err) {
				return err
			}
		}
		last := targets[len(targets)-1]
		lastKind, lastID = string(last.kind), last.id
	}
}

type expiredTarget struct {
	userID, id int
	kind       domain.TrashKind
	uuid       uuid.UUID
}

func (r *TrashRepository) expiredBatch(ctx context.Context, cutoff time.Time, lastKind string, lastID int) ([]expiredTarget, error) {
	const query = `WITH retained AS (
 SELECT id,user_id,uuid,document_type AS kind,deleted_at FROM documents WHERE document_type IN ('link','note') AND document_state='deleted' AND deleted_at IS NOT NULL
 UNION ALL SELECT id,user_id,uuid,'catalog',deleted_at FROM catalogs WHERE catalog_state='deleted' AND deleted_at IS NOT NULL
 UNION ALL SELECT id,user_id,uuid,'workpod',deleted_at FROM workpods WHERE workpod_state='deleted' AND deleted_at IS NOT NULL
 UNION ALL SELECT id,user_id,uuid,'workspace',deleted_at FROM workspaces WHERE workspace_state='deleted' AND deleted_at IS NOT NULL
 ), expired AS (SELECT *, ` + deletionInstantColumns + ` FROM retained)
 SELECT id,user_id,uuid,kind FROM expired
 WHERE (deleted_second<? OR (deleted_second=? AND deleted_nano<=?)) AND (kind>? OR (kind=? AND id>?))
 ORDER BY kind,id LIMIT ?`
	rows, err := r.orm.QueryContext(ctx, query, cutoff.Unix(), cutoff.Unix(), cutoff.Nanosecond(), lastKind, lastKind, lastID, domain.DocumentPageSize)
	if err != nil {
		return nil, fmt.Errorf("listing expired trash: %w", err)
	}
	defer rows.Close()
	var targets []expiredTarget
	for rows.Next() {
		var item expiredTarget
		if err := rows.Scan(&item.id, &item.userID, &item.uuid, &item.kind); err != nil {
			return nil, fmt.Errorf("reading expired target: %w", err)
		}
		targets = append(targets, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading expired trash: %w", err)
	}
	return targets, nil
}

func (r *TrashRepository) emptyBatch(ctx context.Context, userID int) ([]adapter.TrashItem, error) {
	rows, err := r.orm.QueryContext(ctx, trashRows+`SELECT uuid,kind FROM trash WHERE user_id=? ORDER BY deleted_second DESC,deleted_nano DESC,uuid LIMIT ?`, userID, domain.DocumentPageSize)
	if err != nil {
		return nil, fmt.Errorf("listing trash to empty: %w", err)
	}
	defer rows.Close()
	var items []adapter.TrashItem
	for rows.Next() {
		var item adapter.TrashItem
		if err := rows.Scan(&item.UUID, &item.Kind); err != nil {
			return nil, fmt.Errorf("reading trash target: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading trash targets: %w", err)
	}
	return items, nil
}
