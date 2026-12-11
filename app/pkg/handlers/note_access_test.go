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

func TestNote_AnotherUsersNoteIsNotFound(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").Save(t.Context())
	require.NoError(t, err)
	note, err := c.Repository.DocumentRepository.CreateNote(t.Context(), owner.ID, domain.NoteParams{Title: "Private note", Content: "Secret source"})
	require.NoError(t, err)
	cookie := signIn(t, c, other)
	own := "/note/" + note.UUID.String()
	for _, path := range []string{own, own + "?view=edit", own + "/pane", own + "/pane?tab=read", own + "/pane?tab=details"} {
		response := tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
		assert.Equal(t, http.StatusNotFound, response.Code, "GET %s", path)
		assert.NotContains(t, response.Body.String(), "Secret source")
	}
	for _, path := range []string{own + "/save", own + "/delete", own + "/preview"} {
		response := tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{"title": {"Taken"}, "content": {"taken"}, "version": {"1"}, "confirmed": {"1"}}).Do()
		assert.Equal(t, http.StatusNotFound, response.Code, "POST %s", path)
	}
	after := c.ORM.Document.GetX(t.Context(), note.ID)
	assert.Equal(t, "Private note", after.Title)
	assert.Equal(t, 1, after.Version)
	assert.Nil(t, after.DeletedAt)
}
