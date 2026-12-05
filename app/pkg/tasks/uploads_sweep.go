package tasks

import (
	"context"
	"time"
)

// UploadSweeper removes the uploads that waited longer than they are kept.
type UploadSweeper interface {
	Sweep(now time.Time) error
}

// RegisterUploadsSweep installs the hourly removal of old uploads before the schedules start.
func RegisterUploadsSweep(service *Service, store UploadSweeper) error {
	return service.Schedule("uploads.sweep", "17 * * * *", func(context.Context) error { return store.Sweep(time.Now()) })
}
