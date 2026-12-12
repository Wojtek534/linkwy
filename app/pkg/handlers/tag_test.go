package handlers

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// It needs the database and full routes: creation, errors, both order controls and tag pickers survive reloads.
func TestTag_FormsSettingsAndFiling(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	settings := tests.NewRequest(t, router, "/settings/tags").Do()
	require.Equal(t, http.StatusOK, settings.Code)
	assert.Contains(t, settings.Body.String(), "No tags yet")
	require.Equal(t, http.StatusSeeOther, post(t, router, "/tag", url.Values{"name": {"Reading"}, "description": {"Read later"}, "color": {"teal"}}).Code)
	duplicate := post(t, router, "/tag", url.Values{"name": {"Reading"}, "color": {"pink"}})
	require.Equal(t, http.StatusUnprocessableEntity, duplicate.Code)
	assert.Equal(t, "true", duplicate.Document().Find(`input[name="name"]`).AttrOr("aria-invalid", ""))
	assert.Contains(t, duplicate.Body.String(), "already exists")
	for _, values := range []url.Values{
		{"name": {strings.Repeat("x", 26)}, "color": {"blue"}},
		{"name": {strings.Repeat("é", 13)}, "color": {"blue"}},
		{"name": {"Long description"}, "description": {strings.Repeat("x", 151)}, "color": {"blue"}},
		{"name": {"Unicode description"}, "description": {strings.Repeat("é", 76)}, "color": {"blue"}},
	} {
		require.Equal(t, http.StatusUnprocessableEntity, post(t, router, "/tag", values).Code)
	}
	require.Equal(t, http.StatusSeeOther, post(t, router, "/tag", url.Values{"name": {"Work"}, "color": {"purple"}}).Code)
	tags, err := c.Repository.TagRepository.ListTags(t.Context(), c.LocalUser.ID)
	require.NoError(t, err)
	require.Len(t, tags, 2)
	form := tests.NewRequest(t, router, "/link/new").Do().Document()
	for _, tag := range tags {
		option := form.Find(`select[name="tag"] option[value="` + tag.UUID.String() + `"]`)
		assert.Equal(t, string(tag.Color), option.AttrOr("data-color", ""))
	}
	assert.Equal(t, "Open in new tab", form.Find(`[data-sidebar-tab]`).First().AttrOr("title", ""))
	first, second := tags[0], tags[1]
	order := "/tag/order"
	require.Equal(t, http.StatusSeeOther, post(t, router, order+"?move=up&id="+second.UUID.String(), nil).Code)
	page := tests.NewRequest(t, router, "/settings/tags").Do().Document()
	assertFrame(t, page, "Tags")
	assert.Equal(t, []string{"Work", "Reading"}, texts(page.Find(`main .lw-tagrow [data-part="name"]`)))
	require.Equal(t, http.StatusSeeOther, post(t, router, order, url.Values{"order": {first.UUID.String(), second.UUID.String()}}).Code)
	page = tests.NewRequest(t, router, "/settings/tags").Do().Document()
	assert.Equal(t, []string{"Reading", "Work"}, texts(page.Find(`main .lw-tagrow [data-part="name"]`)))
	editor := tests.NewRequest(t, router, "/tag/"+first.UUID.String()+"/edit").Header("X-Linkwy-Dialog", "1").Do().Document()
	require.Equal(t, 1, editor.Find("dialog[data-side-panel] input[name=name]").Length())
	assertFrame(t, tests.NewRequest(t, router, "/tag/"+first.UUID.String()+"/edit").Do().Document(), "Edit tag")
	require.Equal(t, http.StatusSeeOther, post(t, router, "/tag/"+first.UUID.String(), url.Values{"name": {"Read"}, "description": {""}, "color": {"red"}}).Code)
	link := newLink(t, c, c.LocalUser, "Tagged link", "https://example.com/")
	note, err := c.ORM.Document.Create().SetUserID(c.LocalUser.ID).SetDocumentType(domain.DocumentTypeNote).SetTitle("Tagged note").Save(t.Context())
	require.NoError(t, err)
	for _, id := range []uuid.UUID{link.UUID, note.UUID} {
		path := "/document/" + id.String() + "/tags"
		require.Equal(t, http.StatusOK, tests.NewRequest(t, router, path).Do().Code)
		require.Equal(t, http.StatusSeeOther, post(t, router, path, url.Values{"tag": {first.UUID.String()}}).Code)
	}
	library := tests.NewRequest(t, router, "/library").Do().Document()
	for _, id := range []uuid.UUID{link.UUID, note.UUID} {
		chips := library.Find(`[data-row][data-id="` + id.String() + `"] [data-part="tags"] a`)
		require.Equal(t, 1, chips.Length())
		assert.Equal(t, "red", chips.AttrOr("data-color", ""))
		assert.Equal(t, "Read", strings.TrimSpace(chips.Text()))
	}
	pane := tests.NewRequest(t, router, "/link/"+link.UUID.String()+"/pane").Do().Document()
	assert.Equal(t, 1, pane.Find(`[data-part="chip"][data-color="red"]`).Length())
	assert.Equal(t, 1, pane.Find(`input[name="tag"][checked]`).Length())
	filtered := tests.NewRequest(t, router, "/library/tag/"+first.UUID.String()).Do().Document()
	assert.Len(t, texts(filtered.Find(`[data-row] [data-part="name"]`)), 2)
	assert.NotContains(t, tests.NewRequest(t, router, "/library?without_tags=1").Do().Body.String(), "Tagged link")
	for _, action := range []string{bulkAddTag, bulkRemoveTag} {
		require.Equal(t, http.StatusOK, post(t, router, "/library/bulk?action="+action, url.Values{"item": {link.UUID.String()}}).Code, "asks for a tag")
		require.Equal(t, http.StatusSeeOther, post(t, router, "/library/bulk?action="+action, url.Values{"item": {link.UUID.String()}, "tag": {second.UUID.String()}}).Code)
	}
	confirmation := tests.NewRequest(t, router, "/tag/"+first.UUID.String()+"/delete?confirmed=1").Do()
	require.Equal(t, http.StatusOK, confirmation.Code)
	assert.Contains(t, confirmation.Body.String(), "Delete “Read”?")
	assert.Contains(t, confirmation.Body.String(), "1 link, 1 note")
	require.Equal(t, http.StatusSeeOther, post(t, router, "/tag/"+first.UUID.String()+"/delete", url.Values{"confirmed": {"1"}}).Code)
	assert.Contains(t, tests.NewRequest(t, router, "/library?without_tags=1").Do().Body.String(), "Tagged link")
	after, err := c.Repository.TagRepository.ListTagsOfDocument(t.Context(), c.LocalUser.ID, link.UUID)
	require.NoError(t, err)
	assert.Empty(t, after)
}

func TestTag_EqualNamesRefusedAtNameField(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	create := func(name string) *tests.Response {
		return post(t, router, "/tag", url.Values{"name": {name}, "color": {"blue"}})
	}
	require.Equal(t, http.StatusSeeOther, create("Walk").Code)
	require.Equal(t, http.StatusSeeOther, create("Walking").Code)
	tags, err := c.Repository.TagRepository.ListTags(t.Context(), c.LocalUser.ID)
	require.NoError(t, err)
	require.Len(t, tags, 2)
	edit := "/tag/" + tags[1].UUID.String()
	for _, result := range []*tests.Response{create("walk"), post(t, router, edit, url.Values{"name": {"WALK"}, "color": {"red"}})} {
		require.Equal(t, http.StatusUnprocessableEntity, result.Code)
		field := result.Document().Find("input[name=name]")
		assert.Equal(t, "true", field.AttrOr("aria-invalid", ""))
		assert.Contains(t, result.Document().Find("#"+field.AttrOr("aria-describedby", "missing")).Text(), "already exists")
	}
	require.Equal(t, http.StatusSeeOther, create("ΟΣ").Code)
	require.Equal(t, http.StatusUnprocessableEntity, create("ος").Code)
	require.Equal(t, http.StatusSeeOther, post(t, router, edit, url.Values{"name": {"WALKING"}, "color": {"blue"}}).Code)
}
