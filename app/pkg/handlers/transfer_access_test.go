package handlers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func TestTransfer_Access(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	ctx := t.Context()
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(ctx)
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(ctx)
	require.NoError(t, err)
	newLink(t, c, owner, "Private title", "https://private.example.com/")
	pod, err := c.Repository.WorkpodRepository.CreateWorkpod(ctx, owner.ID, domain.WorkpodParams{Name: "Private pod", Color: domain.ColorBlue})
	require.NoError(t, err)
	upload, err := c.Uploads.Keep(ctx, owner.UUID, "links.csv", strings.NewReader("URL\nhttps://example.com/\n"), 1024)
	require.NoError(t, err)
	cookie := signIn(t, c, other)
	get := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	send := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{}).Do()
	}
	for _, path := range []string{"/import/" + upload.Token, "/workpod/" + pod.UUID.String() + "/export"} {
		assert.Equal(t, http.StatusNotFound, get(path).Code, path)
	}
	for _, path := range []string{"/import/" + upload.Token, "/import/" + upload.Token + "/cancel"} {
		assert.Equal(t, http.StatusNotFound, send(path).Code, path)
	}
	kept, err := c.Uploads.Open(owner.UUID, upload.Token)
	require.NoError(t, err)
	require.NoError(t, kept.Close())
	for _, path := range []string{"/import", "/settings/import-export", "/export/links.csv", "/export/links.html", "/export/links.json", "/export/notes.csv", "/export/notes.html", "/export/notes.json", "/export/notes.zip", "/export/catalogs.json"} {
		response := get(path)
		expected := http.StatusOK
		if path == "/export/notes.zip" {
			expected = http.StatusBadRequest
		}
		assert.Equal(t, expected, response.Code, path)
		assert.NotContains(t, response.Body.String(), "Private title")
		assert.NotContains(t, response.Body.String(), "private.example.com")
	}
	response := tests.NewRequest(t, router, "/import").Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).PostFile("file", "notes.json", []byte(`{"notes":[{"title":"Mine","content":"text"}]}`)).Do()
	require.Equal(t, http.StatusSeeOther, response.Code, response.Body.String())
	assert.Equal(t, http.StatusOK, get(response.Header().Get("Location")).Code)
	exported := get("/export/links.json")
	var links domain.LinksFile
	require.NoError(t, json.Unmarshal(exported.Body.Bytes(), &links))
	assert.Empty(t, links.Links)
}
