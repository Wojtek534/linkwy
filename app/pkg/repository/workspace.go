package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/ent/documenttoworkpod"
	"github.com/wojtek534/linkwy/app/ent/workpod"
	"github.com/wojtek534/linkwy/app/ent/workpodtoworkspace"
	"github.com/wojtek534/linkwy/app/ent/workspace"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// WorkspaceRepository persists owned boards and card configurations.
type WorkspaceRepository struct{ orm *ent.Client }

// NewWorkspaceRepository returns a workspace store on the given client.
func NewWorkspaceRepository(orm *ent.Client) *WorkspaceRepository {
	return &WorkspaceRepository{orm: orm}
}

func workspaceIn(ctx context.Context, orm *ent.Client, userID int, id uuid.UUID) (*ent.Workspace, error) {
	record, err := orm.Workspace.Query().Where(workspace.UserID(userID), workspace.UUID(id), workspace.WorkspaceStateEQ(domain.WorkspaceStateActive)).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting workspace: %w", err)
	}
	return record, nil
}

// GetWorkspaceByUUID returns an owned live board.
func (r *WorkspaceRepository) GetWorkspaceByUUID(ctx context.Context, userID int, id uuid.UUID) (*ent.Workspace, error) {
	return workspaceIn(ctx, r.orm, userID, id)
}

func workspaceParamsValid(params domain.WorkspaceParams) error {
	if strings.TrimSpace(params.Name) == "" || len(params.Name) > 150 || !params.Color.IsValid() {
		return domain.NewValidationError("Give the workspace a name of at most 150 bytes and choose a colour.")
	}
	return nil
}

func (r *WorkspaceRepository) change(ctx context.Context, work func(*ent.Client) error) error {
	tx, err := r.orm.Tx(ctx)
	if err != nil {
		return fmt.Errorf("starting workspace change: %w", err)
	}
	if err := work(tx.Client()); err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			return fmt.Errorf("rolling back workspace change (%w): %w", err, rollbackErr)
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing workspace change: %w", err)
	}
	return nil
}

// CreateWorkspace appends a live board to the user's workspace order.
func (r *WorkspaceRepository) CreateWorkspace(ctx context.Context, userID int, params domain.WorkspaceParams) (*ent.Workspace, error) {
	if err := workspaceParamsValid(params); err != nil {
		return nil, err
	}
	var created *ent.Workspace
	err := r.change(ctx, func(orm *ent.Client) error {
		last, err := orm.Workspace.Query().Where(workspace.UserID(userID)).Order(ent.Desc(workspace.FieldOrder)).First(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return fmt.Errorf("reading workspace order: %w", err)
		}
		order := 0
		if last != nil {
			order = last.Order + 1
		}
		created, err = orm.Workspace.Create().SetUserID(userID).SetName(strings.TrimSpace(params.Name)).SetColor(params.Color).SetOrder(order).Save(ctx)
		if err != nil {
			return fmt.Errorf("creating workspace: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created.Unwrap(), nil
}

// UpdateWorkspace changes an owned board's name and colour.
func (r *WorkspaceRepository) UpdateWorkspace(ctx context.Context, userID int, id uuid.UUID, params domain.WorkspaceParams) (*ent.Workspace, error) {
	record, err := workspaceIn(ctx, r.orm, userID, id)
	if err != nil {
		return nil, err
	}
	if err := workspaceParamsValid(params); err != nil {
		return nil, err
	}
	updated, err := record.Update().SetName(strings.TrimSpace(params.Name)).SetColor(params.Color).Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("updating workspace: %w", err)
	}
	return updated, nil
}

// MarkWorkspaceDeleted retains cards and workpods for restoration.
func (r *WorkspaceRepository) MarkWorkspaceDeleted(ctx context.Context, userID int, id uuid.UUID) error {
	record, err := workspaceIn(ctx, r.orm, userID, id)
	if err != nil {
		return err
	}
	if _, err := record.Update().SetWorkspaceState(domain.WorkspaceStateDeleted).SetDeletedAt(time.Now()).Save(ctx); err != nil {
		return fmt.Errorf("deleting workspace: %w", err)
	}
	return nil
}

// GetBoard returns live owned cards and their bounded previews from one read snapshot.
func (r *WorkspaceRepository) GetBoard(ctx context.Context, userID int, id uuid.UUID) ([]adapter.BoardCard, error) {
	tx, err := r.orm.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("starting board snapshot: %w", err)
	}
	defer func() {
		_ = tx.Rollback() // a failed read releases its snapshot; a committed transaction is already closed
	}()
	result, err := NewWorkspaceRepository(tx.Client()).board(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("closing board snapshot: %w", err)
	}
	for i := range result {
		result[i].Card = result[i].Card.Unwrap()
		result[i].Card.Edges.Workpod = result[i].Card.Edges.Workpod.Unwrap()
		for j := range result[i].Lines {
			line := result[i].Lines[j].Unwrap()
			line.Edges.Document = line.Edges.Document.Unwrap()
		}
	}
	return result, nil
}

func (r *WorkspaceRepository) board(ctx context.Context, userID int, id uuid.UUID) ([]adapter.BoardCard, error) {
	cards, err := r.ListCards(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	result := make([]adapter.BoardCard, 0, len(cards))
	for _, card := range cards {
		query := r.orm.DocumentToWorkpod.Query().Where(documenttoworkpod.WorkpodID(card.WorkpodID), liveWorkpodDocument(userID))
		total, err := query.Clone().Count(ctx)
		if err != nil {
			return nil, fmt.Errorf("counting card lines: %w", err)
		}
		if card.DocumentLimit != domain.WorkpodDocumentLimitUnlimited {
			limit, err := strconv.Atoi(string(card.DocumentLimit))
			if err != nil {
				return nil, fmt.Errorf("reading card limit: %w", err)
			}
			query.Limit(limit)
		}
		lines, err := query.WithDocument(func(q *ent.DocumentQuery) {
			q.Select(document.FieldID, document.FieldUUID, document.FieldDocumentType, document.FieldTitle, document.FieldURL, document.FieldDomain)
		}).Order(documenttoworkpod.ByOrder(), documenttoworkpod.ByID()).All(ctx)
		if err != nil {
			return nil, fmt.Errorf("reading card preview: %w", err)
		}
		result = append(result, adapter.BoardCard{Card: card, Lines: lines, More: total - len(lines), Total: total})
	}
	return result, nil
}

// ListCards returns card settings and workpod summaries without reading document previews.
func (r *WorkspaceRepository) ListCards(ctx context.Context, userID int, id uuid.UUID) ([]*ent.WorkpodToWorkspace, error) {
	record, err := workspaceIn(ctx, r.orm, userID, id)
	if err != nil {
		return nil, err
	}
	cards, err := r.orm.WorkpodToWorkspace.Query().Where(workpodtoworkspace.WorkspaceID(record.ID), workpodtoworkspace.HasWorkpodWith(workpod.UserID(userID), workpod.WorkpodStateEQ(domain.WorkpodStateActive))).WithWorkpod(func(q *ent.WorkpodQuery) {
		q.Select(workpod.FieldID, workpod.FieldUUID, workpod.FieldName, workpod.FieldColor, workpod.FieldIcon)
	}).Order(workpodtoworkspace.ByOrder(), workpodtoworkspace.ByID()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing workspace cards: %w", err)
	}

	return cards, nil
}

// OrderWorkspaces stores a complete, duplicate-free permutation of owned active boards.
func (r *WorkspaceRepository) OrderWorkspaces(ctx context.Context, userID int, ids []uuid.UUID) error {
	return r.change(ctx, func(orm *ent.Client) error {
		records, err := orm.Workspace.Query().Where(workspace.UserID(userID), workspace.WorkspaceStateEQ(domain.WorkspaceStateActive)).All(ctx)
		if err != nil {
			return fmt.Errorf("reading workspaces to order: %w", err)
		}
		owned := map[uuid.UUID]int{}
		for _, record := range records {
			owned[record.UUID] = record.ID
		}
		if err := permutation(owned, ids); err != nil {
			return err
		}
		for i, id := range ids {
			if _, err := orm.Workspace.Update().Where(workspace.ID(owned[id]), workspace.UserID(userID)).SetOrder(i).Save(ctx); err != nil {
				return fmt.Errorf("ordering workspaces: %w", err)
			}
		}
		return nil
	})
}

func permutation(owned map[uuid.UUID]int, ids []uuid.UUID) error {
	seen := map[uuid.UUID]bool{}
	for _, id := range ids {
		if _, ok := owned[id]; !ok {
			return &ent.NotFoundError{}
		}
		if seen[id] {
			return domain.NewValidationError("Each object must occur once.")
		}
		seen[id] = true
	}
	if len(ids) != len(owned) {
		return domain.NewValidationError("Order every object in this list.")
	}
	return nil
}
