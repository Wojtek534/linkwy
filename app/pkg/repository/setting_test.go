package repository_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetting_BackupFolderIsAccountScoped(t *testing.T) {
	c, owner, other := twoUsers(t)
	repo := c.Repository.UserSettingRepository
	require.NoError(t, repo.SetBackupDir(t.Context(), owner.ID, "/tmp/backup-test"))
	setting, err := repo.GetUserSetting(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Equal(t, "/tmp/backup-test", setting.BackupDir)
	untouched, err := repo.GetUserSetting(t.Context(), other.ID)
	require.NoError(t, err)
	assert.Empty(t, untouched.BackupDir)
	require.NoError(t, repo.SetBackupDir(t.Context(), owner.ID, ""))
	setting, err = repo.GetUserSetting(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.Empty(t, setting.BackupDir)
}
