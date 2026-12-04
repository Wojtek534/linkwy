package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/catalog"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// CatalogRepository reads and writes a user's tree and its memberships through Ent.
type CatalogRepository struct{ orm *ent.Client }

// NewCatalogRepository returns the catalog store on the given client.
func NewCatalogRepository(orm *ent.Client) *CatalogRepository { return &CatalogRepository{orm: orm} }

// catalogIn finds an active catalog for its owner, including inside a transaction.
func catalogIn(ctx context.Context, orm *ent.Client, userID int, id uuid.UUID) (*ent.Catalog, error) {
	record, err := orm.Catalog.Query().Where(catalog.UserID(userID), catalog.UUID(id), catalog.CatalogStateEQ(domain.CatalogStateActive)).WithTagLinks().Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting catalog %s: %w", id, err)
	}
	return record, nil
}

// GetCatalogByUUID returns an active catalog belonging to the user.
func (r *CatalogRepository) GetCatalogByUUID(ctx context.Context, userID int, id uuid.UUID) (*ent.Catalog, error) {
	return catalogIn(ctx, r.orm, userID, id)
}

func catalogParamsValid(params domain.CatalogParams) error {
	if err := (domain.IconParams{Icon: params.Icon}).Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(params.Name) == "" || len(params.Name) > 100 || !params.Color.IsValid() {
		return domain.NewValidationError("Give the catalog a name of at most 100 characters and choose a colour.")
	}
	return nil
}

// catalogTransaction rolls back any failed operation and commits the complete tree change together.
func (r *CatalogRepository) catalogTransaction(ctx context.Context, work func(*ent.Client) error) error {
	tx, err := r.orm.Tx(ctx)
	if err != nil {
		return fmt.Errorf("starting catalog change: %w", err)
	}
	if err := work(tx.Client()); err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			return fmt.Errorf("rolling back catalog change (%w): %w", err, rollbackErr)
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing catalog change: %w", err)
	}
	return nil
}

// CreateCatalog creates a catalog at the end of its siblings, refusing a sixth level.
func (r *CatalogRepository) CreateCatalog(ctx context.Context, userID int, params domain.CatalogParams) (*ent.Catalog, error) {
	if err := catalogParamsValid(params); err != nil {
		return nil, err
	}
	var created *ent.Catalog
	err := r.catalogTransaction(ctx, func(orm *ent.Client) error {
		level := 0
		var parentID *int
		if params.Parent != uuid.Nil {
			parent, err := catalogIn(ctx, orm, userID, params.Parent)
			if err != nil {
				return err
			}
			level, parentID = parent.Level+1, &parent.ID
		}
		if !domain.CatalogMoveFits(level, 0) {
			return domain.NewValidationError("A catalog tree has at most five levels.")
		}
		siblings := orm.Catalog.Query().Where(catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateActive))
		if parentID == nil {
			siblings.Where(catalog.ParentCatalogIDIsNil())
		} else {
			siblings.Where(catalog.ParentCatalogID(*parentID))
		}
		last, err := siblings.Order(ent.Desc(catalog.FieldOrder)).First(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return fmt.Errorf("reading catalog order: %w", err)
		}
		order := 0
		if last != nil {
			order = last.Order + 1
		}
		created, err = orm.Catalog.Create().SetUserID(userID).SetName(strings.TrimSpace(params.Name)).SetIcon(params.Icon).SetColor(params.Color).SetLevel(level).SetOrder(order).SetNillableParentCatalogID(parentID).Save(ctx)
		if err != nil {
			return fmt.Errorf("creating catalog: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created.Unwrap(), nil
}

// UpdateCatalog saves a catalog's name, colour and icon, leaving its parent to MoveCatalog.
func (r *CatalogRepository) UpdateCatalog(ctx context.Context, userID int, id uuid.UUID, params domain.CatalogParams) (*ent.Catalog, error) {
	record, err := r.GetCatalogByUUID(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if err := catalogParamsValid(params); err != nil {
		return nil, err
	}
	updated, err := record.Update().SetName(strings.TrimSpace(params.Name)).SetIcon(params.Icon).SetColor(params.Color).Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("updating catalog: %w", err)
	}
	return updated, nil
}

// ListChildren returns active children of the user's parent, or roots for a nil UUID.
func (r *CatalogRepository) ListChildren(ctx context.Context, userID int, parent uuid.UUID) ([]*ent.Catalog, error) {
	q := r.orm.Catalog.Query().Where(catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateActive))
	if parent == uuid.Nil {
		q.Where(catalog.ParentCatalogIDIsNil())
	} else {
		record, err := r.GetCatalogByUUID(ctx, userID, parent)
		if err != nil {
			return nil, err
		}
		q.Where(catalog.ParentCatalogID(record.ID))
	}
	records, err := q.Order(catalog.ByOrder(), catalog.ByName(), catalog.ByID()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing catalog children: %w", err)
	}
	return records, nil
}

// catalogSubtree walks only active rows belonging to the user, including the root.
func catalogSubtree(ctx context.Context, orm *ent.Client, userID int, root *ent.Catalog) ([]*ent.Catalog, error) {
	all, err := orm.Catalog.Query().Where(catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateActive)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading catalog tree: %w", err)
	}
	result := []*ent.Catalog{root}
	seen := map[int]bool{root.ID: true}
	for i := 0; i < len(result); i++ {
		for _, record := range all {
			if record.ParentCatalogID != nil && *record.ParentCatalogID == result[i].ID && !seen[record.ID] {
				result = append(result, record)
				seen[record.ID] = true
			}
		}
	}
	return result, nil
}

// MoveCatalog moves a subtree together, refusing cycles and levels beyond five.
func (r *CatalogRepository) MoveCatalog(ctx context.Context, userID int, id, parent uuid.UUID) error {
	return r.catalogTransaction(ctx, func(orm *ent.Client) error {
		root, err := catalogIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		tree, err := catalogSubtree(ctx, orm, userID, root)
		if err != nil {
			return err
		}
		level, height := 0, 0
		var parentID *int
		if parent != uuid.Nil {
			target, err := catalogIn(ctx, orm, userID, parent)
			if err != nil {
				return err
			}
			level, parentID = target.Level+1, &target.ID
		}
		for _, record := range tree {
			if parentID != nil && record.ID == *parentID {
				return domain.NewValidationError("A catalog cannot move under itself or its children.")
			}
			height = max(height, record.Level-root.Level)
		}
		if !domain.CatalogMoveFits(level, height) {
			return domain.NewValidationError("The whole catalog tree must fit within five levels.")
		}
		delta := level - root.Level
		for _, record := range tree {
			update := orm.Catalog.Update().Where(catalog.ID(record.ID), catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateActive)).SetLevel(record.Level + delta)
			if record.ID == root.ID {
				if parentID == nil {
					update.ClearParentCatalogID()
				} else {
					update.SetParentCatalogID(*parentID)
				}
			}
			if _, err := update.Save(ctx); err != nil {
				return fmt.Errorf("moving catalog tree: %w", err)
			}
		}
		return nil
	})
}

// OrderCatalogs saves a complete permutation of one parent's children atomically.
func (r *CatalogRepository) OrderCatalogs(ctx context.Context, userID int, parent uuid.UUID, ids []uuid.UUID) error {
	return r.catalogTransaction(ctx, func(orm *ent.Client) error {
		children, err := NewCatalogRepository(orm).ListChildren(ctx, userID, parent)
		if err != nil {
			return err
		}
		owned := make(map[uuid.UUID]int, len(children))
		for _, child := range children {
			owned[child.UUID] = child.ID
		}
		for _, id := range ids {
			if _, ok := owned[id]; !ok {
				return &ent.NotFoundError{}
			}
		}
		if len(ids) != len(children) {
			return domain.NewValidationError("Order every catalog under the same parent.")
		}
		for order, id := range ids {
			row, ok := owned[id]
			if !ok {
				return &ent.NotFoundError{}
			}
			delete(owned, id)
			if _, err := orm.Catalog.Update().Where(catalog.ID(row), catalog.UserID(userID)).SetOrder(order).Save(ctx); err != nil {
				return fmt.Errorf("ordering catalogs: %w", err)
			}
		}
		return nil
	})
}

// MarkCatalogDeleted marks the entire subtree; documents remain in the library.
func (r *CatalogRepository) MarkCatalogDeleted(ctx context.Context, userID int, id uuid.UUID) error {
	return r.catalogTransaction(ctx, func(orm *ent.Client) error {
		root, err := catalogIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		tree, err := catalogSubtree(ctx, orm, userID, root)
		if err != nil {
			return err
		}
		ids := make([]int, 0, len(tree))
		for _, record := range tree {
			ids = append(ids, record.ID)
		}
		if _, err := orm.Catalog.Update().Where(catalog.IDIn(ids...), catalog.UserID(userID)).SetCatalogState(domain.CatalogStateDeleted).SetDeletedAt(time.Now()).Save(ctx); err != nil {
			return fmt.Errorf("deleting catalog tree: %w", err)
		}
		return nil
	})
}
