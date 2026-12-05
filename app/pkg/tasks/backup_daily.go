package tasks

import (
	"context"
	"time"
)

// DailyBackups makes up a backup due by the computer's clock.
type DailyBackups interface {
	Run(context.Context, time.Time) error
}

// RegisterBackupDaily checks for a due archive each hour.
func RegisterBackupDaily(service *Service, backups DailyBackups) error {
	return service.Schedule("backup.daily", "0 * * * *", func(ctx context.Context) error { return backups.Run(ctx, time.Now()) })
}
