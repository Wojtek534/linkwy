package handlers

import (
	"bytes"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/document"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// archiveOf returns the account's library as its archive.
func archiveOf(t *testing.T, c *services.Container, owner *ent.User) []byte {
	t.Helper()
	var out bytes.Buffer
	require.NoError(t, c.Archives.Export(t.Context(), owner, &out))
	return out.Bytes()
}

// documentsOf returns how many links, notes and headers the account holds.
func documentsOf(t *testing.T, c *services.Container, owner *ent.User) int {
	t.Helper()
	count, err := c.ORM.Document.Query().Where(document.UserID(owner.ID)).Count(t.Context())
	require.NoError(t, err)
	return count
}

// It needs the database: Export everything downloads the library as one archive, and the import reads
// it as one more kind of file — into an empty library, once.
func TestTransfer_Archive_ExportsEverythingAndImportsIntoAnEmptyLibrary(t *testing.T) {
	source, from, _ := newRouter(t, domain.EditionDesktop)
	newLink(t, from, from.LocalUser, "The specification", "https://go.dev/ref/spec")
	_, err := from.Repository.DocumentRepository.CreateNote(t.Context(), from.LocalUser.ID, domain.NoteParams{Title: "Questions", Content: "# Questions\n"})
	require.NoError(t, err)

	settings := tests.NewRequest(t, source, "/settings/import-export").Do()
	require.Equal(t, http.StatusOK, settings.Code)
	assert.Equal(t, 1, settings.Document().Find(`a[href="/export/archive"]`).Length(), "Out of Linkwy offers Export everything")
	download := tests.NewRequest(t, source, "/export/archive").Do()
	require.Equal(t, http.StatusOK, download.Code, download.Body.String())
	assert.Regexp(t, `^attachment; filename=linkwy-\d{4}-\d{2}-\d{2}\.zip$`, download.Header().Get("Content-Disposition"))
	assert.Equal(t, "application/zip", download.Header().Get("Content-Type"))
	assert.Equal(t, "private, no-store", download.Header().Get("Cache-Control"))
	assert.Equal(t, "nosniff", download.Header().Get("X-Content-Type-Options"))
	archive := download.Body.Bytes()
	require.True(t, services.IsArchive(bytes.NewReader(archive), int64(len(archive))))

	router, c, _ := newRouter(t, domain.EditionDesktop)
	post := func(path string, form url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Header("Sec-Fetch-Site", sameOrigin).Post(form).Do()
	}
	upload := func(file []byte) *tests.Response {
		return tests.NewRequest(t, router, "/import").Header("Sec-Fetch-Site", sameOrigin).PostFile("file", "linkwy-2026-12-05.zip", file).Do()
	}
	sent := upload(archive)
	require.Equal(t, http.StatusSeeOther, sent.Code, sent.Body.String())
	preview := sent.Header().Get("Location")
	page := tests.NewRequest(t, router, preview).Do()
	require.Equal(t, http.StatusOK, page.Code, page.Body.String())
	assert.Contains(t, page.Body.String(), "Your library is empty")
	assert.Contains(t, page.Body.String(), "What the archive holds")
	assert.Equal(t, 1, page.Document().Find(`.lw-columns[data-variant="wide-end"]`).Length(), "the preview stands two parts to three")
	assert.Zero(t, page.Document().Find(`a[href="`+preview+`/replace"]`).Length(), "nothing is to be replaced")
	assert.Zero(t, documentsOf(t, c, c.LocalUser), "a preview writes nothing")

	imported := post(preview, url.Values{})
	require.Equal(t, http.StatusOK, imported.Code, imported.Body.String())
	assert.Contains(t, imported.Body.String(), "Archive imported")
	assert.Equal(t, 2, documentsOf(t, c, c.LocalUser))
	replay := post(preview, url.Values{})
	assert.Equal(t, http.StatusOK, replay.Code)
	assert.Contains(t, replay.Body.String(), "already imported")
	assert.Equal(t, 2, documentsOf(t, c, c.LocalUser), "a token confirmed twice imports once")

	// What is no whole archive is refused beside the field, and nothing of it waits.
	broken := upload(append(append([]byte{}, archive[:len(archive)/2]...), archive[len(archive)-200:]...))
	assert.Equal(t, http.StatusUnprocessableEntity, broken.Code)
}

// It needs the database: where the library holds anything the import is refused and the upload waits;
// Replace this library asks on a page of its own, and the desktop copies the database aside first.
func TestTransfer_Archive_ReplacesALibraryOnlyWhenAsked(t *testing.T) {
	_, from, _ := newRouter(t, domain.EditionDesktop)
	newLink(t, from, from.LocalUser, "The specification", "https://go.dev/ref/spec")
	archive := archiveOf(t, from, from.LocalUser)

	router, c, _ := newRouter(t, domain.EditionDesktop)
	newLink(t, c, c.LocalUser, "Mine", "https://example.com/mine")
	newLink(t, c, c.LocalUser, "Mine too", "https://example.com/mine-too")
	post := func(path string, form url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Header("Sec-Fetch-Site", sameOrigin).Post(form).Do()
	}
	sent := tests.NewRequest(t, router, "/import").Header("Sec-Fetch-Site", sameOrigin).PostFile("file", "library.zip", archive).Do()
	require.Equal(t, http.StatusSeeOther, sent.Code, sent.Body.String())
	preview := sent.Header().Get("Location")

	page := tests.NewRequest(t, router, preview).Do()
	require.Equal(t, http.StatusOK, page.Code)
	assert.Contains(t, page.Body.String(), "Your library is not empty")
	assert.Equal(t, 1, page.Document().Find(`a[href="`+preview+`/replace"]`).Length(), "the preview offers Replace this library")
	assert.Zero(t, page.Document().Find(`form[action="`+preview+`"]`).Length(), "and no plain import")

	refused := post(preview, url.Values{})
	assert.Equal(t, http.StatusUnprocessableEntity, refused.Code, "an import sent all the same")
	assert.Equal(t, 2, documentsOf(t, c, c.LocalUser))

	ask := tests.NewRequest(t, router, preview+"/replace").Do()
	require.Equal(t, http.StatusOK, ask.Code, "the refused import left the upload waiting")
	form := ask.Document().Find(`form[action="` + preview + `/replace"]`)
	require.Equal(t, 1, form.Length())
	assert.Equal(t, 1, form.Find(`input[type="hidden"][name="confirmed"][value="1"]`).Length())
	assert.Equal(t, 1, form.Find(`button[type="submit"][data-variant="danger"]`).Length(), "the action that removes is set apart")
	assert.Contains(t, ask.Body.String(), "1 links, 0 notes")

	unasked := post(preview+"/replace", url.Values{})
	assert.Equal(t, http.StatusSeeOther, unasked.Code, "a replace nobody confirmed leads back to the page that asks")
	assert.Equal(t, 2, documentsOf(t, c, c.LocalUser))

	replaced := post(preview+"/replace", url.Values{"confirmed": {"1"}})
	require.Equal(t, http.StatusOK, replaced.Code, replaced.Body.String())
	assert.Contains(t, replaced.Body.String(), "Library replaced")
	assert.Equal(t, 1, documentsOf(t, c, c.LocalUser))
	titles, err := c.ORM.Document.Query().Where(document.UserID(c.LocalUser.ID)).Select(document.FieldTitle).Strings(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{"The specification"}, titles)
	entries, err := os.ReadDir(c.DataDir)
	require.NoError(t, err)
	copies := 0
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "linkwy.db.bak-") {
			copies++
			assert.Contains(t, replaced.Body.String(), entry.Name(), "the result names the copy")
		}
	}
	assert.Equal(t, 1, copies, "the desktop copied the database aside before it replaced the library")
	assert.Equal(t, http.StatusOK, post(preview+"/replace", url.Values{"confirmed": {"1"}}).Code)
	assert.Equal(t, 1, documentsOf(t, c, c.LocalUser), "a replace confirmed twice replaces once")
}

// It needs the database: an account's archive, its export and its replace are no other account's, and a
// server copies no database for a user.
func TestTransfer_Archive_Access(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	ctx := t.Context()
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(ctx)
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(ctx)
	require.NoError(t, err)
	newLink(t, c, owner, "Private title", "https://private.example.com/")
	newLink(t, c, other, "The other's own", "https://other.example.com/")
	archive := archiveOf(t, c, owner)
	upload, err := c.Uploads.Keep(ctx, owner.UUID, "library.zip", bytes.NewReader(archive), int64(len(archive)))
	require.NoError(t, err)
	cookie := signIn(t, c, other)
	get := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	send := func(path string, form url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(form).Do()
	}
	assert.Equal(t, http.StatusNotFound, get("/import/"+upload.Token).Code)
	assert.Equal(t, http.StatusNotFound, get("/import/"+upload.Token+"/replace").Code)
	assert.Equal(t, http.StatusNotFound, send("/import/"+upload.Token, url.Values{}).Code)
	assert.Equal(t, http.StatusNotFound, send("/import/"+upload.Token+"/replace", url.Values{"confirmed": {"1"}}).Code)
	assert.Equal(t, 1, documentsOf(t, c, other), "the other account's library is as it was")
	kept, err := c.Uploads.Open(owner.UUID, upload.Token)
	require.NoError(t, err, "and the owner's upload still waits")
	require.NoError(t, kept.Close())

	mine := get("/export/archive")
	require.Equal(t, http.StatusOK, mine.Code)
	read, err := c.Archives.Read(bytes.NewReader(mine.Body.Bytes()), int64(mine.Body.Len()))
	require.NoError(t, err)
	require.Len(t, read.Links, 1)
	assert.Equal(t, "The other's own", read.Links[0].Title, "an account exports its own library alone")

	// The other account replaces its own library with the owner's archive, sent as its own upload.
	sent := tests.NewRequest(t, router, "/import").Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).PostFile("file", "library.zip", archive).Do()
	require.Equal(t, http.StatusSeeOther, sent.Code, sent.Body.String())
	replaced := send(sent.Header().Get("Location")+"/replace", url.Values{"confirmed": {"1"}})
	require.Equal(t, http.StatusOK, replaced.Code, replaced.Body.String())
	assert.Equal(t, 1, documentsOf(t, c, owner), "the owner's library is untouched")
	entries, err := os.ReadDir(c.DataDir)
	require.NoError(t, err)
	for _, entry := range entries {
		assert.NotContains(t, entry.Name(), ".bak-", "a server copies no database for one account's restore")
	}
}
