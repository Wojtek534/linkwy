package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/catalog"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/ent/workpod"
	"github.com/wojtek534/linkwy/app/ent/workspace"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// TrashRepository reads deleted records and performs conditional lifecycle transitions.
type TrashRepository struct{ orm *ent.Client }

// NewTrashRepository returns the Trash store on the given client.
func NewTrashRepository(orm *ent.Client) *TrashRepository { return &TrashRepository{orm: orm} }

type trashRecord struct {
	adapter.TrashItem
	ID      int
	Address string
	Catalog *ent.Catalog
}

func trashIn(ctx context.Context, orm *ent.Client, userID int, kind domain.TrashKind, id uuid.UUID) (trashRecord, error) {
	var record trashRecord
	switch kind {
	case domain.TrashKindLink, domain.TrashKindNote:
		item, err := orm.Document.Query().Where(document.UserID(userID), document.UUID(id), document.DocumentTypeEQ(domain.DocumentType(kind)), document.DocumentStateEQ(domain.DocumentStateDeleted), document.DeletedAtNotNil()).Select(document.FieldID, document.FieldUUID, document.FieldDocumentType, document.FieldTitle, document.FieldURL, document.FieldDeletedAt).Only(ctx)
		if err != nil {
			return record, fmt.Errorf("getting deleted document: %w", err)
		}
		record = trashRecord{TrashItem: adapter.TrashItem{UUID: id, Kind: kind, Name: deletedDocumentName(item), DeletedAt: *item.DeletedAt}, ID: item.ID, Address: item.URL}
	case domain.TrashKindCatalog:
		item, err := orm.Catalog.Query().Where(catalog.UserID(userID), catalog.UUID(id), catalog.CatalogStateEQ(domain.CatalogStateDeleted), catalog.DeletedAtNotNil()).Only(ctx)
		if err != nil {
			return record, fmt.Errorf("getting deleted catalog: %w", err)
		}
		record = trashRecord{TrashItem: adapter.TrashItem{UUID: id, Kind: kind, Name: item.Name, DeletedAt: *item.DeletedAt}, ID: item.ID, Catalog: item}
	case domain.TrashKindWorkpod:
		item, err := orm.Workpod.Query().Where(workpod.UserID(userID), workpod.UUID(id), workpod.WorkpodStateEQ(domain.WorkpodStateDeleted), workpod.DeletedAtNotNil()).Only(ctx)
		if err != nil {
			return record, fmt.Errorf("getting deleted workpod: %w", err)
		}
		record = trashRecord{TrashItem: adapter.TrashItem{UUID: id, Kind: kind, Name: item.Name, DeletedAt: *item.DeletedAt}, ID: item.ID}
	case domain.TrashKindWorkspace:
		item, err := orm.Workspace.Query().Where(workspace.UserID(userID), workspace.UUID(id), workspace.WorkspaceStateEQ(domain.WorkspaceStateDeleted), workspace.DeletedAtNotNil()).Only(ctx)
		if err != nil {
			return record, fmt.Errorf("getting deleted workspace: %w", err)
		}
		record = trashRecord{TrashItem: adapter.TrashItem{UUID: id, Kind: kind, Name: item.Name, DeletedAt: *item.DeletedAt}, ID: item.ID}
	default:
		return record, &ent.NotFoundError{}
	}
	return record, nil
}

// Restore atomically transitions a deleted object; a losing repeated or raced request changes nothing.
func (r *TrashRepository) Restore(ctx context.Context, userID int, kind domain.TrashKind, id uuid.UUID) error {
	return NewWorkspaceRepository(r.orm).change(ctx, func(orm *ent.Client) error {
		return restoreOne(ctx, orm, userID, kind, id)
	})
}

func restoreOne(ctx context.Context, orm *ent.Client, userID int, kind domain.TrashKind, id uuid.UUID) error {
	record, err := trashIn(ctx, orm, userID, kind, id)
	if err != nil {
		return err
	}
	n := 0
	switch kind {
	case domain.TrashKindLink, domain.TrashKindNote:
		if kind == domain.TrashKindLink {

			exists, readErr := orm.Document.Query().Where(document.UserID(userID), document.DocumentTypeEQ(domain.DocumentTypeLink), document.URL(record.Address), document.DocumentStateNEQ(domain.DocumentStateDeleted)).Exist(ctx)
			if readErr != nil {
				return fmt.Errorf("checking restored link address: %w", readErr)
			}
			if exists {
				return domain.ErrLinkExists
			}
		}
		n, err = orm.Document.Update().Where(document.UserID(userID), document.ID(record.ID), document.DocumentStateEQ(domain.DocumentStateDeleted)).SetDocumentState(domain.DocumentStateActive).ClearDeletedAt().Save(ctx)
	case domain.TrashKindWorkpod:
		n, err = orm.Workpod.Update().Where(workpod.UserID(userID), workpod.ID(record.ID), workpod.WorkpodStateEQ(domain.WorkpodStateDeleted)).SetWorkpodState(domain.WorkpodStateActive).ClearDeletedAt().Save(ctx)
	case domain.TrashKindWorkspace:
		n, err = orm.Workspace.Update().Where(workspace.UserID(userID), workspace.ID(record.ID), workspace.WorkspaceStateEQ(domain.WorkspaceStateDeleted)).SetWorkspaceState(domain.WorkspaceStateActive).ClearDeletedAt().Save(ctx)
	case domain.TrashKindCatalog:
		return restoreCatalog(ctx, orm, userID, record)
	}
	if err != nil {
		return fmt.Errorf("restoring deleted object: %w", err)
	}
	if n != 1 {
		return &ent.NotFoundError{}
	}
	return nil
}

// MoveDocuments returns exactly the live, owned rows moved by this transaction.
func (r *TrashRepository) MoveDocuments(ctx context.Context, userID int, ids []uuid.UUID) ([]uuid.UUID, error) {
	var moved []uuid.UUID
	err := NewWorkspaceRepository(r.orm).change(ctx, func(orm *ent.Client) error {
		rows, err := orm.Document.Query().Where(document.UserID(userID), document.UUIDIn(ids...), document.DocumentTypeIn(domain.DocumentTypeLink, domain.DocumentTypeNote), document.DocumentStateNEQ(domain.DocumentStateDeleted)).Select(document.FieldUUID).All(ctx)
		if err != nil {
			return err
		}
		for _, row := range rows {
			moved = append(moved, row.UUID)
		}
		n, err := NewDocumentRepository(orm).MarkDeleted(ctx, userID, moved)
		if err == nil && n != len(moved) {
			return &ent.NotFoundError{}
		}
		return err
	})
	return moved, err
}

// RestoreDocuments rolls the entire selection back if any row cannot be restored.
func (r *TrashRepository) RestoreDocuments(ctx context.Context, userID int, ids []uuid.UUID) error {
	return NewWorkspaceRepository(r.orm).change(ctx, func(orm *ent.Client) error {
		for _, id := range ids {
			item, err := orm.Document.Query().Where(document.UserID(userID), document.UUID(id), document.DocumentTypeIn(domain.DocumentTypeLink, domain.DocumentTypeNote)).Select(document.FieldDocumentType).Only(ctx)
			if err != nil {
				return err
			}
			if err := restoreOne(ctx, orm, userID, domain.TrashKind(item.DocumentType), id); err != nil {
				return err
			}
		}
		return nil
	})
}

func deletedCatalogTree(ctx context.Context, orm *ent.Client, userID int, root trashRecord) ([]*ent.Catalog, error) {
	all, err := orm.Catalog.Query().Where(catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateDeleted), catalog.DeletedAtEQ(root.DeletedAt)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading deleted catalog tree: %w", err)
	}
	result := []*ent.Catalog{root.Catalog}
	seen := map[int]bool{root.ID: true}
	for i := 0; i < len(result); i++ {
		for _, item := range all {
			if item.ParentCatalogID != nil && *item.ParentCatalogID == result[i].ID && !seen[item.ID] {
				result = append(result, item)
				seen[item.ID] = true
			}
		}
	}
	return result, nil
}

func restoreCatalog(ctx context.Context, orm *ent.Client, userID int, root trashRecord) error {
	tree, err := deletedCatalogTree(ctx, orm, userID, root)
	if err != nil {
		return err
	}
	level := 0
	var parentID *int
	if root.Catalog.ParentCatalogID != nil {
		parent, err := orm.Catalog.Query().Where(catalog.UserID(userID), catalog.ID(*root.Catalog.ParentCatalogID), catalog.CatalogStateEQ(domain.CatalogStateActive)).Only(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return fmt.Errorf("reading restored catalog parent: %w", err)
		}
		if parent != nil {
			parentID = &parent.ID
			level = parent.Level + 1
		}
	}
	height := 0
	for _, item := range tree {
		height = max(height, item.Level-root.Catalog.Level)
	}
	if !domain.CatalogMoveFits(level, height) {
		parentID = nil
		level = 0
	}
	for _, item := range tree {
		update := orm.Catalog.Update().Where(catalog.UserID(userID), catalog.ID(item.ID), catalog.CatalogStateEQ(domain.CatalogStateDeleted), catalog.DeletedAtEQ(root.DeletedAt)).SetCatalogState(domain.CatalogStateActive).ClearDeletedAt().SetLevel(item.Level - root.Catalog.Level + level)
		if item.ID == root.ID {
			if parentID == nil {
				update.ClearParentCatalogID()
			} else {
				update.SetParentCatalogID(*parentID)
			}
		}
		n, err := update.Save(ctx)
		if err != nil {
			return fmt.Errorf("restoring catalog tree: %w", err)
		}
		if n != 1 {
			return &ent.NotFoundError{}
		}
	}
	return nil
}

func deletedDocumentName(item *ent.Document) string {
	if item.Title != "" {
		return item.Title
	}
	if item.DocumentType == domain.DocumentTypeLink {
		return item.URL
	}
	return "Untitled note"
}
