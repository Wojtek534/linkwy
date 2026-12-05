package services

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
)

// UF_IMMUTABLE is not exported by Go's syscall package.
const legacyPreviewImmutable = 0x00000002

func lockedLegacyPreview(t *testing.T, dir string) string {
	t.Helper()
	file, err := os.CreateTemp(dir, backupPreviewPrefix+"*")
	require.NoError(t, err)
	name := file.Name()
	_, err = file.WriteString("abandoned private preview")
	require.NoError(t, err)
	require.NoError(t, file.Close())
	old := time.Now().Add(-48 * time.Hour)
	require.NoError(t, os.Chtimes(name, old, old))
	require.NoError(t, syscall.Chflags(name, legacyPreviewImmutable))
	t.Cleanup(func() {
		if _, err := os.Stat(name); errors.Is(err, os.ErrNotExist) {
			return
		}
		assert.NoError(t, syscall.Chflags(name, 0))
	})
	return name
}

func TestBackups_LockedPreviewDoesNotBlockStartup(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LW_DATA_DIR", dir)
	t.Setenv("LW_EDITION", string(domain.EditionDesktop))
	first, err := NewContainer(t.Context(), "test")
	require.NoError(t, err)
	require.NoError(t, first.Shutdown(t.Context()))
	locked := lockedLegacyPreview(t, dir)
	c, err := NewContainer(t.Context(), "test")
	require.NoError(t, err, "a cleanup failure must not stop startup")
	t.Cleanup(func() { assert.NoError(t, c.Shutdown(context.WithoutCancel(t.Context()))) })
	assert.FileExists(t, locked, "the locked remnant remains available for a later retry")
	logs, err := os.ReadDir(filepath.Join(dir, logDir))
	require.NoError(t, err)
	var written bytes.Buffer
	for _, entry := range logs {
		content, err := os.ReadFile(filepath.Join(dir, logDir, entry.Name()))
		require.NoError(t, err)
		written.Write(content)
	}
	assert.Contains(t, written.String(), "backup preview cleanup will be retried")
}

func TestBackups_LockedPreviewDoesNotSuppressDueBackup(t *testing.T) {
	c, folder := backupDesktop(t)
	locked := lockedLegacyPreview(t, c.DataDir)
	removable := filepath.Join(c.DataDir, backupPreviewPrefix+"123")
	require.NoError(t, os.WriteFile(removable, []byte("removable"), 0600))
	old := time.Now().Add(-48 * time.Hour)
	require.NoError(t, os.Chtimes(removable, old, old))
	var output bytes.Buffer
	logx.Init(&output, logx.FormatText, slog.LevelDebug)
	clock := time.Now()
	due := time.Date(clock.Year(), clock.Month(), clock.Day(), 4, 0, 0, 0, clock.Location())
	require.NoError(t, c.Backups.Run(t.Context(), due))
	assert.FileExists(t, filepath.Join(folder, domain.BackupName(due)))
	assert.NoFileExists(t, removable, "one locked remnant must not prevent other cleanup")
	assert.Contains(t, output.String(), "backup preview")
	assert.Contains(t, output.String(), "operation not permitted")
	next := due.AddDate(0, 0, 1)
	part := filepath.Join(folder, domain.BackupName(next))
	require.NoError(t, os.Mkdir(part, 0700))
	require.ErrorContains(t, c.Backups.Run(t.Context(), next), "completing the backup", "real backup write errors must still be returned")
	status, err := c.Backups.Status(t.Context(), c.LocalUser.ID)
	require.NoError(t, err)
	assert.NotEmpty(t, status.Error)
	require.NoError(t, syscall.Chflags(locked, 0))
	require.NoError(t, os.Remove(part))
	require.NoError(t, c.Backups.Run(t.Context(), next))
	assert.NoFileExists(t, locked, "unlocked remnants are reclaimed on the next run")
}
