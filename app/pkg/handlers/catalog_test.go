package handlers

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// It needs the database and real routes: forms, nested trails, pickers and bulk filing work without scripts.
func TestCatalog_FormsTreeAndFiling(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	sent := url.Values{"name": {"Root"}, "color": {"blue"}}
	response := post(t, router, "/catalog", sent)
	require.Equal(t, http.StatusSeeOther, response.Code)
	roots, err := c.Repository.CatalogRepository.ListChildren(t.Context(), c.LocalUser.ID, uuid.Nil)
	require.NoError(t, err)
	require.Len(t, roots, 1)
	root := roots[0]
	page := "/library/catalog/" + root.UUID.String()
	parent := root
	for i := 1; i < domain.CatalogLevelMax; i++ {
		response = post(t, router, "/catalog", url.Values{"name": {"Child"}, "color": {"teal"}, "parent": {parent.UUID.String()}})
		require.Equal(t, http.StatusSeeOther, response.Code)
		children, err := c.Repository.CatalogRepository.ListChildren(t.Context(), c.LocalUser.ID, parent.UUID)
		require.NoError(t, err)
		require.Len(t, children, 1)
		parent = children[0]
	}
	response = post(t, router, "/catalog", url.Values{"name": {"Too deep"}, "color": {"blue"}, "parent": {parent.UUID.String()}})
	require.Equal(t, http.StatusUnprocessableEntity, response.Code)
	assert.Contains(t, response.Body.String(), "at most five levels")
	response = post(t, router, "/catalog", url.Values{"name": {strings.Repeat("x", 101)}, "color": {"blue"}})
	require.Equal(t, http.StatusUnprocessableEntity, response.Code)
	assert.Contains(t, response.Body.String(), "100 characters")
	response = post(t, router, "/catalog", url.Values{"name": {strings.Repeat("é", 51)}, "color": {"blue"}})
	require.Equal(t, http.StatusUnprocessableEntity, response.Code, "the schema's byte limit is a field error")
	assert.Contains(t, response.Body.String(), "Use fewer characters")

	require.Equal(t, http.StatusBadRequest, post(t, router, "/catalog/"+root.UUID.String()+"/move", url.Values{"parent": {parent.UUID.String()}}).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, "/catalog/"+root.UUID.String(), url.Values{"name": {"Renamed"}, "color": {"red"}}).Code)
	edit := tests.NewRequest(t, router, "/catalog/"+parent.UUID.String()+"/edit").Do().Document()
	assertFrame(t, edit, "Edit catalog")
	assert.Equal(t, 1, edit.Find(`main button[data-variant="accent"]`).Length(), "Save is the one primary action")
	tag, err := c.ORM.Tag.Create().SetUserID(c.LocalUser.ID).SetName("Reading").Save(t.Context())
	require.NoError(t, err)
	tagPath := "/catalog/" + root.UUID.String() + "/tags"
	require.Equal(t, http.StatusSeeOther, post(t, router, tagPath, url.Values{"tag": {tag.UUID.String()}}).Code)
	tagPicker := tests.NewRequest(t, router, tagPath).Do().Document()
	assert.Equal(t, 1, tagPicker.Find(`input[name="tag"][checked]`).Length())

	deepest := tests.NewRequest(t, router, "/library/catalog/"+parent.UUID.String()).Do().Document()
	assert.Contains(t, deepest.Find(".lw-trail").Text(), "Renamed")
	assert.Contains(t, tests.NewRequest(t, router, page).Do().Body.String(), "Open Child")
	link := newLink(t, c, c.LocalUser, "Filed link", "https://example.com/")
	document := "/document/" + link.UUID.String() + "/catalogs"
	require.Equal(t, http.StatusOK, tests.NewRequest(t, router, document).Do().Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, document, url.Values{"catalog": {root.UUID.String(), parent.UUID.String()}}).Code)
	assert.Contains(t, tests.NewRequest(t, router, page).Do().Body.String(), "Filed link")
	assert.NotContains(t, tests.NewRequest(t, router, "/library/unsorted").Do().Body.String(), "Filed link")
	assert.Contains(t, tests.NewRequest(t, router, "/link/"+link.UUID.String()+"/pane").Do().Body.String(), "Renamed")
	require.Equal(t, http.StatusSeeOther, post(t, router, "/library/bulk?action="+bulkRemoveCatalog, url.Values{"item": {link.UUID.String()}, "catalog": {root.UUID.String()}}).Code)
	catalogs, err := c.Repository.CatalogRepository.ListCatalogsOfDocument(t.Context(), c.LocalUser.ID, link.UUID)
	require.NoError(t, err)
	require.Len(t, catalogs, 1)
	require.Equal(t, http.StatusSeeOther, post(t, router, "/library/bulk?action="+bulkAddCatalog, url.Values{"item": {link.UUID.String()}, "catalog": {root.UUID.String()}}).Code)
	require.Equal(t, http.StatusOK, post(t, router, "/catalog/"+root.UUID.String()+"/delete", nil).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, "/catalog/"+root.UUID.String()+"/delete", url.Values{"confirmed": {"1"}}).Code)
	assert.Contains(t, tests.NewRequest(t, router, "/library/unsorted").Do().Body.String(), "Filed link")
	_, err = c.Repository.CatalogRepository.GetCatalogByUUID(t.Context(), c.LocalUser.ID, parent.UUID)
	assert.True(t, ent.IsNotFound(err))
}

// Every chooser must identify the parent, including panes whose level-ordered input is not a tree walk.
func TestCatalog_ChoicesIdentifyDuplicateChildNames(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	for _, name := range []string{"A", "B"} {
		root, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner, domain.CatalogParams{Name: name, Color: domain.ColorBlue})
		require.NoError(t, err)
		_, err = c.Repository.CatalogRepository.CreateCatalog(ctx, owner, domain.CatalogParams{Name: "Inbox", Color: domain.ColorBlue, Parent: root.UUID})
		require.NoError(t, err)
	}
	link := newLink(t, c, c.LocalUser, "Link", "https://example.invalid/")
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner, domain.NoteParams{Title: "Note"})
	require.NoError(t, err)
	for _, path := range []string{"/catalog/new", "/document/" + link.UUID.String() + "/catalogs", "/link/" + link.UUID.String() + "/pane", "/note/" + note.UUID.String() + "/pane"} {
		response := tests.NewRequest(t, router, path).Do()
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		assert.Contains(t, response.Document().Text(), "A › Inbox", path)
		assert.Contains(t, response.Document().Text(), "B › Inbox", path)
	}
}

func TestCatalog_BulkChoicesIdentifyPathAndUUID(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	var children []*ent.Catalog
	for _, name := range []string{"A", "B"} {
		root, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner, domain.CatalogParams{Name: name, Color: domain.ColorBlue})
		require.NoError(t, err)
		child, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner, domain.CatalogParams{Name: "Inbox", Color: domain.ColorBlue, Parent: root.UUID})
		require.NoError(t, err)
		children = append(children, child)
	}
	link := newLink(t, c, c.LocalUser, "Filed link", "https://example.invalid/choices")
	for _, action := range []string{bulkAddCatalog, bulkRemoveCatalog} {
		path := "/library/bulk?action=" + action
		response := post(t, router, path, url.Values{"item": {link.UUID.String()}})
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		for i, name := range []string{"A", "B"} {
			option := response.Document().Find(`select[name="catalog"] option[value="` + children[i].UUID.String() + `"]`)
			assert.Equal(t, name+" › Inbox", option.Text(), action)
			assert.Equal(t, 1, option.Length())
			result := post(t, router, path, url.Values{"item": {link.UUID.String()}, "catalog": {children[i].UUID.String()}})
			require.Equal(t, http.StatusSeeOther, result.Code, result.Body.String())
			filed, err := c.Repository.CatalogRepository.ListCatalogsOfDocument(ctx, owner, link.UUID)
			require.NoError(t, err)
			if action == bulkAddCatalog {
				assert.Len(t, filed, i+1)
			} else {
				assert.Len(t, filed, len(children)-i-1)
			}
		}
	}
}
