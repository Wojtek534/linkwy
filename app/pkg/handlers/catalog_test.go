package handlers

import (
	"fmt"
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
	for i := 1; i < domain.CatalogLevels; i++ {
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

	require.Equal(t, http.StatusUnprocessableEntity, post(t, router, "/catalog/"+root.UUID.String()+"/move", url.Values{"parent": {parent.UUID.String()}}).Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, "/catalog/"+root.UUID.String(), url.Values{"name": {"Renamed"}, "color": {"red"}}).Code)
	edit := tests.NewRequest(t, router, "/catalog/"+parent.UUID.String()+"/edit").Do().Document()
	assertFrame(t, edit, "Edit catalog")
	panel := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Header("X-Linkwy-Dialog", "1").Do()
	}
	create := panel("/catalog/new?parent=" + root.UUID.String()).Document()
	assert.Equal(t, root.UUID.String(), create.Find("dialog[data-side-panel] select[name=parent] option[selected]").AttrOr("value", ""))
	settings := panel("/catalog/" + root.UUID.String() + "/edit").Document()
	assert.Equal(t, 2, settings.Find(`dialog.lw-pane > header > [data-panel-close] + [data-pane-tabs] [data-tabs]:not([data-variant]) a`).Length())
	assert.Equal(t, 1, settings.Find("dialog[data-side-panel] [data-iconpicker]").Length())
	assert.Equal(t, 1, settings.Find("[data-task-view] select[name=parent]").Length())
	assert.Equal(t, 1, settings.Find("[data-task-view] [data-sortable]").Length())
	assert.Equal(t, 1, edit.Find(`main button[data-variant="accent"]`).Length(), "Save is the one primary action")
	tag, err := c.ORM.Tag.Create().SetUserID(c.LocalUser.ID).SetName("Reading").Save(t.Context())
	require.NoError(t, err)
	tagPath := "/catalog/" + root.UUID.String() + "/tags"
	require.Equal(t, http.StatusSeeOther, post(t, router, tagPath, url.Values{"tag": {tag.UUID.String()}}).Code)
	tagPicker := tests.NewRequest(t, router, tagPath).Do().Document()
	assert.Equal(t, 1, tagPicker.Find(`input[name="tag"][checked]`).Length())

	deepest := tests.NewRequest(t, router, "/library/catalog/"+parent.UUID.String()).Do().Document()
	assert.Contains(t, deepest.Find(".lw-trail").Text(), "Renamed")
	mixed := tests.NewRequest(t, router, page).Do().Document()
	assert.Equal(t, "Child", mixed.Find("[data-mixed] [data-type=catalog] [data-part=name]").Text())
	assert.Empty(t, mixed.Find("#subcatalogs").Nodes)
	link := newLink(t, c, c.LocalUser, "Filed link", "https://example.com/")
	document := "/document/" + link.UUID.String() + "/catalogs"
	require.Equal(t, http.StatusOK, tests.NewRequest(t, router, document).Do().Code)
	assert.Equal(t, domain.CatalogLevels, panel(document).Document().Find("dialog[data-side-panel] input[name=catalog]").Length())
	require.Equal(t, http.StatusSeeOther, post(t, router, document, url.Values{"catalog": {root.UUID.String(), parent.UUID.String()}}).Code)
	assert.Contains(t, tests.NewRequest(t, router, page).Do().Body.String(), "Filed link")
	assert.NotContains(t, tests.NewRequest(t, router, "/library/unsorted").Do().Body.String(), "Filed link")
	assert.Contains(t, tests.NewRequest(t, router, "/link/"+link.UUID.String()+"/pane").Do().Body.String(), "Renamed")
	require.Equal(t, http.StatusSeeOther, post(t, router, "/library/bulk?action="+bulkRemoveCatalog, url.Values{"item": {link.UUID.String()}, "catalog": {root.UUID.String()}}).Code)
	catalogs, err := c.Repository.CatalogRepository.ListCatalogsOfDocument(t.Context(), c.LocalUser.ID, link.UUID)
	require.NoError(t, err)
	require.Len(t, catalogs, 1)
	require.Equal(t, http.StatusSeeOther, post(t, router, "/library/bulk?action="+bulkAddCatalog, url.Values{"item": {link.UUID.String()}, "catalog": {root.UUID.String()}}).Code)

	require.Equal(t, http.StatusSeeOther, post(t, router, "/catalog/"+root.UUID.String()+"/delete", nil).Code)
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

func TestCatalog_ParentChoicesFitTheSubtree(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	create := func(name string, parent uuid.UUID) *ent.Catalog {
		t.Helper()
		record, err := c.Repository.CatalogRepository.CreateCatalog(t.Context(), c.LocalUser.ID, domain.CatalogParams{Name: name, Parent: parent, Color: domain.ColorGray})
		require.NoError(t, err)
		return record
	}
	var branch []*ent.Catalog
	parent := uuid.Nil
	for _, name := range []string{"One", "Two", "Three", "Four", "Five"} {
		row := create(name, parent)
		branch = append(branch, row)
		parent = row.UUID
	}
	moving := create("Moving", uuid.Nil)
	child := create("Child", moving.UUID)
	grandchild := create("Grandchild", child.UUID)
	path := "/catalog/" + moving.UUID.String()
	options := tests.NewRequest(t, router, path+"/edit").Do().Document().Find("select[name=parent] option")
	assert.Equal(t, []string{"No parent", "One", "One › Two"}, texts(options))
	newOptions := tests.NewRequest(t, router, "/catalog/new").Do().Document().Find("select[name=parent] option")
	assert.Empty(t, newOptions.Filter("[value='"+parent.String()+"']").Nodes)
	assert.Equal(t, 1, newOptions.Filter("[value='"+branch[3].UUID.String()+"']").Length())
	deep := tests.NewRequest(t, router, "/library/catalog/"+parent.String()).Do().Document()
	assert.Zero(t, deep.Find("main a[href='/catalog/new?parent="+parent.String()+"']").Length())
	require.Equal(t, http.StatusUnprocessableEntity, tests.NewRequest(t, router, "/catalog/new?parent="+parent.String()).Do().Code)
	for _, test := range []struct {
		target uuid.UUID
		reason string
	}{
		{moving.UUID, "itself or its children"}, {grandchild.UUID, "itself or its children"},
		{branch[2].UUID, "within five levels"},
	} {
		result := post(t, router, path+"/move", url.Values{"parent": {test.target.String()}})
		require.Equal(t, http.StatusUnprocessableEntity, result.Code)
		doc := result.Document()
		assert.Equal(t, "Edit catalog", doc.Find("h1").Text())
		field := doc.Find("form[action='" + path + "/move'] select[name=parent]")
		assert.Equal(t, "true", field.AttrOr("aria-invalid", ""))
		assert.Contains(t, doc.Find("#"+field.AttrOr("aria-describedby", "missing")).Text(), test.reason)
	}
}

func TestCatalogAndTag_ColorPickers(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	for _, kind := range []string{"catalog", "tag"} {
		path := "/" + kind
		doc := tests.NewRequest(t, router, path+"/new").Do().Document()
		radios := doc.Find("main .lw-colorpicker input[type=radio][name=color]")
		require.Equal(t, len(domain.Colors), radios.Length())
		for _, color := range domain.Colors {
			assert.Equal(t, 1, radios.Filter("[value='"+string(color)+"']").Length())
		}
		assert.Equal(t, "gray", radios.Filter(":checked").AttrOr("value", ""))
		require.Equal(t, http.StatusSeeOther, post(t, router, path, url.Values{"name": {"Walk"}, "color": {"teal"}}).Code)
		var id uuid.UUID
		if kind == "tag" {
			id = c.ORM.Tag.Query().OnlyX(t.Context()).UUID
		} else {
			id = c.ORM.Catalog.Query().OnlyX(t.Context()).UUID
		}
		edit := path + "/" + id.String()
		for _, color := range []string{"teal", "pink"} {
			page := tests.NewRequest(t, router, edit+"/edit").Do().Document()
			assert.Equal(t, color, page.Find("main .lw-colorpicker input:checked").AttrOr("value", ""))
			if color == "teal" {
				require.Equal(t, http.StatusSeeOther, post(t, router, edit, url.Values{"name": {"Walk"}, "color": {"pink"}}).Code)
			}
		}
	}
}

// The phone catalog destination and mixed lists share paths, sorting and search.
func TestCatalog_IndexAndMixedRows(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	s := seed(t, c, c.LocalUser)
	index := "/library/catalog"
	path := index + "/" + s.root.UUID.String()
	get := func(path string) *tests.Response { return tests.NewRequest(t, router, path).Do() }
	for _, id := range []uuid.UUID{s.link.UUID, s.note.UUID} {
		require.NoError(t, c.Repository.CatalogRepository.SetDocumentCatalogs(t.Context(), c.LocalUser.ID, id, []uuid.UUID{s.root.UUID}))
	}
	all := get(index + "?sort=name").Document()
	assert.Equal(t, []string{"Movies"}, texts(all.Find("[data-row] [data-part=name]")))
	assert.Equal(t, []string{"Headlines", "Cards"}, texts(all.Find(".lw-librarybar [data-part=mode]")))
	assert.Equal(t, []string{"1 catalog · 1 link · 1 note"}, texts(all.Find("[data-row] [data-part=site]")))
	assert.Equal(t, index, all.Find(".lw-bottombar a[aria-current]").AttrOr("href", ""))
	assert.Empty(t, all.Find("[data-select-all]").Nodes)
	mixed := get(path + "?sort=name").Document()
	assert.Equal(t, []string{"Documentaries", "Ideas", "The Go Blog"}, texts(mixed.Find("[data-row] [data-part=name]")))
	assert.Equal(t, 2, mixed.Find("[data-row] input[name=item]").Length())
	assert.Equal(t, []string{"Documentaries"}, texts(get(path+"?q=document").Document().Find("[data-row] [data-part=name]")))
	assert.Empty(t, get(path+"?tab=rules").Document().Find("[data-mixed]").Nodes)
}

// A folder that sorts ahead of a full document page shifts the last document onto the next page.
func TestCatalog_MixedPagination(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	s := seed(t, c, c.LocalUser)
	ctx := t.Context()
	want := []string{s.child.Name}
	for i := range domain.DocumentPageSize + 1 {
		title := fmt.Sprintf("Note %03d", i)
		doc, err := c.ORM.Document.Create().SetUser(c.LocalUser).SetDocumentType(domain.DocumentTypeNote).SetTitle(title).Save(ctx)
		require.NoError(t, err)
		require.NoError(t, c.Repository.CatalogRepository.SetDocumentCatalogs(ctx, c.LocalUser.ID, doc.UUID, []uuid.UUID{s.root.UUID}))
		want = append(want, title)
	}
	path := "/library/catalog/" + s.root.UUID.String() + "?sort=name&page="
	first := tests.NewRequest(t, router, path+"1").Do().Document()
	second := tests.NewRequest(t, router, path+"2").Do().Document()
	assert.Equal(t, want[:domain.DocumentPageSize], texts(first.Find("[data-row] [data-part=name]")))
	assert.Equal(t, want[domain.DocumentPageSize:], texts(second.Find("[data-row] [data-part=name]")))
}
