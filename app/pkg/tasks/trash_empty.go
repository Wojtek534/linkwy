package tasks

import (
	"context"
	"time"
)

// TrashEmptier removes objects whose retention period has elapsed.
type TrashEmptier interface {
	EmptyOlderThan(context.Context, time.Time) error
}

// RegisterTrashEmpty installs the daily 03:00 retention job before schedules start.
func RegisterTrashEmpty(service *Service, store TrashEmptier) error {
	return service.Schedule("trash.empty", "0 3 * * *", func(ctx context.Context) error { return store.EmptyOlderThan(ctx, time.Now().AddDate(0, 0, -30)) })
}
