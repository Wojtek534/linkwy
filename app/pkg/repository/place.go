package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/catalog"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/ent/tag"
	"github.com/wojtek534/linkwy/app/ent/workpod"
	"github.com/wojtek534/linkwy/app/ent/workpodtoworkspace"
	"github.com/wojtek534/linkwy/app/ent/workspace"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// PlaceRepository reads, through Ent, the places a user's sidebar lists and the object a page is about.
type PlaceRepository struct {
	orm *ent.Client
}

// NewPlaceRepository returns a PlaceRepository on the given client.
func NewPlaceRepository(orm *ent.Client) *PlaceRepository {
	return &PlaceRepository{orm: orm}
}

// ListCatalogs returns the user's catalogs that are not in the Trash: a level after the one above it, and
// each level in its order, then by name.
func (r *PlaceRepository) ListCatalogs(ctx context.Context, userID int) ([]*ent.Catalog, error) {
	catalogs, err := r.orm.Catalog.Query().
		Where(catalog.UserID(userID), catalog.CatalogStateEQ(domain.CatalogStateActive)).
		Order(catalog.ByLevel(), catalog.ByOrder(), catalog.ByName(), catalog.ByID()).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the catalogs of user %d: %w", userID, err)
	}
	return catalogs, nil
}

// ListWorkspaces returns the user's workspaces that are not in the Trash, in their order, then by name; each
// carries the cards of its workpods that are not in the Trash either, in the board's order.
func (r *PlaceRepository) ListWorkspaces(ctx context.Context, userID int) ([]*ent.Workspace, error) {
	workspaces, err := r.orm.Workspace.Query().
		Where(workspace.UserID(userID), workspace.WorkspaceStateEQ(domain.WorkspaceStateActive)).
		WithWorkpodLinks(func(q *ent.WorkpodToWorkspaceQuery) {
			q.Where(workpodtoworkspace.HasWorkpodWith(workpod.UserID(userID), workpod.WorkpodStateEQ(domain.WorkpodStateActive))).
				Order(workpodtoworkspace.ByOrder(), workpodtoworkspace.ByID()).
				WithWorkpod()
		}).
		Order(workspace.ByOrder(), workspace.ByName(), workspace.ByID()).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the workspaces of user %d: %w", userID, err)
	}
	return workspaces, nil
}

// ListTags returns the user's tags in their order, then by name.
func (r *PlaceRepository) ListTags(ctx context.Context, userID int) ([]*ent.Tag, error) {
	tags, err := r.orm.Tag.Query().
		Where(tag.UserID(userID)).
		Order(tag.ByOrder(), tag.ByName(), tag.ByID()).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the tags of user %d: %w", userID, err)
	}
	return tags, nil
}

// GetWorkpodByUUID returns the user's workpod of that UUID; its error wraps Ent's not-found error when the
// user has none, or it waits in the Trash.
func (r *PlaceRepository) GetWorkpodByUUID(ctx context.Context, userID int, id uuid.UUID) (*ent.Workpod, error) {
	record, err := r.orm.Workpod.Query().
		Where(workpod.UUID(id), workpod.UserID(userID), workpod.WorkpodStateEQ(domain.WorkpodStateActive)).
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting workpod %s: %w", id, err)
	}
	return record, nil
}

// GetDocumentByUUID returns the user's document of that UUID and type; its error wraps Ent's not-found error
// when the user has none, it is of another type, or it waits in the Trash.
func (r *PlaceRepository) GetDocumentByUUID(ctx context.Context, userID int, id uuid.UUID, documentType domain.DocumentType) (*ent.Document, error) {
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
