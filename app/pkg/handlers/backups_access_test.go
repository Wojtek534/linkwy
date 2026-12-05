package handlers

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func TestBackups_AccessAndServerEdition(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	c.Config.Backup.Dir = t.TempDir()
	ctx := t.Context()
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(ctx)
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(ctx)
	require.NoError(t, err)
	newLink(t, c, owner, "Private backup title", "https://private.example.com/")
	require.NoError(t, c.Backups.BackUpNow(ctx, owner.ID))
	files, err := c.Backups.List(ctx, owner.ID)
	require.NoError(t, err)
	require.Len(t, files, 1)
	path := backupsPath + "/" + files[0].Name
	otherCookie := signIn(t, c, other)
	for _, tt := range []struct {
		name, path string
		post       bool
	}{
		{"download", path, false}, {"restore page", path + "/restore", false}, {"restore", path + "/restore", true}, {"server folder", backupsPath + "/folder", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := tests.NewRequest(t, router, tt.path).Host(serverHost).Cookie(otherCookie)
			if tt.post {
				request = request.Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{fieldConfirmed: {confirmedYes}, "dir": {t.TempDir()}})
			}
			response := request.Do()
			assert.Equal(t, http.StatusNotFound, response.Code, response.Body.String())
		})
	}
	settings := tests.NewRequest(t, router, "/settings/import-export").Host(serverHost).Cookie(otherCookie).Do()
	require.Equal(t, http.StatusOK, settings.Code)
	assert.NotContains(t, settings.Body.String(), files[0].Name)
	assert.NotContains(t, settings.Body.String(), c.Config.Backup.Dir)
	assert.NotContains(t, settings.Body.String(), "Save backup folder")
	cookie := signIn(t, c, owner)
	download := tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	require.Equal(t, http.StatusOK, download.Code, download.Body.String())
	assert.Contains(t, download.Header().Get("Content-Disposition"), files[0].Name)
	assert.Equal(t, "private, no-store", download.Header().Get("Cache-Control"))
	assert.Equal(t, "application/zip", download.Header().Get("Content-Type"))
	settings = tests.NewRequest(t, router, "/settings/import-export").Host(serverHost).Cookie(cookie).Do()
	assert.Contains(t, settings.Body.String(), "Download")
	for _, path := range []string{backupsPath + "/now", backupsPath + "/folder"} {
		response := tests.NewRequest(t, router, path).Host(serverHost).Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{}).Do()
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	assert.Equal(t, 1, c.ORM.Document.Query().CountX(ctx))
}
