package services

import (
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// copyFile copies one file to a new place.
func copyFile(from, to string) error {
	source, err := os.Open(from)
	if err != nil {
		return err
	}
	defer source.Close()
	target, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, dataFileMode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(target, source); err != nil {
		_ = target.Close() // the copy already failed
		return err
	}
	return target.Close()
}

// It needs the database: the whole container, built as the program builds it, on a temporary file.
func TestNewContainer_BuildsOnATemporaryFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LW_DATA_DIR", dir)
	t.Setenv("LW_EDITION", "desktop")

	c, err := NewContainer(t.Context(), "test")
	require.NoError(t, err)
	assert.Equal(t, domain.EditionDesktop, c.Config.Edition)
	assert.FileExists(t, c.Database.Path)

	owner := c.LocalUser
	require.NotNil(t, owner, "the desktop makes its one user at the first start")
	assert.Equal(t, domain.LocalUserEmail, owner.Email)
	assert.Equal(t, domain.UserRoleAdmin, owner.UserRole)
	assert.Equal(t, 7, int(owner.UUID.Version()))
	assert.Len(t, c.EncryptionKey, encryptionKeySize)

	note, err := c.ORM.Document.Create().
		SetUser(owner).
		SetDocumentType(domain.DocumentTypeNote).
		SetTitle("First note").
		SetContent("Kept in one file.").
		Save(t.Context())
	require.NoError(t, err)
	assert.Equal(t, domain.DocumentStateActive, note.DocumentState)
	assert.Equal(t, 1, note.Version)

	found, err := c.ORM.Document.Query().Where(document.UserID(owner.ID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, note.UUID, found.UUID)
	assert.WithinDuration(t, note.CreatedAt, found.CreatedAt, 0, "a time reads back as it was written")
	_, offset := found.CreatedAt.Zone()
	assert.Zero(t, offset, "a time is stored in UTC")
	var stored string
	require.NoError(t, c.Database.DB.QueryRowContext(t.Context(), `SELECT CAST(created_at AS text) FROM documents`).Scan(&stored))
	assert.Regexp(t, `^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}[.\d]*\+00:00$`, stored, "in the form SQLite's own date functions read")

	_, err = c.ORM.Document.Create().SetUserID(owner.ID + 1).SetDocumentType(domain.DocumentTypeLink).Save(t.Context())
	require.Error(t, err, "a document needs its owner: foreign keys are on")

	require.NoError(t, c.Shutdown(t.Context()))

	again, err := NewContainer(t.Context(), "test")
	require.NoError(t, err, "the same file opens a second time")
	assert.Equal(t, owner.ID, again.LocalUser.ID, "and finds the same user")
	assert.Equal(t, c.EncryptionKey, again.EncryptionKey, "and the same key")
	users, err := again.ORM.User.Query().Count(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, users)
	count, err := again.ORM.Document.Query().Count(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, count)
	require.NoError(t, again.Shutdown(t.Context()))
}

// It needs the database: settings no edition can run with must stop the start before a file is touched.
func TestNewContainer_StopsOnBadSettings(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LW_DATA_DIR", dir)
	t.Setenv("LW_EDITION", "cloud")

	_, err := NewContainer(t.Context(), "test")
	require.ErrorContains(t, err, `edition "cloud"`)
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}
