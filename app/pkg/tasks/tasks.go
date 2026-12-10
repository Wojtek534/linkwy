// Package tasks runs the program's work that happens outside a request: jobs queued in the database, which
// survive a restart, and the schedules that start a job by the clock.
package tasks

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/mikestefanello/backlite"
	"github.com/robfig/cron/v3"
)

const (
	workers         = 4                // tasks run at once
	releaseAfter    = 30 * time.Minute // a task stuck this long goes back to its queue
	cleanupInterval = time.Hour        // how often finished tasks past their keeping time are removed
	stopTimeout     = 10 * time.Second // how long a stop waits for the running tasks and jobs
)

// Service is the task queue and the schedules. A later package registers its queues and its schedules on it
// before it is started.
type Service struct {
	db *sql.DB
	// Client is Backlite's client: a queue is registered on it, and a task is added through it.
	Client    *backlite.Client
	schedules *cron.Cron
	logger    *slog.Logger
	stop      context.CancelFunc
}

// New returns the service on the program's database, installing the queue's own tables where they are missing.
func New(db *sql.DB, logger *slog.Logger) (*Service, error) {
	client, err := backlite.NewClient(backlite.ClientConfig{
		DB:              db,
		Logger:          logger,
		NumWorkers:      workers,
		ReleaseAfter:    releaseAfter,
		CleanupInterval: cleanupInterval,
	})
	if err != nil {
		return nil, fmt.Errorf("making the task queue: %w", err)
	}
	if err := client.Install(); err != nil {
		return nil, fmt.Errorf("installing the task queue's tables: %w", err)
	}
	return &Service{db: db, Client: client, schedules: cron.New(), logger: logger}, nil
}

// Schedule runs job by the clock of the computer, as spec says in cron's five fields: "0 3 * * *" is every day
// at 03:00. A job that fails is logged under its name and runs again at its next time.
func (s *Service) Schedule(name, spec string, job func(ctx context.Context) error) error {
	_, err := s.schedules.AddFunc(spec, func() {
		ctx, cancel := context.WithTimeout(context.Background(), releaseAfter)
		defer cancel()
		if err := job(ctx); err != nil {
			s.logger.Error("a scheduled job failed", "job", name, "error", err)
		}
	})
	if err != nil {
		return fmt.Errorf("scheduling %s at %q: %w", name, spec, err)
	}
	return nil
}

// Start starts the dispatcher, which hands queued tasks to their workers, and the schedules.
func (s *Service) Start(ctx context.Context) {
	ctx, s.stop = context.WithCancel(ctx)
	s.Client.Start(ctx)
	s.schedules.Start()
}

// Stop stops the schedules and the dispatcher, waiting a short while for what is running to end — also where
// ctx is already done, as it is when the program was told to stop. A task that did not end in time stays in the
// database and runs again after the next start.
func (s *Service) Stop(ctx context.Context) error {
	if s.stop == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), stopTimeout)
	defer cancel()
	jobs := s.schedules.Stop()
	finished := s.Client.Stop(ctx)
	s.stop()
	s.stop = nil
	select {
	case <-jobs.Done():
	case <-ctx.Done():
		finished = false
	}
	if !finished {
		return errors.New("stopping the tasks: some were still running and will run again")
	}
	return nil
}
