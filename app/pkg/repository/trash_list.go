package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Only display fields are projected; note bodies and other retained content stay in the database.
const trashRows = `WITH retained AS (
 SELECT uuid,document_type AS kind,CASE WHEN title<>'' THEN title WHEN document_type='link' THEN url ELSE 'Untitled note' END AS name,deleted_at,user_id FROM documents WHERE document_state='deleted' AND document_type IN ('link','note') AND deleted_at IS NOT NULL
 UNION ALL SELECT uuid,'catalog',name,deleted_at,user_id FROM catalogs WHERE catalog_state='deleted' AND deleted_at IS NOT NULL
 UNION ALL SELECT uuid,'workpod',name,deleted_at,user_id FROM workpods WHERE workpod_state='deleted' AND deleted_at IS NOT NULL
 UNION ALL SELECT uuid,'workspace',name,deleted_at,user_id FROM workspaces WHERE workspace_state='deleted' AND deleted_at IS NOT NULL
 ), trash AS (SELECT *, ` + deletionInstantColumns + ` FROM retained) `

// ListTrash reads a coherent count, clamped page and bounded display rows in one statement.
func (r *TrashRepository) ListTrash(ctx context.Context, userID, page int) (adapter.TrashPage, error) {
	const query = trashRows + `, owned AS (SELECT * FROM trash WHERE user_id=?),
 totals AS (SELECT count(*) AS total FROM owned),
 paging AS (SELECT total,max(1,min(?,CASE WHEN total=0 THEN 1 ELSE (total-1)/?+1 END)) AS page FROM totals),
 selected AS (SELECT * FROM owned ORDER BY deleted_second DESC,deleted_nano DESC,uuid LIMIT ? OFFSET (SELECT (page-1)*? FROM paging))
 SELECT paging.total,paging.page,selected.uuid,selected.kind,selected.name,selected.deleted_at
 FROM paging LEFT JOIN selected ON TRUE ORDER BY selected.deleted_second DESC,selected.deleted_nano DESC,selected.uuid`
	result := adapter.TrashPage{}
	rows, err := r.orm.QueryContext(ctx, query, userID, page, domain.DocumentPageSize, domain.DocumentPageSize, domain.DocumentPageSize)
	if err != nil {
		return result, fmt.Errorf("listing trash: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.NullUUID
		var kind, name sql.NullString
		var deleted sql.NullTime
		if err := rows.Scan(&result.Total, &result.Page, &id, &kind, &name, &deleted); err != nil {
			return result, fmt.Errorf("reading trash row: %w", err)
		}
		if id.Valid {
			result.Items = append(result.Items, adapter.TrashItem{UUID: id.UUID, Kind: domain.TrashKind(kind.String), Name: name.String, DeletedAt: deleted.Time})
		}
	}
	if err := rows.Err(); err != nil {
		return result, fmt.Errorf("reading trash: %w", err)
	}
	return result, nil
}
