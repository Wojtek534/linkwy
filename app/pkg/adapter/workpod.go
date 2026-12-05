package adapter

import (
	"context"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// WorkpodRepository manages owned workpods, their ordered lines and tags.
type WorkpodRepository interface {
	CreateWorkpod(context.Context, int, domain.WorkpodParams) (*ent.Workpod, error)
	UpdateWorkpod(context.Context, int, uuid.UUID, domain.WorkpodParams) (*ent.Workpod, error)
	MarkWorkpodDeleted(context.Context, int, uuid.UUID) error
	WorkpodChoices(context.Context, int) ([]*ent.Workpod, error)
	ListWorkpods(context.Context, int) ([]*ent.Workpod, error)
	ListLines(context.Context, int, uuid.UUID) ([]*ent.DocumentToWorkpod, error)
	AddDocuments(context.Context, int, uuid.UUID, []uuid.UUID) error
	AddHeader(context.Context, int, uuid.UUID, domain.HeaderParams) (*ent.Document, error)
	UpdateHeader(context.Context, int, uuid.UUID, uuid.UUID, domain.HeaderParams) error
	RemoveLine(context.Context, int, uuid.UUID, uuid.UUID) error
	OrderLines(context.Context, int, uuid.UUID, []uuid.UUID) error
	ListWorkpodsOfDocument(context.Context, int, uuid.UUID) ([]*ent.Workpod, error)
	SetDocumentWorkpods(context.Context, int, uuid.UUID, []uuid.UUID) error
	SetWorkpodTags(context.Context, int, uuid.UUID, []uuid.UUID) error
}
