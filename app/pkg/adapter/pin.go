package adapter

import (
	"context"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// PinnedObject is a live owned pin target, with its document where it is a link or note.
type PinnedObject struct {
	PinUUID      uuid.UUID
	SidebarOrder int
	ID           int
	UUID         uuid.UUID
	Kind         domain.PinType
	Name         string
	Color        string
	Icon         string
	Document     *ent.Document
}

// PinRepository manages owned pins and dashboard group preferences.
type PinRepository interface {
	OrderSidebarPins(context.Context, int, []uuid.UUID) error
	Pin(context.Context, int, domain.PinType, uuid.UUID) error
	Unpin(context.Context, int, domain.PinType, uuid.UUID) error
	IsPinned(context.Context, int, domain.PinType, uuid.UUID) (bool, error)
	PinStates(context.Context, int) (map[domain.PinType]map[uuid.UUID]bool, error)
	PinnedDocuments(context.Context, int, domain.PinType, int) ([]*ent.Document, error)
	ListPinned(context.Context, int, domain.PinType) ([]PinnedObject, error)
	GetDashboard(context.Context, int) ([]domain.DashboardGroup, error)
	UpdateDashboardGroup(context.Context, int, domain.PinType, *bool, int) error
	SaveDashboard(context.Context, int, []domain.DashboardGroup) error
}
