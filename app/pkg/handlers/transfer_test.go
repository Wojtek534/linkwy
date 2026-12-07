package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func TestTransfer_CompletionExplainsSampleAndImportsEveryRow(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	var file strings.Builder
	file.WriteString("Title,Content\n")
	for i := range 605 {
		fmt.Fprintf(&file, "Note %d,Text %d\n", i, i)
	}
	response := tests.NewRequest(t, router, "/import").Header("Sec-Fetch-Site", sameOrigin).PostFile("file", "notes.csv", []byte(file.String())).Do()
	require.Equal(t, http.StatusSeeOther, response.Code)
	result := tests.NewRequest(t, router, response.Header().Get("Location")).Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{}).Do()
	require.Equal(t, http.StatusOK, result.Code, result.Body.String())
	assert.Contains(t, result.Body.String(), "Showing 50 of 605 result rows. The totals above cover the whole import.")
	assert.Equal(t, 605, c.ORM.Document.Query().CountX(t.Context()))
	assert.Len(t, result.Document().Find("table tbody tr").Nodes, 50)
}

func TestTransfer_UploadPreviewConfirmReplayAndCancel(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	sent := []byte(`{"links":[{"url":"https://example.com/a","title":"A"},{"url":"javascript:bad","title":"Refused"}]}`)
	response := tests.NewRequest(t, router, "/import").Header("Sec-Fetch-Site", sameOrigin).PostFile("file", "links.json", sent).Do()
	require.Equal(t, http.StatusSeeOther, response.Code, response.Body.String())
	preview := response.Header().Get("Location")
	require.True(t, strings.HasPrefix(preview, "/import/"))
	page := tests.NewRequest(t, router, preview).Do()
	require.Equal(t, http.StatusOK, page.Code, page.Body.String())
	assert.Contains(t, page.Body.String(), "Preview import")
	assert.Contains(t, page.Body.String(), "Refused")
	assert.Contains(t, page.Body.String(), `data-variant="wide-end"`)
	assert.Contains(t, page.Body.String(), `name="robots" content="noindex"`)
	assert.Zero(t, c.ORM.Document.Query().CountX(t.Context()))
	confirm := func() *tests.Response {
		return tests.NewRequest(t, router, preview).Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{}).Do()
	}
	result := confirm()
	require.Equal(t, http.StatusOK, result.Code, result.Body.String())
	assert.Contains(t, result.Body.String(), "Import complete")
	assert.Equal(t, 1, c.ORM.Document.Query().CountX(t.Context()))
	replay := confirm()
	assert.Equal(t, http.StatusOK, replay.Code)
	assert.Contains(t, replay.Body.String(), "already imported")
	assert.Equal(t, 1, c.ORM.Document.Query().CountX(t.Context()))
	response = tests.NewRequest(t, router, "/import").Header("Sec-Fetch-Site", sameOrigin).PostFile("file", "links.csv", []byte("URL,Title\nhttps://example.com/b,B\n")).Do()
	require.Equal(t, http.StatusSeeOther, response.Code)
	path := response.Header().Get("Location")
	cancelled := tests.NewRequest(t, router, path+"/cancel").Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{}).Do()
	assert.Equal(t, http.StatusSeeOther, cancelled.Code)
	assert.Equal(t, http.StatusNotFound, tests.NewRequest(t, router, path).Do().Code)
	bad := tests.NewRequest(t, router, "/import").Header("Sec-Fetch-Site", sameOrigin).PostFile("file", "bad.json", []byte(`{"links":[],"unknown":true}`)).Do()
	assert.Equal(t, http.StatusUnprocessableEntity, bad.Code)
	assert.Contains(t, bad.Body.String(), "unknown field")
}

func TestTransfer_SettingsDownloadsAndWorkpodMenu(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	newLink(t, c, c.LocalUser, "=1+1", "https://example.com/a")
	_, err := c.Repository.DocumentRepository.CreateNote(ctx, owner, domain.NoteParams{Title: "Note", Content: "**words**\n"})
	require.NoError(t, err)
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner, domain.WorkpodParams{Name: "My work", Color: domain.ColorBlue})
	require.NoError(t, err)
	for _, path := range []string{"/import", "/settings/import-export", "/workpod/" + pod.UUID.String()} {
		response := tests.NewRequest(t, router, path).Do()
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	}
	settings := tests.NewRequest(t, router, "/settings/import-export").Do().Body.String()
	assert.Contains(t, settings, "Into Linkwy")
	assert.Contains(t, settings, "Out of Linkwy")
	assert.Contains(t, settings, "Choose catalog and tag templates")
	for _, path := range []string{"links.csv", "links.html", "links.json", "notes.csv", "notes.html", "notes.json", "notes.zip", "catalogs.json"} {
		t.Run(path, func(t *testing.T) {
			response := tests.NewRequest(t, router, "/export/"+path).Do()
			require.Equal(t, http.StatusOK, response.Code, response.Body.String())
			assert.Contains(t, response.Header().Get("Content-Disposition"), "attachment;")
			assert.Equal(t, "private, no-store", response.Header().Get("Cache-Control"))
			assert.Equal(t, "nosniff", response.Header().Get("X-Content-Type-Options"))
			if path == "links.csv" {
				assert.Contains(t, response.Body.String(), "'=1+1")
			}
		})
	}
	response := tests.NewRequest(t, router, "/workpod/"+pod.UUID.String()+"/export").Do()
	require.Equal(t, http.StatusOK, response.Code)
	var file domain.WorkpodFile
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &file))
	assert.Equal(t, "My work", file.Name)
}

func TestTransfer_EmptyMarkdownExplainsMissingDownload(t *testing.T) {
	router, _, _ := newRouter(t, domain.EditionDesktop)
	response := tests.NewRequest(t, router, "/export/notes.zip").Do()
	assert.Equal(t, http.StatusBadRequest, response.Code, response.Body.String())
	assert.Contains(t, response.Body.String(), "There are no live notes")
	assert.Empty(t, response.Header().Get("Content-Disposition"))
}

func TestTransfer_NullNoteIsRejectedBeforePreview(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	response := tests.NewRequest(t, router, "/import").Header("Sec-Fetch-Site", sameOrigin).PostFile("file", "notes.json", []byte(`{"notes":[null]}`)).Do()
	assert.Equal(t, http.StatusUnprocessableEntity, response.Code, response.Body.String())
	assert.Contains(t, response.Body.String(), "a document must be a JSON object")
	assert.Empty(t, response.Header().Get("Location"))
	assert.Zero(t, c.ORM.Document.Query().CountX(t.Context()))
}
