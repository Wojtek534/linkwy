package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// CountsByTag reads all owned tags and their live usage and rule counts in one grouped statement. The outer
// left join retains unused tags; each inner query checks the object's owner as well as the tag's owner.
func (r *TagRepository) CountsByTag(ctx context.Context, userID int) (map[uuid.UUID]domain.TagCounts, error) {
	const query = `WITH counts AS (
 SELECT dt.tag_id, sum(d.document_type='link') AS links, sum(d.document_type='note') AS notes, 0 AS catalogs, 0 AS workpods, 0 AS rules
 FROM document_to_tags dt JOIN documents d ON d.id=dt.document_id
 WHERE d.user_id=? AND d.document_state<>'deleted' AND d.document_type IN ('link','note') GROUP BY dt.tag_id
 UNION ALL
 SELECT ct.tag_id,0,0,count(*),0,0 FROM catalog_to_tags ct JOIN catalogs c ON c.id=ct.catalog_id
 WHERE c.user_id=? AND c.catalog_state='active' GROUP BY ct.tag_id
 UNION ALL
 SELECT wt.tag_id,0,0,0,count(*),0 FROM workpod_to_tags wt JOIN workpods w ON w.id=wt.workpod_id
 WHERE w.user_id=? AND w.workpod_state='active' GROUP BY wt.tag_id
 UNION ALL
 SELECT object_id,0,0,0,0,count(*) FROM rules WHERE user_id=? AND rule_type='tag' GROUP BY object_id
 ) SELECT t.uuid,coalesce(sum(c.links),0),coalesce(sum(c.notes),0),coalesce(sum(c.catalogs),0),coalesce(sum(c.workpods),0),coalesce(sum(c.rules),0)
 FROM tags t LEFT JOIN counts c ON c.tag_id=t.id WHERE t.user_id=? GROUP BY t.id`
	rows, err := r.orm.QueryContext(ctx, query, userID, userID, userID, userID, userID)
	if err != nil {
		return nil, fmt.Errorf("counting tags: %w", err)
	}
	defer rows.Close()
	result := map[uuid.UUID]domain.TagCounts{}
	for rows.Next() {
		var id uuid.UUID
		var counts domain.TagCounts
		if err := rows.Scan(&id, &counts.Links, &counts.Notes, &counts.Catalogs, &counts.Workpods, &counts.Rules); err != nil {
			return nil, fmt.Errorf("reading tag counts: %w", err)
		}
		result[id] = counts
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading tag counts: %w", err)
	}
	return result, nil
}
