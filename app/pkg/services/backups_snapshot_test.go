package services

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func TestBackupSnapshot_SweepPreservesOpenContent(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionDesktop)
	snapshot, err := newBackupSnapshot(c.DataDir)
	require.NoError(t, err)
	defer snapshot.Close()
	content := []byte("private archive snapshot")
	_, err = snapshot.Write(content)
	require.NoError(t, err)
	unrelated := filepath.Join(c.DataDir, "keep.txt")
	require.NoError(t, os.WriteFile(unrelated, content, 0600))
	namedDir := filepath.Join(c.DataDir, backupPreviewPrefix+"1234567")
	require.NoError(t, os.Mkdir(namedDir, 0700))
	require.NoError(t, c.Backups.SweepPreviews(time.Now().Add(48*time.Hour)))
	got := make([]byte, len(content))
	_, err = snapshot.ReadAt(got, 0)
	require.NoError(t, err)
	assert.Equal(t, content, got, "reclaiming a name must preserve every open snapshot's contents")
	assert.FileExists(t, unrelated)
	assert.DirExists(t, namedDir)
}

func TestBackupSnapshot_ProcessExit(t *testing.T) {
	const helperEnv = "LW_TEST_BACKUP_SNAPSHOT_EXIT"
	if dir := os.Getenv(helperEnv); dir != "" {
		file, err := newBackupSnapshot(dir)
		require.NoError(t, err)
		_, err = file.WriteString("private archive interrupted before cleanup")
		require.NoError(t, err)
		os.Exit(0) // Simulate process exit without running a Go defer; the OS must reclaim its snapshot.
	}
	dir := t.TempDir()
	binary, err := os.Executable()
	require.NoError(t, err)
	child := exec.CommandContext(t.Context(), binary, "-test.run=^TestBackupSnapshot_ProcessExit$")
	child.Env = append(os.Environ(), helperEnv+"="+dir)
	output, err := child.CombinedOutput()
	require.NoError(t, err, string(output))
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, entries, "process exit leaves no private snapshot on disk")
}

func TestBackupSnapshot_SweepSelectsOnlyGeneratedLegacyNames(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionDesktop)
	now := time.Now()
	legacy, err := os.CreateTemp(c.DataDir, backupPreviewPrefix+"*")
	require.NoError(t, err)
	generated := legacy.Name()
	require.NoError(t, legacy.Close())
	old := now.Add(-48 * time.Hour)
	require.NoError(t, os.Chtimes(generated, old, old))
	for _, suffix := range []string{"before-upgrade.zip", "123.zip", "123.copy", "", "+123", "-1", "00123", "4294967296"} {
		path := filepath.Join(c.DataDir, backupPreviewPrefix+suffix)
		require.NoError(t, os.WriteFile(path, []byte("unrelated content"), 0600))
		require.NoError(t, os.Chtimes(path, old, old))
	}
	for _, name := range []string{backupPreviewPrefix + "0", backupPreviewPrefix + "4294967295"} {
		path := filepath.Join(c.DataDir, name)
		require.NoError(t, os.WriteFile(path, []byte("legacy preview"), 0600))
		require.NoError(t, os.Chtimes(path, old, old))
	}
	fresh := filepath.Join(c.DataDir, backupPreviewPrefix+"123456789")
	require.NoError(t, os.WriteFile(fresh, []byte("fresh"), 0600))
	require.NoError(t, c.Backups.SweepPreviews(now))
	assert.NoFileExists(t, generated)
	assert.NoFileExists(t, filepath.Join(c.DataDir, backupPreviewPrefix+"0"))
	assert.NoFileExists(t, filepath.Join(c.DataDir, backupPreviewPrefix+"4294967295"))
	assert.FileExists(t, fresh)
	for _, suffix := range []string{"before-upgrade.zip", "123.zip", "123.copy", "", "+123", "-1", "00123", "4294967296"} {
		contents, err := os.ReadFile(filepath.Join(c.DataDir, backupPreviewPrefix+suffix))
		require.NoError(t, err, suffix)
		assert.Equal(t, "unrelated content", string(contents), suffix)
	}
}
