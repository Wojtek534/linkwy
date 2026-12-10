package tasks

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/mikestefanello/backlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite" // registers the sqlite driver the program runs on
)

// greeting is a made-up task.
type greeting struct {
	Name string
}

// Config names the made-up task's queue and how it is tried.
func (greeting) Config() backlite.QueueConfig {
	return backlite.QueueConfig{Name: "greeting", Retention: MonitorHistory(), MaxAttempts: 2, Timeout: 5 * time.Second, Backoff: 10 * time.Millisecond}
}

// It needs the database: a task queued in the file must be handed to its worker, and tried again when it fails.
func TestService_RunsAQueuedTask(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "tasks.db")+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_txlock=immediate&_time_format=sqlite")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, db.Close()) })
	var log bytes.Buffer
	service, err := New(db, slog.New(slog.NewTextHandler(&log, nil)))
	require.NoError(t, err)

	done := make(chan string, 2)
	attempts := 0
	service.Client.Register(backlite.NewQueue(func(_ context.Context, task greeting) error {
		attempts++
		if attempts == 1 {
			return errors.New("not yet")
		}
		done <- task.Name
		return nil
	}))
	ids, err := service.Client.Add(greeting{Name: "Ada"}).Save()
	require.NoError(t, err)

	service.Start(t.Context())
	select {
	case name := <-done:
		assert.Equal(t, "Ada", name)
		assert.Equal(t, 2, attempts, "the first try failed and the task was tried again")
	case <-time.After(10 * time.Second):
		t.Fatalf("the task did not run; the log reads:\n%s", log.String())
	}
	require.NoError(t, service.Stop(t.Context()))
	job, err := service.Job(t.Context(), ids[0])
	require.NoError(t, err)
	assert.Equal(t, "succeeded", job.State)
	assert.Equal(t, 2, job.Attempts)
	var storedPayload []byte
	var expires int64
	require.NoError(t, db.QueryRowContext(t.Context(), "SELECT task, expires_at FROM backlite_tasks_completed WHERE id=?", job.ID).Scan(&storedPayload, &expires))
	assert.Empty(t, storedPayload)
	require.True(t, job.Event.Valid)
	assert.WithinDuration(t, time.UnixMilli(job.Event.Int64).Add(7*24*time.Hour), time.UnixMilli(expires), time.Minute)
	require.NoError(t, service.Stop(t.Context()), "a second stop does nothing")
}

func TestService_Schedule(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "tasks.db"))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, db.Close()) })
	service, err := New(db, slog.New(slog.DiscardHandler))
	require.NoError(t, err)

	require.NoError(t, service.Schedule("empty the trash", "0 3 * * *", func(context.Context) error { return nil }))
	require.ErrorContains(t, service.Schedule("broken", "every day", func(context.Context) error { return nil }), `scheduling broken at "every day"`)
	require.NoError(t, service.Stop(t.Context()), "a service that never started stops without a word")
}
