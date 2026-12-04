package handlers

import (
	"archive/zip"
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// uploadTheme exercises the real multipart route and its guard, archive reader and upload cap.
func uploadTheme(t *testing.T, router *echo.Echo, path string, cookie *http.Cookie, files map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var packed, body bytes.Buffer
	archive := zip.NewWriter(&packed)
	for name, content := range files {
		file, err := archive.Create(name)
		require.NoError(t, err)
		_, err = io.WriteString(file, content)
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("archive", "theme.zip")
	require.NoError(t, err)
	_, err = part.Write(packed.Bytes())
	require.NoError(t, err)
	require.NoError(t, form.Close())
	request := httptest.NewRequest(http.MethodPost, path, &body).WithContext(t.Context())
	request.Host = serverHost
	request.Header.Set("Content-Type", form.FormDataContentType())
	request.Header.Set("Sec-Fetch-Site", sameOrigin)
	if cookie != nil {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func archiveTheme(name, source string) map[string]string {
	return map[string]string{"manifest.json": `{"name":"` + name + `","version":"2.1","author":"Theme author"}`, "theme.css": source}
}

// It needs the database: a real archive becomes a listed theme and a selected, stamped stylesheet.
func TestAppearanceThemes_InstallChooseQuickAndReset(t *testing.T) {
	router, c, logs := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	cookie := signIn(t, c, owner)
	get := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	send := func(path string, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	source := ".theme-light, .theme-dark { --color-surface: #123456; --color-accent: #789abc; }"
	installed := uploadTheme(t, router, "/settings/appearance/themes/install", cookie, archiveTheme("Personal Rosé", source))
	require.Equal(t, http.StatusSeeOther, installed.Code, installed.Body.String())
	manage := get("/settings/appearance/themes")
	require.Equal(t, http.StatusOK, manage.Code, logs.String())
	assert.Contains(t, manage.Body.String(), "Personal Rosé")
	assert.Contains(t, manage.Body.String(), "Theme author")
	assert.Contains(t, manage.Body.String(), "2.1")
	assert.Equal(t, 1, manage.Document().Find("h1").Length())
	assert.Equal(t, "Manage themes", manage.Document().Find(`[aria-label="Breadcrumb"] [aria-current="page"]`).Text())
	assert.NotEmpty(t, manage.Document().Find(`form[action="/settings/appearance/themes/install"] input[name="_csrf"]`).AttrOr("value", ""))
	chosen := send("/settings/appearance/theme", url.Values{"theme": {"Personal Rosé"}})
	require.Equal(t, http.StatusSeeOther, chosen.Code)
	page := get("/settings/appearance")
	href := page.Document().Find("link[data-appearance]").First().AttrOr("href", "")
	assert.Contains(t, href, "/appearance/theme/Personal%20Ros%C3%A9/theme.css?v=")
	assert.Equal(t, source, get(href).Body.String())
	quick := url.Values{"accent_color": {"#abc"}, "font_interface": {"Arial"}, "font_text": {"Georgia"}, "font_monospace": {"Menlo"}, "font_size": {"18"}}
	require.Equal(t, http.StatusSeeOther, send("/settings/appearance/quick", quick).Code)
	page = get("/settings/appearance")
	links := page.Document().Find("link[data-appearance]")
	require.Equal(t, 2, links.Length())
	assert.Contains(t, links.Last().AttrOr("href", ""), "/appearance/quick.css?v=")
	css := get("/appearance/quick.css").Body.String()
	for _, value := range []string{"--color-accent: #abc", `"Arial"`, `"Georgia"`, `"Menlo"`, "font-size: 18px"} {
		assert.Contains(t, css, value)
	}
	invalid := send("/settings/appearance/quick", url.Values{"accent_color": {"red; }"}, "font_interface": {"Arial;"}, "font_size": {"25"}})
	require.Equal(t, http.StatusUnprocessableEntity, invalid.Code)
	assert.Equal(t, 3, invalid.Document().Find("[aria-invalid=true]").Length())
	assert.Equal(t, css, get("/appearance/quick.css").Body.String())
	require.Equal(t, http.StatusSeeOther, send("/settings/appearance/quick/reset", url.Values{}).Code)
	kept, err := c.Repository.AppearanceRepository.GetAppearance(t.Context(), owner.ID)
	require.NoError(t, err)
	assert.True(t, quickOf(kept).IsZero())
	assert.Empty(t, get("/appearance/quick.css").Body.String())
	assert.Equal(t, 1, get("/settings/appearance").Document().Find("link[data-appearance]").Length())
	duplicate := uploadTheme(t, router, "/settings/appearance/themes/install", cookie, archiveTheme("Personal Rosé", ".overwritten {}"))
	assert.Equal(t, http.StatusUnprocessableEntity, duplicate.Code)
	assert.Contains(t, duplicate.Body.String(), "remove it first")
	assert.Equal(t, source, get(href).Body.String())
	refused := uploadTheme(t, router, "/settings/appearance/themes/install", cookie, archiveTheme("Remote", "/* line one */\n@import 'https://example.com/a.css';"))
	assert.Equal(t, http.StatusUnprocessableEntity, refused.Code)
	assert.Contains(t, strings.ToLower(refused.Body.String()), "line 2")
	assert.Contains(t, refused.Body.String(), "@import")
	_, found := c.Appearance.Find(owner.UUID, services.AppearanceThemes, "Remote")
	assert.False(t, found)
}
