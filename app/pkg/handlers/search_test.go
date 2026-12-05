package handlers

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// The palette caps each group independently, including notes even when many more links match. Its part is
// escaped HTML, with owned destinations; every live source gets a GET search retaining its filter and sort.
func TestSearch_GroupsAndSourceForms(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	owner, ctx := c.LocalUser, t.Context()
	cat, err := c.ORM.Catalog.Create().SetUser(owner).SetName("Needle catalog").Save(ctx)
	require.NoError(t, err)
	tag, err := c.ORM.Tag.Create().SetUser(owner).SetName("Tagged").Save(ctx)
	require.NoError(t, err)
	pod, err := c.ORM.Workpod.Create().SetUser(owner).SetName("Needle workpod").Save(ctx)
	require.NoError(t, err)
	for i := range 12 {
		newLink(t, c, owner, fmt.Sprintf("Needle link %02d", i), fmt.Sprintf("https://example.invalid/%d", i))
		_, err = c.Repository.DocumentRepository.CreateNote(ctx, owner.ID, domain.NoteParams{Title: fmt.Sprintf("Needle note %02d", i), Content: "A body"})
		require.NoError(t, err)
	}
	response := tests.NewRequest(t, router, "/search?q=Needle").Do()
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	doc := response.Document()
	assert.Zero(t, doc.Find("main").Length(), "returns only the palette part")
	assert.NotContains(t, response.Body.String(), "<!doctype")
	for _, group := range []string{"links", "notes", "catalogs", "workpods"} {
		expected := 8
		if group == "catalogs" || group == "workpods" {
			expected = 1
		}
		assert.Equal(t, expected, doc.Find("[aria-labelledby=search-"+group+"] [role=option]").Length())
	}
	assert.Contains(t, response.Body.String(), "/workpod/"+pod.UUID.String())
	for _, path := range []string{"/library", "/library?type=link", "/library?type=note", "/library?without_tags=1", "/library/unsorted", "/library/catalog/" + cat.UUID.String(), "/library/tag/" + tag.UUID.String()} {
		separator := "?"
		if len(urlValues(path)) > 0 {
			separator = "&"
		}
		page := tests.NewRequest(t, router, path+separator+"q=zzmissing&sort=name&page=2").Do()
		require.Equal(t, http.StatusOK, page.Code, page.Body.String())
		form := page.Document().Find("form[role=search]")
		assert.Equal(t, "get", form.AttrOr("method", ""))
		assert.Equal(t, "zzmissing", form.Find("input[name=q]").AttrOr("value", ""))
		assert.Equal(t, "name", form.Find("input[name=sort]").AttrOr("value", ""))
		assert.Zero(t, form.Find("input[name=page]").Length())
		assert.Contains(t, page.Document().Find("main").Text(), "Nothing matches this search")
		assert.Equal(t, 1, page.Document().Find("dialog[data-palette]").Length())
	}
	for _, text := range []string{`"`, "*", "NEAR", `<script>alert(1)</script>`} {
		response = tests.NewRequest(t, router, "/search?q="+url.QueryEscape(text)).Do()
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		assert.Zero(t, response.Document().Find("script").Length())
	}
}

func urlValues(path string) url.Values {
	parsed, _ := url.Parse(path)
	return parsed.Query()
}

// Authentication and repository scope protect all four search groups and source-list counts.
func TestSearch_AnotherUsersWordsStayPrivate(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	other, err := c.ORM.User.Create().SetEmail("other@example.com").SetIsFirstLogin(false).Save(t.Context())
	require.NoError(t, err)
	newLink(t, c, owner, "Privateword link", "https://private.invalid/")
	_, err = c.Repository.DocumentRepository.CreateNote(t.Context(), owner.ID, domain.NoteParams{Title: "Privateword note"})
	require.NoError(t, err)
	_, err = c.ORM.Catalog.Create().SetUser(owner).SetName("Privateword catalog").Save(t.Context())
	require.NoError(t, err)
	_, err = c.ORM.Workpod.Create().SetUser(owner).SetName("Privateword workpod").Save(t.Context())
	require.NoError(t, err)
	cookie := signIn(t, c, other)
	for _, text := range []string{"Privateword", "Pr", "vate"} {
		response := tests.NewRequest(t, router, "/search?q="+text).Host(serverHost).Cookie(cookie).Do()
		require.Equal(t, http.StatusOK, response.Code)
		assert.Zero(t, response.Document().Find("[role=option]").Length())
		response = tests.NewRequest(t, router, "/library?q="+text).Host(serverHost).Cookie(cookie).Do()
		require.Equal(t, http.StatusOK, response.Code)
		assert.Zero(t, response.Document().Find(".lw-row").Length())
	}
	response := tests.NewRequest(t, router, "/search?q=Privateword").Host(serverHost).Do()
	assert.NotEqual(t, http.StatusOK, response.Code)
}

// A processing link has no title yet. Its address match must not suppress the note group or fail the part.
func TestSearch_ProcessingLinkDoesNotBreakPalette(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	link, err := c.Repository.DocumentRepository.CreateLink(t.Context(), c.LocalUser.ID, domain.LinkCreateParams{Address: "https://pending.example.invalid/article"})
	require.NoError(t, err)
	note, err := c.Repository.DocumentRepository.CreateNote(t.Context(), c.LocalUser.ID, domain.NoteParams{Title: "Pending note"})
	require.NoError(t, err)
	response := tests.NewRequest(t, router, "/search?q=pending").Do()
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	assert.Equal(t, 1, response.Document().Find("[aria-labelledby=search-links] [role=option]").Length())
	assert.Equal(t, 1, response.Document().Find("[aria-labelledby=search-notes] [role=option]").Length())
	assert.Contains(t, response.Body.String(), link.UUID.String())
	assert.Contains(t, response.Body.String(), note.UUID.String())
	assert.Contains(t, response.Document().Text(), "pending.example.invalid")
}

func TestSearch_GreekSigmaAcrossRoutes(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	note, err := c.Repository.DocumentRepository.CreateNote(t.Context(), c.LocalUser.ID, domain.NoteParams{Title: "ΚΟΣΜΟΣ"})
	require.NoError(t, err)
	for _, query := range []string{"ΟΣ", "οσ", "ος", "μοσ", "μος"} {
		palette := tests.NewRequest(t, router, "/search?q="+url.QueryEscape(query)).Do()
		require.Equal(t, http.StatusOK, palette.Code, palette.Body.String())
		assert.Equal(t, 1, palette.Document().Find("[role=option]").Length(), query)
		assert.Contains(t, palette.Body.String(), note.UUID.String())
		source := tests.NewRequest(t, router, "/library?q="+url.QueryEscape(query)).Do()
		require.Equal(t, http.StatusOK, source.Code, source.Body.String())
		assert.Equal(t, 1, source.Document().Find(".lw-row").Length(), query)
		assert.Contains(t, source.Document().Find("main").Text(), "ΚΟΣΜΟΣ")
	}
}

func TestSearch_GeorgianAcrossRoutes(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionDesktop)
	note, err := c.Repository.DocumentRepository.CreateNote(t.Context(), c.LocalUser.ID, domain.NoteParams{Title: "ᲗᲑᲘᲚᲘᲡᲘ"})
	require.NoError(t, err)
	for _, query := range []string{"თბ", "თბი", "თბილისი", "ᲗᲑᲘ"} {
		palette := tests.NewRequest(t, router, "/search?q="+url.QueryEscape(query)).Do()
		require.Equal(t, http.StatusOK, palette.Code, palette.Body.String())
		assert.Equal(t, 1, palette.Document().Find("[role=option]").Length(), query)
		assert.Contains(t, palette.Body.String(), note.UUID.String())
		source := tests.NewRequest(t, router, "/library?q="+url.QueryEscape(query)).Do()
		require.Equal(t, http.StatusOK, source.Code, source.Body.String())
		assert.Equal(t, 1, source.Document().Find(".lw-row").Length(), query)
		assert.Contains(t, source.Document().Find("main").Text(), "ᲗᲑᲘᲚᲘᲡᲘ")
	}
}
