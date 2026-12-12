package handlers

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func TestNote_CreateReadEditAndVersionedSave(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	created := post(t, router, "/note", url.Values{"title": {"Draft"}, "content": {"# Heading\n\n    code\n\n<script>bad()</script>"}})
	require.Equal(t, http.StatusSeeOther, created.Code)
	notes, err := c.Repository.DocumentRepository.GetDocuments(t.Context(), c.LocalUser.ID, domain.DocumentFilter{Type: domain.DocumentTypeNote})
	require.NoError(t, err)
	require.Len(t, notes, 1)
	note := notes[0]
	own := "/note/" + note.UUID.String()
	read := tests.NewRequest(t, router, own).Do()
	require.Equal(t, http.StatusOK, read.Code)
	assertFrame(t, read.Document(), "Draft")
	assert.Contains(t, read.Document().Find("main").Text(), "<script>bad()</script>")
	assert.Zero(t, read.Document().Find("main script:not([src]), main img").Length())
	assert.Equal(t, 1, read.Document().Find(`nav[aria-label="On this page"] a`).Length())
	edit := tests.NewRequest(t, router, own+"?view=edit").Do()
	require.Equal(t, http.StatusOK, edit.Code, edit.Body.String())
	assertFrame(t, edit.Document(), "Draft")
	form := edit.Document().Find("form[data-note-save]")
	assert.Equal(t, own+"/save", form.AttrOr("action", ""))
	assert.NotEmpty(t, form.Find(`input[name="_csrf"]`).AttrOr("value", ""))
	assert.Equal(t, "1", form.Find(`input[name="version"]`).AttrOr("value", ""))
	assert.Contains(t, form.Find("textarea").Text(), "    code")
	assert.Equal(t, 1, edit.Document().Find(`button[data-part="save"]`).Length())
	assert.Equal(t, "source", form.Find("[data-editor]").AttrOr("data-editor-mode", ""))
	assert.False(t, form.Find("textarea").Is("[hidden]"), "the form works before the editor loads")
	assert.Equal(t, 1, edit.Document().Find("[data-editor-switch]").Length())
	assert.Equal(t, 2, edit.Document().Find("[data-editor-choice]").Length())
	assert.Equal(t, 0, edit.Document().Find("style, [style]").Length())
	save := url.Values{"title": {"Revised"}, "content": {strings.Repeat("x", 50000)}, "version": {"1"}}
	success := tests.NewRequest(t, router, own+"/save").Header("Sec-Fetch-Site", sameOrigin).Header("Accept", "application/json").Post(save).Do()
	require.Equal(t, http.StatusOK, success.Code)
	assert.Contains(t, success.Body.String(), `"version":2`)
	stale := tests.NewRequest(t, router, own+"/save").Header("Sec-Fetch-Site", sameOrigin).Header("Accept", "application/json").Post(save).Do()
	require.Equal(t, http.StatusConflict, stale.Code)
	assert.Contains(t, stale.Body.String(), "Another tab")
	save.Set("version", "2")
	save.Set("content", strings.Repeat("x", 50001))
	tooLong := post(t, router, own+"/save", save)
	require.Equal(t, http.StatusUnprocessableEntity, tooLong.Code)
	assert.Contains(t, tooLong.Body.String(), "50,000")
	assert.Equal(t, strings.Repeat("x", 50001), tooLong.Document().Find("textarea").Text())
	save.Set("content", "    whitespace\n\n")
	save.Set("title", "")
	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/save", save).Code)
	read = tests.NewRequest(t, router, own).Do()
	assertFrame(t, read.Document(), "Untitled note")
	record, err := c.Repository.DocumentRepository.GetDocumentByUUID(t.Context(), c.LocalUser.ID, note.UUID, domain.DocumentTypeNote)
	require.NoError(t, err)
	assert.Equal(t, 3, record.Version)
	assert.Equal(t, "    whitespace\n\n", record.Content)
	pane := tests.NewRequest(t, router, own+"/pane").Do()
	require.Equal(t, http.StatusOK, pane.Code)
	assert.Contains(t, pane.Body.String(), "Untitled note")

	require.Equal(t, http.StatusSeeOther, post(t, router, own+"/delete", nil).Code)
	assert.Contains(t, tests.NewRequest(t, router, own).Do().Body.String(), "In the Trash")
}

// Browser form encoding expands LF to CRLF. Normalize before checking the byte cap on both endpoints.
func TestNote_MultilineFormAtByteLimit(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	source := strings.Repeat("a", 49998) + "\r\nz"
	created := post(t, router, "/note", url.Values{"title": {"Boundary"}, "content": {source}})
	require.Equal(t, http.StatusSeeOther, created.Code, created.Body.String())
	notes, err := c.Repository.DocumentRepository.GetDocuments(t.Context(), c.LocalUser.ID, domain.DocumentFilter{Type: domain.DocumentTypeNote})
	require.NoError(t, err)
	require.Len(t, notes, 1)
	assert.Len(t, notes[0].Content, 50000)
	assert.NotContains(t, notes[0].Content, "\r")
	saved := post(t, router, "/note/"+notes[0].UUID.String()+"/save", url.Values{"title": {"Boundary"}, "content": {source}, "version": {"1"}})
	require.Equal(t, http.StatusSeeOther, saved.Code, saved.Body.String())
	record, err := c.Repository.DocumentRepository.GetDocumentByUUID(t.Context(), c.LocalUser.ID, notes[0].UUID, domain.DocumentTypeNote)
	require.NoError(t, err)
	assert.Equal(t, 2, record.Version)
	assert.Equal(t, strings.ReplaceAll(source, "\r\n", "\n"), record.Content)
	tooLong := post(t, router, "/note/"+record.UUID.String()+"/save", url.Values{"title": {"Boundary"}, "content": {source + "x"}, "version": {"2"}})
	assert.Equal(t, http.StatusUnprocessableEntity, tooLong.Code)
}

func TestNote_ReadPane(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	note, err := c.Repository.DocumentRepository.CreateNote(t.Context(), c.LocalUser.ID, domain.NoteParams{Title: "Reading note", Content: "# Heading\n\n**Note words**\n\n<script>unsafe()</script>"})
	require.NoError(t, err)
	own := "/note/" + note.UUID.String()
	response := tests.NewRequest(t, router, own+"/pane?tab=read").Do()
	require.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, "Note words", response.Document().Find(".lw-markdown strong").Text())
	assert.Contains(t, response.Document().Find(".lw-markdown").Text(), "<script>unsafe()</script>")
	assert.Zero(t, response.Document().Find(".lw-markdown script").Length())
	assert.NotContains(t, response.Body.String(), "On this page")
	for _, tab := range []string{"", "details", "unknown"} {
		response := tests.NewRequest(t, router, own+"/pane?tab="+tab).Do()
		assert.Equal(t, "Details", response.Document().Find(`.lw-tabs [aria-current="page"] [data-part="label"]`).Text())
		assert.Zero(t, response.Document().Find(".lw-markdown").Length())
	}
}

func TestNote_PreviewDoesNotSave(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	note, err := c.Repository.DocumentRepository.CreateNote(t.Context(), c.LocalUser.ID, domain.NoteParams{Title: "Saved", Content: "saved text"})
	require.NoError(t, err)
	own := "/note/" + note.UUID.String()
	testsTable := []struct {
		name, title, content string
		status               int
	}{
		{name: "unsaved and sanitized", title: "Unsaved", content: "sssx\n---\n\n**latest**\n\n<script>unsafe()</script>", status: http.StatusOK},
		{name: "content cap", title: "Draft", content: strings.Repeat("x", 50001), status: http.StatusBadRequest},
		{name: "title cap", title: strings.Repeat("x", 251), content: "words", status: http.StatusBadRequest},
	}
	for _, tt := range testsTable {
		t.Run(tt.name, func(t *testing.T) {
			response := post(t, router, own+"/preview", url.Values{"title": {tt.title}, "content": {tt.content}})
			require.Equal(t, tt.status, response.Code, response.Body.String())
			if tt.status == http.StatusOK {
				assert.Equal(t, "latest", response.Document().Find(".lw-markdown strong").Text())
				assert.Equal(t, "sssx", response.Document().Find(".lw-markdown h3").Text())
				assert.Zero(t, response.Document().Find("script").Length())
				assert.Contains(t, response.Document().Text(), "<script>unsafe()</script>")
			}
		})
	}
	record, err := c.Repository.DocumentRepository.GetDocumentByUUID(t.Context(), c.LocalUser.ID, note.UUID, domain.DocumentTypeNote)
	require.NoError(t, err)
	assert.Equal(t, "Saved", record.Title)
	assert.Equal(t, "saved text", record.Content)
	assert.Equal(t, 1, record.Version)
}

// A new note keeps the originating filter and commits its filing with its contents.
func TestNote_AddFromCatalog(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	s := seed(t, c, c.LocalUser)
	back := "/library/catalog/" + s.root.UUID.String() + "?sort=name"
	page := tests.NewRequest(t, router, back).Do().Document()
	quick := page.Find(".lw-titlebar form[data-new-note][method=post]")
	require.Equal(t, "/note", quick.AttrOr("action", ""))
	require.Equal(t, 1, quick.Find("input[name=_csrf]").Length())
	draft := post(t, router, "/note", url.Values{"catalog": {s.root.UUID.String()}})
	require.Equal(t, http.StatusSeeOther, draft.Code)
	require.Regexp(t, "^/note/[0-9a-f-]+[?]view=edit$", draft.Header().Get("Location"))
	href := page.Find(".lw-titlebar a[href^='/note/new']").AttrOr("href", "")
	require.NotEmpty(t, href)
	form := tests.NewRequest(t, router, href).Do().Document().Find("main form.lw-form")
	require.Equal(t, s.root.UUID.String(), form.Find("select[name=catalog] option[selected]").AttrOr("value", ""))
	action := form.AttrOr("action", "")
	fields := url.Values{"title": {"New capture"}, "catalog": {s.root.UUID.String()}, "tag": {s.tag.UUID.String()}}
	response := post(t, router, action, fields)
	require.Equal(t, http.StatusSeeOther, response.Code)
	require.Equal(t, back, param(response.Header().Get("Location"), "result", ""))
	for _, path := range []string{back, "/library/tag/" + s.tag.UUID.String()} {
		assert.Contains(t, tests.NewRequest(t, router, path).Do().Document().Find("[data-row]").Text(), "New capture")
	}
	fields.Set("tag", s.root.UUID.String())
	fields.Set("title", "No partial note")
	require.Equal(t, http.StatusNotFound, post(t, router, action, fields).Code)
	assert.NotContains(t, tests.NewRequest(t, router, "/library").Do().Body.String(), "No partial note")
}
