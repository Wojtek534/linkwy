package adapter

import (
	"context"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// DocumentRepository is what handlers and services may ask of the store of links and notes. Every method takes
// the user, and none reaches another user's document or one that waits in the Trash.
type DocumentRepository interface {
	// RecentDocuments returns bounded live recent additions or used links.
	RecentDocuments(context.Context, int, domain.DocumentSort, int) ([]*ent.Document, error)
	// ListLinkIDs snapshots eligible link identities for mutation-safe bulk work.
	ListLinkIDs(context.Context, int) ([]uuid.UUID, error)
	// CreateNote saves a note with version one.
	CreateNote(context.Context, int, domain.NoteParams) (*ent.Document, error)
	// SaveNote conditionally saves a note and advances its version.
	SaveNote(context.Context, int, uuid.UUID, int, string, string) (*ent.Document, error)
	// CreateLink saves a link that waits for its page to be fetched; domain.ErrLinkExists where its user has
	// the address already.
	CreateLink(ctx context.Context, userID int, params domain.LinkCreateParams) (*ent.Document, error)
	// MatchingIDs returns a snapshot of every owned document in a filter.
	MatchingIDs(context.Context, int, domain.DocumentFilter) ([]uuid.UUID, error)
	// GetDocuments returns one page of the list the filter names.
	GetDocuments(ctx context.Context, userID int, filter domain.DocumentFilter) ([]*ent.Document, error)
	// CountDocuments returns how many links and notes the filter's list holds, its type and page aside.
	CountDocuments(ctx context.Context, userID int, filter domain.DocumentFilter) (domain.DocumentCounts, error)
	// GetDocumentByUUID returns the user's document of that UUID and type.
	GetDocumentByUUID(ctx context.Context, userID int, id uuid.UUID, documentType domain.DocumentType) (*ent.Document, error)
	// UpdateLink writes the words its user gave a link, which a later fetch then leaves alone.
	UpdateLink(ctx context.Context, userID int, id uuid.UUID, params domain.LinkUpdateParams) (*ent.Document, error)
	// SetFetched ends a link's wait: with what its page said, where its user has not written over it.
	SetFetched(ctx context.Context, userID int, id uuid.UUID, facts domain.LinkFacts) error
	// SetPageCopy replaces the Markdown of one owned live link.
	SetPageCopy(ctx context.Context, userID int, id uuid.UUID, markdown string) error
	// MarkProcessing sets the user's links among ids to wait for their page again, and returns those it set.
	MarkProcessing(ctx context.Context, userID int, ids []uuid.UUID) ([]uuid.UUID, error)
	// HasSite reports whether the user has a live link on the site.
	HasSite(ctx context.Context, userID int, site string) (bool, error)
	// MarkUsed records that a link was opened now.
	MarkUsed(ctx context.Context, userID int, id uuid.UUID) error
	// MarkDeleted moves the user's documents among ids to the Trash, and returns how many it moved.
	MarkDeleted(ctx context.Context, userID int, ids []uuid.UUID) (int, error)
}
