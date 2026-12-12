package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func TestNounCount_TakesTheSingularForOne(t *testing.T) {
	for _, test := range []struct {
		noun string
		want [3]string
	}{
		{"link", [3]string{"0 links", "1 link", "2 links"}},
		{"note", [3]string{"0 notes", "1 note", "2 notes"}},
		{"catalog", [3]string{"0 catalogs", "1 catalog", "2 catalogs"}},
		{"workpod", [3]string{"0 workpods", "1 workpod", "2 workpods"}},
		{"rule", [3]string{"0 rules", "1 rule", "2 rules"}},
		{"item", [3]string{"0 items", "1 item", "2 items"}},
	} {
		for count, want := range test.want {
			assert.Equal(t, want, nounCount(count, test.noun))
		}
	}
}

// Follow the actions as the browser receives them, including the pane GET and the picker's POST.
func TestLibrary_RowMenusAndPickerReturns(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	ctx, owner := t.Context(), c.LocalUser.ID
	catalog, err := c.Repository.CatalogRepository.CreateCatalog(ctx, owner, domain.CatalogParams{Name: "Work", Color: domain.ColorGray})
	require.NoError(t, err)
	link := newLink(t, c, c.LocalUser, "Work link", "https://example.invalid/")
	note, err := c.Repository.DocumentRepository.CreateNote(ctx, owner, domain.NoteParams{Title: "Work note"})
	require.NoError(t, err)
	require.NoError(t, c.Repository.CatalogRepository.AddDocuments(ctx, owner, catalog.UUID, []uuid.UUID{link.UUID, note.UUID}))
	back := "/library/catalog/" + catalog.UUID.String() + "?sort=name&q=Work"
	list := tests.NewRequest(t, router, back).Do().Document()
	for _, test := range []struct {
		id   uuid.UUID
		menu []string
	}{
		{link.UUID, []string{"Open its page", "Edit", "Pin", "Add to workpod", "Add to catalog", "Add tags", "Remove from catalog", "Fetch the page again", "Delete link"}},
		{note.UUID, []string{"Open its page", "Edit", "Pin", "Add to workpod", "Add to catalog", "Add tags", "Remove from catalog", "Delete note"}},
	} {
		row := list.Find("[data-row][data-id='" + test.id.String() + "']")
		require.Equal(t, test.menu, texts(row.Find("[role=menuitem] > span")))
		pane := tests.NewRequest(t, router, row.AttrOr("data-pane", "")).Do().Document()
		for _, kind := range []string{"catalogs", "tags", "workpods"} {
			path := "/document/" + test.id.String() + "/" + kind
			href := row.Find("a[href^='"+path+"?']").AttrOr("href", "")
			require.NotEmpty(t, href)
			picker := tests.NewRequest(t, router, href).Do().Document()
			for _, surface := range []*goquery.Document{pane, picker} {
				form := surface.Find("form.lw-picker[action^='" + path + "?']")
				action := form.AttrOr("action", "")
				require.NotEmpty(t, action)
				result := post(t, router, action, url.Values{"catalog": {catalog.UUID.String()}})
				require.Equal(t, http.StatusSeeOther, result.Code)
				assert.Equal(t, param(back, "result", ""), param(result.Header().Get("Location"), "result", ""))
			}
			result := post(t, router, path, url.Values{"back": {"//elsewhere.invalid/"}})
			require.Equal(t, http.StatusSeeOther, result.Code)
			assert.Equal(t, "/library", param(result.Header().Get("Location"), "result", ""))
		}
	}
}

func TestLibrary_BulkHeadingsCountSelectedRows(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	var ids []string
	for i := range 3 {
		note, err := c.Repository.DocumentRepository.CreateNote(t.Context(), c.LocalUser.ID, domain.NoteParams{Title: fmt.Sprintf("Note %d", i)})
		require.NoError(t, err)
		ids = append(ids, note.UUID.String())
	}
	for _, test := range []struct {
		action string
		one    string
		three  string
	}{
		{bulkAddCatalog, "Add 1 item to a catalog", "Add 3 items to a catalog"},
		{bulkRemoveCatalog, "Remove 1 item from a catalog", "Remove 3 items from a catalog"},
		{bulkAddTag, "Add a tag to 1 item", "Add a tag to 3 items"},
		{bulkRemoveTag, "Remove a tag from 1 item", "Remove a tag from 3 items"},
		{bulkAddWorkpod, "Add 1 item to a workpod", "Add 3 items to a workpod"},
	} {
		for count, want := range map[int]string{1: test.one, 3: test.three} {
			result := tests.NewRequest(t, router, "/library/bulk?action="+test.action+"&"+url.Values{"item": ids[:count]}.Encode()).Do()
			require.Equal(t, http.StatusOK, result.Code)
			assert.Equal(t, want, result.Document().Find("h1").Text())
		}
	}
}

// A selection of every match freezes its scope before the subsequent POST.
func TestLibrary_AllMatchingSelection(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	create := func(title string) {
		_, err := c.Repository.DocumentRepository.CreateNote(t.Context(), c.LocalUser.ID, domain.NoteParams{Title: title})
		require.NoError(t, err)
	}
	for range domain.DocumentPageSize + 1 {
		create("Matching note")
	}
	create("Excluded")
	path := "/library?q=Matching&type=note"
	snap := tests.NewRequest(t, router, path).Header("X-Linkwy-Selection", "all").Do()
	require.Equal(t, http.StatusOK, snap.Code)
	var picked struct {
		Selection string
		Count     int
	}
	require.NoError(t, json.Unmarshal(snap.Body.Bytes(), &picked))
	require.Equal(t, domain.DocumentPageSize+1, picked.Count)
	require.NotEmpty(t, picked.Selection)
	create("Matching later")
	values := url.Values{"selection": {picked.Selection}, "back": {path}}
	chooser := tests.NewRequest(t, router, "/library/bulk?action=add-tag&"+values.Encode()).Do()
	require.Equal(t, http.StatusOK, chooser.Code)
	assert.Equal(t, picked.Selection, chooser.Document().Find("main input[name=selection]").AttrOr("value", ""))
	response := post(t, router, "/library/bulk?action=delete", values)
	require.Equal(t, http.StatusSeeOther, response.Code)
	remaining, err := c.Repository.DocumentRepository.GetDocuments(t.Context(), c.LocalUser.ID, domain.DocumentFilter{})
	require.NoError(t, err)
	require.Len(t, remaining, 2)
	assert.ElementsMatch(t, []string{"Matching later", "Excluded"}, []string{remaining[0].Title, remaining[1].Title})
	landing := tests.NewRequest(t, router, response.Header().Get("Location")).Do().Document()
	undo := landing.Find("[data-toast] form").AttrOr("action", "")
	require.NotEmpty(t, undo)
	require.Equal(t, http.StatusSeeOther, post(t, router, undo, nil).Code)
	counts, err := c.Repository.DocumentRepository.CountDocuments(t.Context(), c.LocalUser.ID, domain.DocumentFilter{})
	require.NoError(t, err)
	assert.Equal(t, domain.DocumentPageSize+3, counts.Total())
}
