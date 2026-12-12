package adapter

import (
	"context"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// BoardCard is a card's configuration and visible ordered lines, with the remaining count.
type BoardCard struct {
	Card  *ent.WorkpodToWorkspace
	Lines []*ent.DocumentToWorkpod
	More  int
	Total int
}

// WorkspaceRepository manages owned boards and their ordered cards.
type WorkspaceRepository interface {
	CreateWorkspace(context.Context, int, domain.WorkspaceParams) (*ent.Workspace, error)
	UpdateWorkspace(context.Context, int, uuid.UUID, domain.WorkspaceParams) (*ent.Workspace, error)
	GetWorkspaceByUUID(context.Context, int, uuid.UUID) (*ent.Workspace, error)
	OrderWorkspaces(context.Context, int, []uuid.UUID) error
	MarkWorkspaceDeleted(context.Context, int, uuid.UUID) error
	ListCards(context.Context, int, uuid.UUID) ([]*ent.WorkpodToWorkspace, error)
	GetBoard(context.Context, int, uuid.UUID) ([]BoardCard, error)
	CreateWorkpodCard(context.Context, int, uuid.UUID, domain.WorkpodParams) error
	AddCard(context.Context, int, uuid.UUID, ...uuid.UUID) error
	UpdateCard(context.Context, int, uuid.UUID, uuid.UUID, domain.CardParams) error
	RemoveCard(context.Context, int, uuid.UUID, uuid.UUID) error
	OrderCards(context.Context, int, uuid.UUID, []uuid.UUID) error
}
