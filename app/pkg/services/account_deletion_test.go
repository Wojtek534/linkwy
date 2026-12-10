package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/session"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func TestAccountRetention_DeadlineRetryAndIsolation(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionServer)
	c.Config.Backup.Dir = t.TempDir()
	ctx := t.Context()
	u, other := newAccount(t, c, "due@example.org"), newAccount(t, c, "keep@example.org")
	now := time.Date(2026, 1, 1, 12, 30, 0, 0, time.UTC)
	require.NoError(t, SetAccountDeletion(ctx, c.ORM, u, false, now))
	u = c.ORM.User.GetX(ctx, u.ID)
	due := now.AddDate(0, 0, 7)
	require.True(t, due.Equal(*u.ScheduledDeletionAt))
	require.NoError(t, SetAccountDeletion(ctx, c.ORM, u, false, now.Add(time.Hour)))
	require.True(t, due.Equal(*c.ORM.User.GetX(ctx, u.ID).ScheduledDeletionAt))
	require.NoError(t, SetAccountDeletion(ctx, c.ORM, u, true, due.Add(-time.Nanosecond)))
	require.Nil(t, c.ORM.User.GetX(ctx, u.ID).ScheduledDeletionAt)
	require.NoError(t, SetAccountDeletion(ctx, c.ORM, c.ORM.User.GetX(ctx, u.ID), false, now))
	require.NoError(t, c.RunAccountRetention(ctx, due.Add(-time.Nanosecond)))
	require.True(t, c.ORM.User.GetX(ctx, u.ID).IsActive)
	require.Error(t, SetAccountDeletion(ctx, c.ORM, u, true, due))
	var backup, keepBackup string
	for _, owner := range []*ent.User{u, other} {
		_, err := c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: owner.Email, Content: "Private test note"})
		require.NoError(t, err)
		require.NoError(t, c.Backups.BackUpNow(ctx, owner.ID))
		files, err := c.Backups.List(ctx, owner.ID)
		require.NoError(t, err)
		require.Len(t, files, 1)
		path := filepath.Join(c.Config.Backup.Dir, owner.UUID.String(), files[0].Name)
		if owner.ID == u.ID {
			backup = path
		} else {
			keepBackup = path
		}
	}
	stored := func(owner *ent.User, b *ent.AttachmentBinary) *ent.Attachment {
		row := c.ORM.Attachment.Create().SetBinary(b).SetAttachmentType(domain.AttachmentTypeFavicon).SetName("fixture").SetExtension("png").SetContentType("image/png").SetSize(1)
		if owner != nil {
			row.SetUser(owner)
		}
		return row.SaveX(ctx)
	}
	private := c.ORM.AttachmentBinary.Create().SetBinaryContent([]byte{1}).SaveX(ctx)
	shared := c.ORM.AttachmentBinary.Create().SetBinaryContent([]byte{2}).SaveX(ctx)
	stored(u, private)
	stored(u, shared)
	icon := stored(nil, shared)
	otherFile := stored(other, shared)
	upload, err := c.Uploads.Keep(ctx, u.UUID, "account.csv", strings.NewReader("private"), 128)
	require.NoError(t, err)
	_, err = c.Uploads.Keep(ctx, other.UUID, "account.csv", strings.NewReader("keep"), 128)
	require.NoError(t, err)
	userDir := filepath.Join(c.DataDir, usersDir, u.UUID.String())
	require.DirExists(t, userDir)
	unmanaged := filepath.Join(filepath.Dir(backup), "operator-note.txt")
	require.NoError(t, os.WriteFile(unmanaged, []byte("keep"), 0600))
	api := c.ORM.APIKey.Create().SetUser(u).SetName("fixture").SetTokenHash(strings.Repeat("c", 64)).SetTokenPrefix("fixture").SetScopes([]string{"notes:read"}).SaveX(ctx)
	c.ORM.Session.Create().SetUser(u).SetTokenHash(strings.Repeat("d", 64)).SaveX(ctx)
	// First maintenance after downtime starts the retention period on the actual run.
	closedAt := due.AddDate(0, 0, 4)
	require.NoError(t, c.RunAccountRetention(ctx, closedAt))
	closed := c.ORM.User.GetX(ctx, u.ID)
	require.False(t, closed.IsActive)
	require.True(t, closedAt.Equal(*closed.DeactivatedAt))
	require.Zero(t, c.ORM.Session.Query().Where(session.UserID(u.ID)).CountX(ctx))
	require.Equal(t, domain.APIKeyStatusRevoked, c.ORM.APIKey.GetX(ctx, api.ID).Status)
	purgeAt := closedAt.AddDate(0, 0, 30)
	require.NoError(t, c.RunAccountRetention(ctx, purgeAt.Add(-time.Nanosecond)))
	require.FileExists(t, backup)
	backupDir := c.Config.Backup.Dir
	c.Config.Backup.Dir = ""
	require.ErrorContains(t, c.RunAccountRetention(ctx, purgeAt), "restore the server backup folder")
	require.FileExists(t, backup)
	require.False(t, c.ORM.User.GetX(ctx, u.ID).IsActive)
	c.Config.Backup.Dir = backupDir
	// The filesystem has been cleaned when an interrupted database deletion rolls back.
	_, err = c.Database.DB.ExecContext(ctx, "CREATE TRIGGER stop_purge BEFORE DELETE ON users BEGIN SELECT RAISE(ABORT,'interrupted'); END")
	require.NoError(t, err)
	require.Error(t, c.RunAccountRetention(ctx, purgeAt))
	require.True(t, closedAt.Equal(*c.ORM.User.GetX(ctx, u.ID).DeactivatedAt))
	require.NoFileExists(t, backup)
	_, err = c.Database.DB.ExecContext(ctx, "DROP TRIGGER stop_purge")
	require.NoError(t, err)
	out := make(chan error, 2)
	for range 2 {
		go func() { out <- c.RunAccountRetention(ctx, purgeAt) }()
	}
	require.NoError(t, <-out)
	require.NoError(t, <-out)
	_, err = c.ORM.User.Get(ctx, u.ID)
	require.True(t, ent.IsNotFound(err))
	require.NoDirExists(t, userDir)
	require.NoFileExists(t, filepath.Join(c.DataDir, uploadsDir, uploadName(u.UUID, upload.Token, upload.Ending)))
	require.FileExists(t, unmanaged)
	require.FileExists(t, keepBackup)
	require.True(t, c.ORM.User.GetX(ctx, other.ID).IsActive)
	require.Equal(t, icon.ID, c.ORM.Attachment.GetX(ctx, icon.ID).ID)
	require.Equal(t, otherFile.ID, c.ORM.Attachment.GetX(ctx, otherFile.ID).ID)
	require.Equal(t, 1, c.ORM.AttachmentBinary.Query().CountX(ctx))
	var count int
	require.NoError(t, c.Database.DB.QueryRowContext(ctx, "SELECT count(*) FROM search WHERE user_id=?", u.ID).Scan(&count))
	assert.Zero(t, count)
}

func TestAccountRetention_LastAdminAndMissingBackupMount(t *testing.T) {
	c := newArchiveContainer(t, domain.EditionServer)
	ctx := t.Context()
	now := time.Now().UTC()
	makeAdmin := func(email string) *ent.User {
		return c.ORM.User.Create().SetUserRole(domain.UserRoleAdmin).SetEmail(email).SetSecondFactorConfirmedAt(now).SetSecondFactorSecret([]byte("fixture")).SaveX(ctx)
	}
	one := makeAdmin("one@example.org")
	require.Error(t, SetAccountDeletion(ctx, c.ORM, one, false, now))
	two := makeAdmin("two@example.org")
	require.NoError(t, SetAccountDeletion(ctx, c.ORM, one, false, now))
	require.NoError(t, SetAccountDeletion(ctx, c.ORM, two, false, now))
	require.NoError(t, c.RunAccountRetention(ctx, now.AddDate(0, 0, 7)))
	owners := c.ORM.User.Query().AllX(ctx)
	require.Len(t, owners, 2)
	active := 0
	for _, u := range owners {
		if u.IsActive {
			active++
			require.Nil(t, u.ScheduledDeletionAt)
		} else {
			require.True(t, now.AddDate(0, 0, 7).Equal(*u.DeactivatedAt))
		}
	}
	require.Equal(t, 1, active)
	c.Config.Backup.Dir = filepath.Join(t.TempDir(), "unavailable")
	require.Error(t, c.RunAccountRetention(ctx, now.AddDate(0, 0, 37)))
	require.Equal(t, 2, c.ORM.User.Query().CountX(ctx))
}
