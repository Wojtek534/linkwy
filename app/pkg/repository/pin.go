package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/catalog"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/ent/pin"
	"github.com/wojtek534/linkwy/app/ent/workpod"
	"github.com/wojtek534/linkwy/app/ent/workspace"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// PinRepository keeps pins and group preferences, scoped to their owner.
type PinRepository struct{ orm *ent.Client }

// NewPinRepository returns the pin store on the given client.
func NewPinRepository(orm *ent.Client) *PinRepository { return &PinRepository{orm: orm} }

func pinObjectID(ctx context.Context, orm *ent.Client, userID int, kind domain.PinType, id uuid.UUID) (int, error) {
	switch kind {
	case domain.PinTypeLink, domain.PinTypeNote:
		record, err := orm.Document.Query().Where(document.UserID(userID), document.UUID(id), document.DocumentTypeEQ(domain.DocumentType(kind)), document.DocumentStateNEQ(domain.DocumentStateDeleted)).Only(ctx)
		if err != nil {
			return 0, fmt.Errorf("getting pin document: %w", err)
		}
		return record.ID, nil
	case domain.PinTypeCatalog:
		record, err := catalogIn(ctx, orm, userID, id)
		if err != nil {
			return 0, err
		}
		return record.ID, nil
	case domain.PinTypeWorkpod:
		record, err := workpodIn(ctx, orm, userID, id)
		if err != nil {
			return 0, err
		}
		return record.ID, nil
	case domain.PinTypeWorkspace:
		record, err := workspaceIn(ctx, orm, userID, id)
		if err != nil {
			return 0, err
		}
		return record.ID, nil
	default:
		return 0, &ent.NotFoundError{}
	}
}

// Pin inserts a pin once; the unique constraint makes a repeated press harmless.
func (r *PinRepository) Pin(ctx context.Context, userID int, kind domain.PinType, id uuid.UUID) error {
	return NewWorkspaceRepository(r.orm).change(ctx, func(orm *ent.Client) error {
		objectID, err := pinObjectID(ctx, orm, userID, kind, id)
		if err != nil {
			return err
		}
		_, err = orm.Pin.Create().SetUserID(userID).SetPinType(kind).SetObjectID(objectID).Save(ctx)
		if ent.IsConstraintError(err) {
			exists, readErr := orm.Pin.Query().Where(pin.UserID(userID), pin.PinTypeEQ(kind), pin.ObjectID(objectID), pin.PinTargetEQ(domain.PinTargetDashboard)).Exist(ctx)
			if readErr != nil {
				return fmt.Errorf("checking repeated pin: %w", readErr)
			}
			if exists {
				return nil
			}
		}
		if err != nil {
			return fmt.Errorf("pinning object: %w", err)
		}
		return nil
	})
}

// Unpin conditionally removes only the owned target's pin, and is safe to repeat.
func (r *PinRepository) Unpin(ctx context.Context, userID int, kind domain.PinType, id uuid.UUID) error {
	objectID, err := pinObjectID(ctx, r.orm, userID, kind, id)
	if err != nil {
		return err
	}
	if _, err := r.orm.Pin.Delete().Where(pin.UserID(userID), pin.PinTypeEQ(kind), pin.ObjectID(objectID), pin.PinTargetEQ(domain.PinTargetDashboard)).Exec(ctx); err != nil {
		return fmt.Errorf("unpinning object: %w", err)
	}
	return nil
}

// IsPinned reports whether the owned live object has a pin.
func (r *PinRepository) IsPinned(ctx context.Context, userID int, kind domain.PinType, id uuid.UUID) (bool, error) {
	objectID, err := pinObjectID(ctx, r.orm, userID, kind, id)
	if err != nil {
		return false, err
	}
	exists, err := r.orm.Pin.Query().Where(pin.UserID(userID), pin.PinTypeEQ(kind), pin.ObjectID(objectID), pin.PinTargetEQ(domain.PinTargetDashboard)).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("checking pin: %w", err)
	}
	return exists, nil
}

// ListPinned lists live owned objects in pin creation order, omitting deleted and dangling targets.
func (r *PinRepository) ListPinned(ctx context.Context, userID int, kind domain.PinType) ([]adapter.PinnedObject, error) {
	if !kind.IsValid() {
		return nil, &ent.NotFoundError{}
	}
	pins, err := r.orm.Pin.Query().Where(pin.UserID(userID), pin.PinTypeEQ(kind), pin.PinTargetEQ(domain.PinTargetDashboard)).Order(pin.ByCreatedAt(), pin.ByID()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing pins: %w", err)
	}
	if len(pins) == 0 {
		return []adapter.PinnedObject{}, nil
	}
	ids := make([]int, 0, len(pins))
	for _, p := range pins {
		ids = append(ids, p.ObjectID)
	}
	objects := map[int]adapter.PinnedObject{}
	switch kind {
	case domain.PinTypeLink, domain.PinTypeNote:
		records, err := r.orm.Document.Query().Where(document.UserID(userID), document.IDIn(ids...), document.DocumentTypeEQ(domain.DocumentType(kind)), document.DocumentStateNEQ(domain.DocumentStateDeleted)).All(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing pinned documents: %w", err)
		}
		for _, record := range records {
			objects[record.ID] = adapter.PinnedObject{ID: record.ID, UUID: record.UUID, Kind: kind, Name: record.Title, Document: record}
		}
	case domain.PinTypeCatalog:
		records, err := r.orm.Catalog.Query().Where(catalog.UserID(userID), catalog.IDIn(ids...), catalog.CatalogStateEQ(domain.CatalogStateActive)).All(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing pinned catalogs: %w", err)
		}
		for _, record := range records {
			objects[record.ID] = adapter.PinnedObject{ID: record.ID, UUID: record.UUID, Kind: kind, Name: record.Name, Color: string(record.Color), Icon: record.Icon}
		}
	case domain.PinTypeWorkpod:
		records, err := r.orm.Workpod.Query().Where(workpod.UserID(userID), workpod.IDIn(ids...), workpod.WorkpodStateEQ(domain.WorkpodStateActive)).All(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing pinned workpods: %w", err)
		}
		for _, record := range records {
			objects[record.ID] = adapter.PinnedObject{ID: record.ID, UUID: record.UUID, Kind: kind, Name: record.Name, Color: string(record.Color), Icon: record.Icon}
		}
	case domain.PinTypeWorkspace:
		records, err := r.orm.Workspace.Query().Where(workspace.UserID(userID), workspace.IDIn(ids...), workspace.WorkspaceStateEQ(domain.WorkspaceStateActive)).All(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing pinned workspaces: %w", err)
		}
		for _, record := range records {
			objects[record.ID] = adapter.PinnedObject{ID: record.ID, UUID: record.UUID, Kind: kind, Name: record.Name, Color: string(record.Color), Icon: record.Icon}
		}
	}
	result := make([]adapter.PinnedObject, 0, len(pins))
	for _, p := range pins {
		if object, ok := objects[p.ObjectID]; ok {
			object.PinUUID, object.SidebarOrder = p.UUID, p.SidebarOrder
			result = append(result, object)
		}
	}
	return result, nil
}

// OrderSidebarPins saves a cross-group sidebar order without changing Dashboard groups.
func (r *PinRepository) OrderSidebarPins(ctx context.Context, userID int, ids []uuid.UUID) error {
	tx, err := r.orm.Tx(ctx)
	if err != nil {
		return fmt.Errorf("starting pin order: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for i, id := range ids {
		n, err := tx.Pin.Update().Where(pin.UserID(userID), pin.UUID(id), pin.PinTargetEQ(domain.PinTargetDashboard)).SetSidebarOrder(i + 1).Save(ctx)
		if err != nil {
			return fmt.Errorf("ordering pins: %w", err)
		}
		if n != 1 {
			return &ent.NotFoundError{}
		}
	}
	return tx.Commit()
}
