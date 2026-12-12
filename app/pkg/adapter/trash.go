package adapter

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// TrashItem is one owned deleted object and its deletion day; headers never appear here.
type TrashItem struct {
	UUID      uuid.UUID
	Kind      domain.TrashKind
	Name      string
	DeletedAt time.Time
}

// TrashPage is the requested page with the full count for pagination and confirmation.
type TrashPage struct {
	Items []TrashItem
	Total int
	Page  int
}

// TrashRepository restores and permanently removes only deleted owned objects.
type TrashRepository interface {
	GetDeleted(context.Context, int, domain.TrashKind, uuid.UUID) (TrashItem, error)
	ListTrash(context.Context, int, int) (TrashPage, error)
	MoveDocuments(context.Context, int, []uuid.UUID) ([]uuid.UUID, error)
	RestoreDocuments(context.Context, int, []uuid.UUID) error
	Restore(context.Context, int, domain.TrashKind, uuid.UUID) error
	DeleteForever(context.Context, int, domain.TrashKind, uuid.UUID) error
	EmptyTrash(context.Context, int) error
	EmptyOlderThan(context.Context, time.Time) error
}
