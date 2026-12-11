package handlers

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func TestSettingsBackups_DesktopFolderBackupAndRestore(t *testing.T) {
	router, c, log := newRouter(t, domain.EditionDesktop)
	folder := t.TempDir()
	post := func(path string, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	for _, dir := range []string{"relative", c.DataDir, filepath.Join(folder, "missing")} {
		assert.Equal(t, http.StatusBadRequest, post(backupsPath+"/folder", url.Values{"dir": {dir}}).Code)
	}
	response := post(backupsPath+"/folder", url.Values{"dir": {folder}})
	require.Equal(t, http.StatusBadRequest, response.Code)
	require.NoError(t, c.Repository.UserSettingRepository.SetBackupDir(t.Context(), c.LocalUser.ID, folder))
	_, err := c.Repository.DocumentRepository.CreateNote(t.Context(), c.LocalUser.ID, domain.NoteParams{Title: "Saved", Content: "Original"})
	require.NoError(t, err)
	response = post(backupsPath+"/now", url.Values{})
	require.Equal(t, http.StatusSeeOther, response.Code, response.Body.String())
	files, err := c.Backups.List(t.Context(), c.LocalUser.ID)
	require.NoError(t, err)
	require.Len(t, files, 1)
	settings := tests.NewRequest(t, router, "/settings/import-export").Do()
	require.Equal(t, http.StatusOK, settings.Code, settings.Body.String())
	for _, text := range []string{"Back up now", "Choose folder…", "Selected folder", "Turn off daily backups", "Last backup", "Completed", "Restore…", folder} {
		assert.Contains(t, settings.Body.String(), text)
	}
	assert.NotContains(t, settings.Body.String(), ">Download</a></li>")
	path := backupsPath + "/" + files[0].Name
	assert.Equal(t, http.StatusNotFound, tests.NewRequest(t, router, path).Do().Code)
	_, err = c.Repository.DocumentRepository.CreateNote(t.Context(), c.LocalUser.ID, domain.NoteParams{Title: "Later", Content: "Later"})
	require.NoError(t, err)
	ask := tests.NewRequest(t, router, path+"/restore").Do()
	require.Equal(t, http.StatusOK, ask.Code, ask.Body.String())
	assert.Contains(t, ask.Body.String(), "Restore the backup of")
	assert.Contains(t, ask.Body.String(), "Notes")
	assert.Contains(t, ask.Body.String(), `name="robots" content="noindex"`)
	response = post(path+"/restore", url.Values{})
	assert.Equal(t, http.StatusSeeOther, response.Code)
	assert.Equal(t, 2, c.ORM.Document.Query().CountX(t.Context()))
	response = post(path+"/restore", backupConfirmationFields(t, ask.Body.String()))
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	assert.Equal(t, 1, c.ORM.Document.Query().CountX(t.Context()))
	assert.Contains(t, log.String(), `"msg":"a backup was restored"`, "a restore leaves a security event (SY63)")
	assert.Contains(t, log.String(), c.LocalUser.UUID.String())
	aside, err := filepath.Glob(filepath.Join(c.DataDir, "linkwy.db.bak-*"))
	require.NoError(t, err)
	require.Len(t, aside, 1)
	// The status remains visible when a later attempt cannot open the folder.
	require.NoError(t, os.Remove(filepath.Join(folder, files[0].Name)))
	require.NoError(t, os.Remove(folder))
	response = post(backupsPath+"/now", url.Values{})
	require.Equal(t, http.StatusSeeOther, response.Code)
	settings = tests.NewRequest(t, router, "/settings/import-export").Do()
	require.Equal(t, http.StatusOK, settings.Code)
	assert.Contains(t, settings.Body.String(), "Failed:")
	assert.Contains(t, settings.Body.String(), "cannot be read")
	response = post(backupsPath+"/folder", url.Values{"dir": {""}})
	require.Equal(t, http.StatusSeeOther, response.Code)
	settings = tests.NewRequest(t, router, "/settings/import-export").Do()
	assert.Contains(t, settings.Body.String(), "No folder selected. Daily backups are off.")
	assert.NotContains(t, settings.Body.String(), "Turn off daily backups")
}
