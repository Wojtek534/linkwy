package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/workpod"
	"github.com/wojtek534/linkwy/app/ent/workpodtoworkspace"
	"github.com/wojtek534/linkwy/app/ent/workspace"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// WorkpodRepository stores a user's ordered collections and their memberships.
type WorkpodRepository struct{ orm *ent.Client }

// NewWorkpodRepository returns the workpod store on the given client.
func NewWorkpodRepository(orm *ent.Client) *WorkpodRepository { return &WorkpodRepository{orm: orm} }

func workpodIn(ctx context.Context, orm *ent.Client, userID int, id uuid.UUID) (*ent.Workpod, error) {
	record, err := orm.Workpod.Query().Where(workpod.UserID(userID), workpod.UUID(id), workpod.WorkpodStateEQ(domain.WorkpodStateActive)).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting workpod %s: %w", id, err)
	}
	return record, nil
}

func (r *WorkpodRepository) transaction(ctx context.Context, work func(*ent.Client) error) error {
	tx, err := r.orm.Tx(ctx)
	if err != nil {
		return fmt.Errorf("starting workpod change: %w", err)
	}
	if err := work(tx.Client()); err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			return fmt.Errorf("rolling back workpod change (%w): %w", err, rollbackErr)
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing workpod change: %w", err)
	}
	return nil
}

func workpodParamsValid(params domain.WorkpodParams) error {
	if strings.TrimSpace(params.Name) == "" || len(params.Name) > 150 || !params.Color.IsValid() {
		return domain.NewValidationError("Give the workpod a name of at most 150 bytes and choose a colour.")
	}
	return nil
}

// CreateWorkpod creates an active workpod with its kind's icon.
func (r *WorkpodRepository) CreateWorkpod(ctx context.Context, userID int, params domain.WorkpodParams) (*ent.Workpod, error) {
	if err := workpodParamsValid(params); err != nil {
		return nil, err
	}
	record, err := r.orm.Workpod.Create().SetUserID(userID).SetName(strings.TrimSpace(params.Name)).SetColor(params.Color).Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating workpod: %w", err)
	}
	return record, nil
}

// UpdateWorkpod saves the name and colour of an active owned workpod.
func (r *WorkpodRepository) UpdateWorkpod(ctx context.Context, userID int, id uuid.UUID, params domain.WorkpodParams) (*ent.Workpod, error) {
	record, err := workpodIn(ctx, r.orm, userID, id)
	if err != nil {
		return nil, err
	}
	if err := workpodParamsValid(params); err != nil {
		return nil, err
	}
	updated, err := record.Update().SetName(strings.TrimSpace(params.Name)).SetColor(params.Color).Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("updating workpod: %w", err)
	}
	return updated, nil
}

// MarkWorkpodDeleted keeps its lines for restore and leaves their documents in the library.
func (r *WorkpodRepository) MarkWorkpodDeleted(ctx context.Context, userID int, id uuid.UUID) error {
	record, err := workpodIn(ctx, r.orm, userID, id)
	if err != nil {
		return err
	}
	if _, err := record.Update().SetWorkpodState(domain.WorkpodStateDeleted).SetDeletedAt(time.Now()).Save(ctx); err != nil {
		return fmt.Errorf("deleting workpod: %w", err)
	}
	return nil
}

// ListWorkpods lists live owned workpods, with live owned lines and counts for the list.
func (r *WorkpodRepository) ListWorkpods(ctx context.Context, userID int) ([]*ent.Workpod, error) {
	records, err := r.orm.Workpod.Query().Where(workpod.UserID(userID), workpod.WorkpodStateEQ(domain.WorkpodStateActive)).
		WithDocumentLinks(func(q *ent.DocumentToWorkpodQuery) { q.Where(liveWorkpodDocument(userID)).WithDocument() }).WithTagLinks().
		WithWorkspaceLinks(func(q *ent.WorkpodToWorkspaceQuery) {
			q.Where(workpodtoworkspace.HasWorkspaceWith(workspace.UserID(userID), workspace.WorkspaceStateEQ(domain.WorkspaceStateActive)))
		}).
		Order(workpod.ByName(), workpod.ByID()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing workpods: %w", err)
	}
	return records, nil
}

func touchWorkpod(ctx context.Context, orm *ent.Client, userID, id int) error {
	if _, err := orm.Workpod.Update().Where(workpod.ID(id), workpod.UserID(userID), workpod.WorkpodStateEQ(domain.WorkpodStateActive)).SetLastDocumentChangeAt(time.Now()).Save(ctx); err != nil {
		return fmt.Errorf("dating workpod change: %w", err)
	}
	return nil
}

// WorkpodChoices returns only IDs, names and colours for a picker of workpods, without loading lines.
func (r *WorkpodRepository) WorkpodChoices(ctx context.Context, userID int) ([]*ent.Workpod, error) {
	records, err := r.orm.Workpod.Query().Where(workpod.UserID(userID), workpod.WorkpodStateEQ(domain.WorkpodStateActive)).Select(workpod.FieldID, workpod.FieldUUID, workpod.FieldName, workpod.FieldColor).Order(workpod.ByName(), workpod.ByID()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing workpod choices: %w", err)
	}
	return records, nil
}
