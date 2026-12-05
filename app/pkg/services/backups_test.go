package services

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func backupDesktop(t *testing.T) (*Container, string) {
	t.Helper()
	c := newArchiveContainer(t, domain.EditionDesktop)
	folder := t.TempDir()
	require.NoError(t, c.Repository.UserSettingRepository.SetBackupDir(t.Context(), c.LocalUser.ID, folder))
	return c, folder
}

func TestBackups_DueRetentionAndParts(t *testing.T) {
	c, folder := backupDesktop(t)
	ctx, owner := t.Context(), c.LocalUser.ID
	_, err := c.Repository.DocumentRepository.CreateNote(ctx, owner, domain.NoteParams{Title: "Saved", Content: "# Markdown\n"})
	require.NoError(t, err)
	day := time.Date(2026, 12, 5, 4, 0, 0, 0, time.Local)
	unrelated := filepath.Join(folder, "keep.txt")
	require.NoError(t, os.WriteFile(unrelated, []byte("keep"), 0600))
	part := filepath.Join(folder, "."+domain.BackupName(day.AddDate(0, 0, -1))+".part")
	require.NoError(t, os.WriteFile(part, []byte("interrupted"), 0600))
	require.NoError(t, os.Chtimes(part, day.Add(-27*time.Hour), day.Add(-27*time.Hour)))
	require.NoError(t, c.Backups.Run(ctx, day.Add(-2*time.Hour)))
	files, err := c.Backups.List(ctx, owner)
	require.NoError(t, err)
	assert.Empty(t, files)
	assert.NoFileExists(t, part)
	for i := range 15 {
		require.NoError(t, c.Backups.Run(ctx, day.AddDate(0, 0, i)))
	}
	files, err = c.Backups.List(ctx, owner)
	require.NoError(t, err)
	require.Len(t, files, 14)
	assert.Equal(t, domain.BackupName(day.AddDate(0, 0, 14)), files[0].Name)
	assert.NoFileExists(t, filepath.Join(folder, domain.BackupName(day)))
	assert.FileExists(t, unrelated)
	archive, err := c.Backups.Read(ctx, owner, files[0].Name)
	require.NoError(t, err)
	assert.Equal(t, 1, archive.Manifest.Counts.Notes)
	require.NoError(t, c.Backups.Run(ctx, day.AddDate(0, 0, 14)))
	again, err := c.Backups.List(ctx, owner)
	require.NoError(t, err)
	assert.Equal(t, files, again, "a second run does not rewrite today's file")
	status, err := c.Backups.Status(ctx, owner)
	require.NoError(t, err)
	assert.Empty(t, status.Error)
	assert.Equal(t, day.AddDate(0, 0, 14).Unix(), status.AttemptedAt.Unix())
}

func TestBackups_CheckFolder(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionDesktop)
	writable, readonly := t.TempDir(), t.TempDir()
	require.NoError(t, os.Chmod(readonly, 0500))
	t.Cleanup(func() { require.NoError(t, os.Chmod(readonly, 0700)) })
	inside := filepath.Join(c.DataDir, "backups")
	require.NoError(t, os.Mkdir(inside, 0700))
	file := filepath.Join(writable, "file")
	require.NoError(t, os.WriteFile(file, []byte("file"), 0600))
	alias := filepath.Join(t.TempDir(), "alias")
	require.NoError(t, os.Symlink(inside, alias))
	for _, tt := range []struct {
		name, dir string
		valid     bool
	}{
		{"disabled", "", true}, {"writable", writable, true}, {"relative", "relative", false}, {"missing", filepath.Join(writable, "missing"), false},
		{"read only", readonly, false}, {"file", file, false}, {"data", c.DataDir, false}, {"inside", inside, false}, {"symlink into data", alias, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := c.Backups.CheckFolder(tt.dir)
			if tt.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestBackups_RestoreAndBrokenArchive(t *testing.T) {
	c, folder := backupDesktop(t)
	ctx, owner := t.Context(), c.LocalUser.ID
	fillLibrary(t, c, c.LocalUser)
	require.NoError(t, c.Repository.UserSettingRepository.SetBackupDir(ctx, owner, folder))
	require.NoError(t, c.Backups.BackUpNow(ctx, owner))
	files, err := c.Backups.List(ctx, owner)
	require.NoError(t, err)
	require.Len(t, files, 1)
	before, version, err := c.Backups.Preview(ctx, owner, files[0].Name)
	require.NoError(t, err)
	_, err = c.Repository.DocumentRepository.CreateNote(ctx, owner, domain.NoteParams{Title: "Later", Content: "Remove me"})
	require.NoError(t, err)
	result, err := c.Backups.Restore(ctx, owner, files[0].Name, version)
	require.NoError(t, err)
	assert.Equal(t, before.Manifest.Counts.Links, result.Written.Counts.Links)
	aside, err := filepath.Glob(filepath.Join(c.DataDir, "linkwy.db.bak-*"))
	require.NoError(t, err)
	require.Len(t, aside, 1)
	assert.False(t, c.ORM.Document.Query().Where(document.UserID(owner), document.TitleEQ("Later")).ExistX(ctx))
	var output bytes.Buffer
	require.NoError(t, c.Archives.Export(ctx, c.LocalUser, &output))
	restored, err := ReadArchive(bytes.NewReader(output.Bytes()), int64(output.Len()), NewArchiveLimits(int64(output.Len())))
	require.NoError(t, err)
	assert.Equal(t, before.Notes, restored.Notes)
	assert.Equal(t, before.Catalogs, restored.Catalogs)
	assert.Equal(t, before.Workpods, restored.Workpods)
	count := c.ORM.Document.Query().CountX(ctx)
	broken := domain.BackupName(time.Date(2020, 1, 1, 0, 0, 0, 0, time.Local))
	require.NoError(t, os.WriteFile(filepath.Join(folder, broken), []byte("broken"), 0600))
	_, err = c.Backups.Restore(ctx, owner, broken, version)
	require.Error(t, err)
	assert.Equal(t, count, c.ORM.Document.Query().CountX(ctx))
	newAside, err := filepath.Glob(filepath.Join(c.DataDir, "linkwy.db.bak-*"))
	require.NoError(t, err)
	assert.Equal(t, aside, newAside, "invalid archive creates no copy and changes nothing")
}

func TestBackups_ServerIsolationAndConcurrentRuns(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionServer)
	c.Config.Backup.Dir = t.TempDir()
	a, b := newAccount(t, c, "a@example.com"), newAccount(t, c, "b@example.com")
	inactive := newAccount(t, c, "inactive@example.com")
	require.NoError(t, c.ORM.User.UpdateOne(inactive).SetIsActive(false).Exec(t.Context()))
	day := time.Date(2026, 12, 5, 4, 0, 0, 0, time.Local)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() { assert.NoError(t, c.Backups.Run(t.Context(), day)) })
	}
	wg.Wait()
	for _, owner := range []int{a.ID, b.ID} {
		files, err := c.Backups.List(t.Context(), owner)
		require.NoError(t, err)
		require.Len(t, files, 1)
	}
	assert.DirExists(t, filepath.Join(c.Config.Backup.Dir, a.UUID.String()))
	assert.DirExists(t, filepath.Join(c.Config.Backup.Dir, b.UUID.String()))
	assert.NoDirExists(t, filepath.Join(c.Config.Backup.Dir, inactive.UUID.String()))
	name := domain.BackupName(day.AddDate(0, 0, -1))
	require.NoError(t, os.Rename(filepath.Join(c.Config.Backup.Dir, a.UUID.String(), domain.BackupName(day)), filepath.Join(c.Config.Backup.Dir, a.UUID.String(), name)))
	_, err := c.Backups.Open(t.Context(), b.ID, name)
	require.ErrorIs(t, err, ErrBackupMissing)
	target := filepath.Join(c.Config.Backup.Dir, a.UUID.String(), name)
	require.NoError(t, os.Symlink(target, filepath.Join(c.Config.Backup.Dir, b.UUID.String(), name)))
	_, err = c.Backups.Open(t.Context(), b.ID, name)
	require.ErrorIs(t, err, ErrBackupMissing)
	files, err := c.Backups.List(t.Context(), b.ID)
	require.NoError(t, err)
	require.Len(t, files, 1)
	_, err = c.Backups.Open(t.Context(), b.ID, "../"+name)
	require.ErrorIs(t, err, ErrBackupMissing)
}

func TestBackups_FailedWriteKeepsPreviousAndRecordsError(t *testing.T) {
	c, folder := backupDesktop(t)
	ctx, owner := t.Context(), c.LocalUser.ID
	require.NoError(t, c.Backups.BackUpNow(ctx, owner))
	name := domain.BackupName(time.Now())
	original, err := os.ReadFile(filepath.Join(folder, name))
	require.NoError(t, err)
	c.Archives.limits.Packed = 1 // a real restore-contract failure must preserve the prior archive
	require.Error(t, c.Backups.BackUpNow(ctx, owner))
	kept, err := os.ReadFile(filepath.Join(folder, name))
	require.NoError(t, err)
	assert.Equal(t, original, kept)
	files, err := c.Backups.List(ctx, owner)
	require.NoError(t, err)
	require.Len(t, files, 1)
	status, err := c.Backups.Status(ctx, owner)
	require.NoError(t, err)
	assert.NotEmpty(t, status.Error)
	assert.FileExists(t, filepath.Join(c.DataDir, "backup-status.json"))
}

func TestBackups_ThreeOClockBoundary(t *testing.T) {
	c, folder := backupDesktop(t)
	ctx, owner := t.Context(), c.LocalUser.ID
	day := time.Date(2026, 12, 5, 4, 0, 0, 0, time.Local)
	require.NoError(t, c.Backups.Run(ctx, day))
	name := filepath.Join(folder, domain.BackupName(day))
	// A manual copy before 03:00 is replaced at the daily boundary.
	early := day.Add(-2 * time.Hour)
	require.NoError(t, os.Chtimes(name, early, early))
	require.NoError(t, c.Backups.Run(ctx, day))
	info, err := os.Stat(name)
	require.NoError(t, err)
	assert.Equal(t, day.Unix(), info.ModTime().Unix())
	require.NoError(t, c.Backups.Run(ctx, day.Add(time.Hour)))
	later, err := os.Stat(name)
	require.NoError(t, err)
	assert.Equal(t, info.ModTime(), later.ModTime())
	assert.Len(t, mustBackupList(t, c, owner), 1)
}

func mustBackupList(t *testing.T, c *Container, owner int) []BackupFile {
	t.Helper()
	files, err := c.Backups.List(t.Context(), owner)
	require.NoError(t, err)
	return files
}

func TestBackups_RefusesUnrestorableReplacement(t *testing.T) {
	t.Setenv("LW_UPLOAD_IMPORT_MB", "1")
	c, folder := backupDesktop(t)
	ctx, owner := t.Context(), c.LocalUser.ID
	require.NoError(t, c.Backups.BackUpNow(ctx, owner))
	name := domain.BackupName(time.Now())
	path := filepath.Join(folder, name)
	previous, err := os.ReadFile(path)
	require.NoError(t, err)
	// A failed attempt must leave both the old same-day file and retention candidates untouched.
	for day := 1; day <= 14; day++ {
		require.NoError(t, os.WriteFile(filepath.Join(folder, domain.BackupName(time.Now().AddDate(0, 0, -day))), previous, 0600))
	}
	random := rand.New(rand.NewSource(42))
	for range 32 {
		raw := make([]byte, 36000)
		_, err := random.Read(raw)
		require.NoError(t, err)
		_, err = c.Repository.DocumentRepository.CreateNote(ctx, owner, domain.NoteParams{Title: "Valid note", Content: base64.StdEncoding.EncodeToString(raw)})
		require.NoError(t, err)
	}
	require.Error(t, c.Backups.BackUpNow(ctx, owner))
	kept, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, previous, kept)
	files, err := c.Backups.List(ctx, owner)
	require.NoError(t, err)
	assert.Len(t, files, 15, "retention must not run for a failed backup")
	status, err := c.Backups.Status(ctx, owner)
	require.NoError(t, err)
	assert.NotEmpty(t, status.Error)
	assert.NoFileExists(t, filepath.Join(folder, "."+name+".part"))
	_, err = c.Backups.Read(ctx, owner, name)
	require.NoError(t, err, "the preceding backup remains readable")
}

func TestBackups_ReclaimsAbandonedPreviewOnStartup(t *testing.T) {
	dir, folder := t.TempDir(), t.TempDir()
	t.Setenv("LW_DATA_DIR", dir)
	t.Setenv("LW_EDITION", "desktop")
	c, err := NewContainer(t.Context(), "test")
	require.NoError(t, err)
	require.NoError(t, c.Shutdown(t.Context()))
	stale := filepath.Join(dir, ".backup-preview-123456789")
	fresh := filepath.Join(dir, ".backup-preview-987654321")
	unrelated := filepath.Join(dir, "keep.txt")
	for _, path := range []string{stale, fresh, unrelated} {
		require.NoError(t, os.WriteFile(path, []byte("private archive"), 0600))
	}
	old := time.Now().Add(-48 * time.Hour)
	require.NoError(t, os.Chtimes(stale, old, old))
	reopened, err := NewContainer(t.Context(), "test")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, reopened.Shutdown(context.WithoutCancel(t.Context()))) })
	assert.NoFileExists(t, stale)
	assert.FileExists(t, fresh)
	assert.FileExists(t, unrelated)
	require.NoError(t, reopened.Repository.UserSettingRepository.SetBackupDir(t.Context(), reopened.LocalUser.ID, folder))
	require.NoError(t, reopened.Backups.Run(t.Context(), time.Now()))
	assert.NoFileExists(t, stale)
}

func TestBackups_TouchedYesterdayDoesNotCoverToday(t *testing.T) {
	c, folder := backupDesktop(t)
	day := time.Date(2026, 12, 5, 5, 0, 0, 0, time.Local)
	require.NoError(t, c.Backups.Run(t.Context(), day.AddDate(0, 0, -1)))
	yesterday := filepath.Join(folder, domain.BackupName(day.AddDate(0, 0, -1)))
	require.NoError(t, os.Chtimes(yesterday, day, day))
	require.NoError(t, c.Backups.Run(t.Context(), day))
	assert.FileExists(t, filepath.Join(folder, domain.BackupName(day)))
	assert.Len(t, mustBackupList(t, c, c.LocalUser.ID), 2)
}

func TestBackups_InterruptedPartsAndAccountCoordination(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionServer)
	c.Config.Backup.Dir = t.TempDir()
	a, b := newAccount(t, c, "first@example.com"), newAccount(t, c, "second@example.com")
	require.NoError(t, c.Backups.BackUpNow(t.Context(), a.ID))
	require.NoError(t, c.Backups.BackUpNow(t.Context(), b.ID))
	folder := filepath.Join(c.Config.Backup.Dir, a.UUID.String())
	name := domain.BackupName(time.Now())
	// Both an older build's abandoned file and a fresh unique part can coexist with a new attempt.
	for _, part := range []string{"." + name + ".part", "." + name + "." + uuid.NewString() + ".part"} {
		require.NoError(t, os.WriteFile(filepath.Join(folder, part), []byte("abandoned"), 0600))
	}
	_, err := c.Repository.DocumentRepository.CreateNote(t.Context(), a.ID, domain.NoteParams{Title: "Added", Content: "Recovered today"})
	require.NoError(t, err)
	entered, release := make(chan struct{}), make(chan struct{})
	c.Backups.export = func(ctx context.Context, owner *ent.User, output io.Writer) error {
		close(entered)
		<-release
		return c.Archives.Export(ctx, owner, output)
	}
	done := make(chan error, 1)
	go func() { done <- c.Backups.BackUpNow(t.Context(), a.ID) }()
	<-entered
	// Always release the held operation, including when a regression makes an assertion fail.
	var finish sync.Once
	unblock := func() { finish.Do(func() { close(release); assert.NoError(t, <-done) }) }
	defer unblock()
	entries, err := os.ReadDir(folder)
	require.NoError(t, err)
	assert.Len(t, entries, 4, "the active writer has its own part alongside the previous backup and abandoned parts")
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	files, err := c.Backups.List(ctx, b.ID)
	require.NoError(t, err)
	require.Len(t, files, 1)
	_, err = c.Backups.Status(ctx, b.ID)
	require.NoError(t, err)
	file, err := c.Backups.Open(ctx, b.ID, files[0].Name)
	require.NoError(t, err)
	require.NoError(t, file.Close())
	_, _, err = c.Backups.Preview(ctx, b.ID, files[0].Name)
	require.NoError(t, err)
	waiting, stop := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer stop()
	require.ErrorIs(t, c.Backups.BackUpNow(waiting, a.ID), context.DeadlineExceeded)
	unblock()
	archive, err := c.Backups.Read(t.Context(), a.ID, name)
	require.NoError(t, err)
	assert.Equal(t, 1, archive.Manifest.Counts.Notes)
	root, err := os.OpenRoot(folder)
	require.NoError(t, err)
	defer root.Close()
	require.NoError(t, sweepBackupParts(root, time.Now().Add(25*time.Hour)))
	entries, err = os.ReadDir(folder)
	require.NoError(t, err)
	assert.Len(t, entries, 1, "stale legacy and unique parts are reclaimed")
	c.Backups.locksMu.Lock()
	assert.Empty(t, c.Backups.accounts, "idle account locks do not accumulate")
	c.Backups.locksMu.Unlock()
}

func TestBackups_CleanupDeletesOnlyWriterNames(t *testing.T) {
	c, folder := backupDesktop(t)
	now := time.Now()
	base := "." + domain.BackupName(now)
	id := "550e8400-e29b-41d4-a716-446655440000"
	removable := []string{base + ".part", base + "." + id + ".part"}
	kept := []string{
		base + ".550e8400e29b41d4a716446655440000.part",
		base + ".550E8400-E29B-41D4-A716-446655440001.part",
		base + ".{" + id + "}.part",
		base + ".550e8400-e29b-11d4-a716-446655440000.part",
		base + ".550e8400-e29b-41d4-0716-446655440000.part",
		base + ".00000000-0000-0000-0000-000000000000.part",
		base + ".notes.part",
		".linkwy-backup-2026-2-03.zip.part",
	}
	for _, name := range append(append([]string{}, removable...), kept...) {
		path := filepath.Join(folder, name)
		require.NoError(t, os.WriteFile(path, []byte("control"), 0600))
		require.NoError(t, os.Chtimes(path, now.Add(-25*time.Hour), now.Add(-25*time.Hour)))
	}
	require.NoError(t, c.Backups.BackUpNow(t.Context(), c.LocalUser.ID))
	for _, name := range removable {
		assert.NoFileExists(t, filepath.Join(folder, name))
	}
	for _, name := range kept {
		data, err := os.ReadFile(filepath.Join(folder, name))
		require.NoError(t, err, name)
		assert.Equal(t, "control", string(data), name)
	}
	assert.FileExists(t, filepath.Join(folder, domain.BackupName(now)))
}
