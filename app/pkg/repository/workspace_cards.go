package repository

import (
	"cmp"
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/workpodtoworkspace"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func workspaceCard(ctx context.Context, orm *ent.Client, userID int, id, podID uuid.UUID) (*ent.WorkpodToWorkspace, error) {
	board, err := workspaceIn(ctx, orm, userID, id)
	if err != nil {
		return nil, err
	}
	pod, err := workpodIn(ctx, orm, userID, podID)
	if err != nil {
		return nil, err
	}
	card, err := orm.WorkpodToWorkspace.Query().Where(workpodtoworkspace.WorkspaceID(board.ID), workpodtoworkspace.WorkpodID(pod.ID)).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting workspace card: %w", err)
	}
	return card, nil
}

// AddCard appends the selected workpods in order. A conflict rolls back the entire selection.
func (r *WorkspaceRepository) AddCard(ctx context.Context, userID int, id uuid.UUID, pods ...uuid.UUID) error {
	if len(pods) == 0 {
		return domain.NewValidationError("Choose at least one workpod.")
	}
	return r.change(ctx, func(orm *ent.Client) error {
		board, err := workspaceIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		last, err := orm.WorkpodToWorkspace.Query().Where(workpodtoworkspace.WorkspaceID(board.ID)).Order(ent.Desc(workpodtoworkspace.FieldOrder)).First(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return fmt.Errorf("reading card order: %w", err)
		}
		order := 0
		if last != nil {
			order = last.Order + 1
		}
		for i, podID := range pods {
			pod, err := workpodIn(ctx, orm, userID, podID)
			if err != nil {
				return err
			}
			exists, err := orm.WorkpodToWorkspace.Query().Where(workpodtoworkspace.WorkspaceID(board.ID), workpodtoworkspace.WorkpodID(pod.ID)).Exist(ctx)
			if err != nil {
				return fmt.Errorf("checking card membership: %w", err)
			}
			if exists {
				return domain.NewValidationError("This workpod is already on the board.")
			}
			if _, err := orm.WorkpodToWorkspace.Create().SetWorkspaceID(board.ID).SetWorkpodID(pod.ID).SetWorkpodSize(domain.WorkpodSizeHalf).SetDocumentLimit(domain.WorkpodDocumentLimitUnlimited).SetColor(cmp.Or(pod.Color, domain.ColorGray)).SetOrder(order + i).Save(ctx); err != nil {
				return fmt.Errorf("adding workspace card: %w", err)
			}
		}
		return nil
	})
}

// UpdateCard changes only this board's width, limit and colour for its workpod.
func (r *WorkspaceRepository) UpdateCard(ctx context.Context, userID int, id, podID uuid.UUID, params domain.CardParams) error {
	card, err := workspaceCard(ctx, r.orm, userID, id, podID)
	if err != nil {
		return err
	}
	if !params.Size.IsValid() || !params.Limit.IsValid() || !params.Color.IsValid() {
		return domain.NewValidationError("Choose a card width, line limit and colour.")
	}
	if _, err := card.Update().SetWorkpodSize(params.Size).SetDocumentLimit(params.Limit).SetColor(params.Color).Save(ctx); err != nil {
		return fmt.Errorf("updating workspace card: %w", err)
	}
	return nil
}

// RemoveCard keeps the workpod and its lines, removing only its place on this board.
func (r *WorkspaceRepository) RemoveCard(ctx context.Context, userID int, id, podID uuid.UUID) error {
	card, err := workspaceCard(ctx, r.orm, userID, id, podID)
	if err != nil {
		return err
	}
	if err := r.orm.WorkpodToWorkspace.DeleteOneID(card.ID).Exec(ctx); err != nil {
		return fmt.Errorf("removing workspace card: %w", err)
	}
	return nil
}

// OrderCards saves a complete permutation of visible workpods on an owned board.
func (r *WorkspaceRepository) OrderCards(ctx context.Context, userID int, id uuid.UUID, ids []uuid.UUID) error {
	return r.change(ctx, func(orm *ent.Client) error {
		cards, err := NewWorkspaceRepository(orm).ListCards(ctx, userID, id)
		if err != nil {
			return err
		}
		owned := map[uuid.UUID]int{}
		for _, card := range cards {
			owned[card.Edges.Workpod.UUID] = card.ID
		}
		if err := permutation(owned, ids); err != nil {
			return err
		}
		for i, id := range ids {
			if _, err := orm.WorkpodToWorkspace.UpdateOneID(owned[id]).SetOrder(i).Save(ctx); err != nil {
				return fmt.Errorf("ordering workspace cards: %w", err)
			}
		}
		return nil
	})
}

// CreateWorkpodCard creates a workpod and appends its card in the same transaction.
func (r *WorkspaceRepository) CreateWorkpodCard(ctx context.Context, userID int, id uuid.UUID, params domain.WorkpodParams) error {
	return r.change(ctx, func(orm *ent.Client) error {
		board, err := workspaceIn(ctx, orm, userID, id)
		if err != nil {
			return err
		}
		pod, err := NewWorkpodRepository(orm).CreateWorkpod(ctx, userID, params)
		if err != nil {
			return err
		}
		last, err := orm.WorkpodToWorkspace.Query().Where(workpodtoworkspace.WorkspaceID(board.ID)).Order(ent.Desc(workpodtoworkspace.FieldOrder)).First(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return fmt.Errorf("reading new card order: %w", err)
		}
		order := 0
		if last != nil {
			order = last.Order + 1
		}
		if _, err := orm.WorkpodToWorkspace.Create().SetWorkspaceID(board.ID).SetWorkpodID(pod.ID).SetWorkpodSize(domain.WorkpodSizeHalf).SetDocumentLimit(domain.WorkpodDocumentLimitUnlimited).SetColor(pod.Color).SetOrder(order).Save(ctx); err != nil {
			return fmt.Errorf("creating workpod card: %w", err)
		}
		return nil
	})
}
