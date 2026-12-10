package tasks

import (
	"context"
	"database/sql"
	"time"

	"github.com/mikestefanello/backlite"
)

// MonitorHistory limits the completed-task metadata kept for the four monitor views.
func MonitorHistory() *backlite.Retention { return &backlite.Retention{Duration: 7 * 24 * time.Hour} }

// Job is the displayable metadata for one Backlite task. Payloads never enter the monitor.
type Job struct {
	ID, Queue, State, Failure string
	Attempts                  int
	Created                   int64
	Event                     sql.NullInt64
}

// The monitor reads the installed Backlite v0.8 tables. A released claim is upcoming again,
// in agreement with the dispatcher's clock. Completion records keep the outcome, not the payload.
const monitorRows = `WITH jobs AS (
 SELECT id,queue,attempts,created_at,
 CASE WHEN claimed_at >= ? THEN 'running' ELSE 'upcoming' END AS state,
 CASE WHEN claimed_at >= ? THEN claimed_at ELSE wait_until END AS event, '' AS failure
 FROM backlite_tasks
 UNION ALL
 SELECT id,queue,attempts,created_at,CASE WHEN succeeded = 1 THEN 'succeeded' ELSE 'failed' END,
 last_executed_at,COALESCE(error,'') FROM backlite_tasks_completed)`

// Jobs returns one page for the requested state, plus one row indicating another page.
func (s *Service) Jobs(ctx context.Context, state string, offset, limit int) ([]Job, error) {
	cutoff := time.Now().Add(-releaseAfter).UnixMilli()
	rows, err := s.db.QueryContext(ctx, monitorRows+`SELECT id,queue,attempts,created_at,state,event,'' FROM jobs WHERE state=?
 ORDER BY CASE WHEN state='upcoming' THEN COALESCE(event,created_at) END ASC,
 CASE WHEN state!='upcoming' THEN COALESCE(event,created_at) END DESC, id LIMIT ? OFFSET ?`, cutoff, cutoff, state, limit+1, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Job
	for rows.Next() {
		var j Job
		if err := rows.Scan(&j.ID, &j.Queue, &j.Attempts, &j.Created, &j.State, &j.Event, &j.Failure); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// Job reads the current state by task ID even if the task completed between the list and the detail request.
func (s *Service) Job(ctx context.Context, id string) (Job, error) {
	cutoff := time.Now().Add(-releaseAfter).UnixMilli()
	var j Job
	err := s.db.QueryRowContext(ctx, monitorRows+`SELECT id,queue,attempts,created_at,state,event,substr(failure,1,4096) FROM jobs WHERE id=?`, cutoff, cutoff, id).Scan(&j.ID, &j.Queue, &j.Attempts, &j.Created, &j.State, &j.Event, &j.Failure)
	return j, err
}

// JobCounts groups the same snapshot used by the monitor, with a fixed set of metric labels.
func (s *Service) JobCounts(ctx context.Context) (map[string]int, error) {
	cutoff := time.Now().Add(-releaseAfter).UnixMilli()
	rows, err := s.db.QueryContext(ctx, monitorRows+`SELECT state,count(*) FROM jobs GROUP BY state`, cutoff, cutoff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var state string
		var n int
		if err := rows.Scan(&state, &n); err != nil {
			return nil, err
		}
		counts[state] = n
	}
	return counts, rows.Err()
}
