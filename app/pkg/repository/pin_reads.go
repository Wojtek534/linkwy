package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// PinStates reads live target UUIDs alone; shell row indicators never need document bodies.
func (r *PinRepository) PinStates(ctx context.Context, userID int) (map[domain.PinType]map[uuid.UUID]bool, error) {
	const query = `SELECT p.pin_type,COALESCE(d.uuid,c.uuid,w.uuid,b.uuid)
 FROM pins p
 LEFT JOIN documents d ON p.pin_type=d.document_type AND p.object_id=d.id AND d.user_id=p.user_id AND d.document_state<>'deleted'
 LEFT JOIN catalogs c ON p.pin_type='catalog' AND p.object_id=c.id AND c.user_id=p.user_id AND c.catalog_state='active'
 LEFT JOIN workpods w ON p.pin_type='workpod' AND p.object_id=w.id AND w.user_id=p.user_id AND w.workpod_state='active'
 LEFT JOIN workspaces b ON p.pin_type='workspace' AND p.object_id=b.id AND b.user_id=p.user_id AND b.workspace_state='active'
 WHERE p.user_id=? AND p.pin_target='dashboard' AND COALESCE(d.uuid,c.uuid,w.uuid,b.uuid) IS NOT NULL`
	rows, err := r.orm.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("reading pin states: %w", err)
	}
	defer rows.Close()
	states := map[domain.PinType]map[uuid.UUID]bool{}
	for rows.Next() {
		var kind domain.PinType
		var id uuid.UUID
		if err := rows.Scan(&kind, &id); err != nil {
			return nil, fmt.Errorf("reading pin state: %w", err)
		}
		if states[kind] == nil {
			states[kind] = map[uuid.UUID]bool{}
		}
		states[kind][id] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading pin states: %w", err)
	}
	return states, nil
}

// pinnedIDs reads the IDs a pin query lists, in its order, and gives its rows back before it returns, so the
// caller's next read finds the connection free.
func (r *PinRepository) pinnedIDs(ctx context.Context, query string, args ...any) ([]int, error) {
	rows, err := r.orm.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing pinned document IDs: %w", err)
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("reading pinned ID: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading pinned IDs: %w", err)
	}
	return ids, nil
}

// PinnedDocuments loads only the first n live documents in pin order for a visible Dashboard panel.
func (r *PinRepository) PinnedDocuments(ctx context.Context, userID int, kind domain.PinType, n int) ([]*ent.Document, error) {
	if kind != domain.PinTypeLink && kind != domain.PinTypeNote {
		return nil, &ent.NotFoundError{}
	}
	if n <= 0 {
		return nil, nil
	}
	const query = `SELECT d.id FROM pins p JOIN documents d ON d.id=p.object_id AND d.user_id=p.user_id AND d.document_type=p.pin_type AND d.document_state<>'deleted' WHERE p.user_id=? AND p.pin_type=? AND p.pin_target='dashboard' ORDER BY p.created_at,p.id LIMIT ?`
	ids, err := r.pinnedIDs(ctx, query, userID, kind, n)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, nil
	}
	docs, err := r.orm.Document.Query().Where(document.UserID(userID), document.IDIn(ids...), document.DocumentTypeEQ(domain.DocumentType(kind)), document.DocumentStateNEQ(domain.DocumentStateDeleted)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading pinned documents: %w", err)
	}
	byID := map[int]*ent.Document{}
	for _, doc := range docs {
		byID[doc.ID] = doc
	}
	result := make([]*ent.Document, 0, len(docs))
	for _, id := range ids {
		if doc := byID[id]; doc != nil {
			result = append(result, doc)
		}
	}
	return result, nil
}
