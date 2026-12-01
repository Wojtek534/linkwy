package adapter

import (
	"context"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// PlaceRepository is what the shell may ask of a user's library: the places its sidebar lists, and the object
// a page is about. Every answer holds the user's own objects alone, and none that waits in the Trash.
type PlaceRepository interface {
	// ListCatalogs returns the user's catalogs, a level after the one above it, each level in its order.
	ListCatalogs(ctx context.Context, userID int) ([]*ent.Catalog, error)
	// ListWorkspaces returns the user's workspaces in their order, each with its workpods' cards in theirs.
	ListWorkspaces(ctx context.Context, userID int) ([]*ent.Workspace, error)
	// ListTags returns the user's tags in their order.
	ListTags(ctx context.Context, userID int) ([]*ent.Tag, error)
	// GetWorkpodByUUID returns the user's workpod of that UUID.
	GetWorkpodByUUID(ctx context.Context, userID int, id uuid.UUID) (*ent.Workpod, error)
	// GetDocumentByUUID returns the user's document of that UUID and type.
	GetDocumentByUUID(ctx context.Context, userID int, id uuid.UUID, documentType domain.DocumentType) (*ent.Document, error)
}
