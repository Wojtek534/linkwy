package adapter

import (
	"context"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// CatalogRepository files a user's documents in a tree of catalogs.
type CatalogRepository interface {
	CatalogContents(context.Context, int, []int) (map[int]CatalogContents, error)
	RemoveDocuments(context.Context, int, uuid.UUID, []uuid.UUID) error
	SetDocumentCatalogs(context.Context, int, uuid.UUID, []uuid.UUID) error
	CountDocumentsInCatalogs(context.Context, int, []int) (int, error)
	CreateCatalog(context.Context, int, domain.CatalogParams) (*ent.Catalog, error)
	UpdateCatalog(context.Context, int, uuid.UUID, domain.CatalogParams) (*ent.Catalog, error)
	GetCatalogByUUID(context.Context, int, uuid.UUID) (*ent.Catalog, error)
	ListChildren(context.Context, int, uuid.UUID) ([]*ent.Catalog, error)
	MoveCatalog(context.Context, int, uuid.UUID, uuid.UUID) error
	OrderCatalogs(context.Context, int, uuid.UUID, []uuid.UUID) error
	MarkCatalogDeleted(context.Context, int, uuid.UUID) error
	AddDocuments(context.Context, int, uuid.UUID, []uuid.UUID) error
	RemoveDocument(context.Context, int, uuid.UUID, uuid.UUID) error
	ListCatalogsOfDocument(context.Context, int, uuid.UUID) ([]*ent.Catalog, error)
	SetCatalogTags(context.Context, int, uuid.UUID, []uuid.UUID) error
}

// CatalogContents counts only immediate children of an active catalog.
type CatalogContents struct{ Catalogs, Links, Notes int }
