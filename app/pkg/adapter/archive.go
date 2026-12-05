package adapter

import (
	"context"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// ArchiveRepository is what the archive's service may ask of the store: an account's whole library read
// as one archive, and one archive written as an account's library.
type ArchiveRepository interface {
	// ExportLibrary returns the account's library as an archive's records: every object, live and in the
	// Trash, what the account chose, and the icons of its links' sites.
	ExportLibrary(ctx context.Context, userID int) (*domain.Archive, error)
	// LibraryEmpty reports whether the account holds no object at all, in the Trash or out of it.
	LibraryEmpty(ctx context.Context, userID int) (bool, error)
	// ImportLibrary writes the archive as the account's library; it fails with domain.ErrLibraryNotEmpty
	// where the account holds anything and the import does not replace it.
	ImportLibrary(ctx context.Context, userID int, archive *domain.Archive, options domain.ArchiveImport) (domain.ArchiveImported, error)
}
