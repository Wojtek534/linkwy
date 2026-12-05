package adapter

import (
	"context"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// TransferRepository reads portable live content for its owning user alone.
type TransferRepository interface {
	ExportLinks(context.Context, int) (domain.LinksFile, error)
	ExportNotes(context.Context, int) (domain.NotesFile, error)
	ExportCatalogs(context.Context, int) (domain.CatalogsFile, error)
	ExportWorkpod(context.Context, int, uuid.UUID) (domain.WorkpodFile, error)
	SavedAddresses(context.Context, int, []string) (map[string]uuid.UUID, error)
}
