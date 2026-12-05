package server

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

func TestStart_MakesUpDailyBackup(t *testing.T) {
	settings(t, freePort(t))
	folder := t.TempDir()
	c, err := services.NewContainer(t.Context(), "test")
	require.NoError(t, err)
	require.NoError(t, c.Repository.UserSettingRepository.SetBackupDir(t.Context(), c.LocalUser.ID, folder))
	_, err = c.Repository.DocumentRepository.CreateNote(t.Context(), c.LocalUser.ID, domain.NoteParams{Title: "Saved", Content: "Before startup"})
	require.NoError(t, err)
	require.NoError(t, c.Shutdown(t.Context()))
	now := time.Now()
	s, err := Start(t.Context(), "test")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, s.Stop(t.Context())) })
	<-s.backupDone
	files, err := s.container.Backups.List(t.Context(), s.container.LocalUser.ID)
	require.NoError(t, err)
	if now.Hour() < 3 {
		assert.Empty(t, files)
		return
	}
	require.Len(t, files, 1)
	archive, err := s.container.Backups.Read(t.Context(), s.container.LocalUser.ID, files[0].Name)
	require.NoError(t, err)
	assert.Equal(t, 1, archive.Manifest.Counts.Notes)
	assert.FileExists(t, filepath.Join(s.DataDir(), "backup-status.json"))
	entries, err := os.ReadDir(folder)
	require.NoError(t, err)
	assert.Len(t, entries, 1, "only the completed archive reaches the sync folder")
}

func TestStart_ReturnsDuringBackupAndStopJoinsIt(t *testing.T) {
	settings(t, freePort(t))
	entered, canceled, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
	returned := make(chan *Server, 1)
	failed := make(chan error, 1)
	go func() {
		s, err := start(t.Context(), "test", func(ctx context.Context, c *services.Container, _ time.Time) error {
			close(entered)
			<-ctx.Done()
			// The database must stay open until this job has finished.
			_, err := c.ORM.User.Query().Count(context.WithoutCancel(ctx))
			failed <- err
			close(canceled)
			<-release
			return ctx.Err()
		})
		if err != nil {
			failed <- err
			return
		}
		returned <- s
	}()
	var s *Server
	select {
	case s = <-returned:
	case err := <-failed:
		t.Fatal(err)
	case <-time.After(5 * time.Second):
		t.Fatal("startup waited for the held backup")
	}
	<-entered
	stopped := make(chan error, 1)
	go func() { stopped <- s.Stop(t.Context()) }()
	select {
	case <-canceled:
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown did not cancel backup")
	}
	require.NoError(t, <-failed)
	select {
	case err := <-stopped:
		t.Fatalf("shutdown did not join the backup: %v", err)
	default:
	}
	close(release)
	select {
	case err := <-stopped:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown did not finish")
	}
}
