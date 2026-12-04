package handlers

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/middleware"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// stylesheetForms opens a theme's and a snippet's editor for a signed-in user and returns, for each, the
// editor's address and the address its form saves to.
func stylesheetForms(t *testing.T) (router http.Handler, cookie *http.Cookie, editors map[string]string) {
	t.Helper()
	router, c, _ := newRouter(t, domain.EditionServer)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	cookie = signIn(t, c, owner)
	editors = map[string]string{}
	for kind, create := range map[string]string{"theme": "/settings/appearance/themes", "snippet": "/settings/appearance/snippets"} {
		created := tests.NewRequest(t, router, create).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).
			Post(url.Values{"name": {"mine"}}).Do()
		require.Equal(t, http.StatusSeeOther, created.Code, created.Body.String())
		editors[kind] = created.Header().Get("Location")
		require.Contains(t, editors[kind], "/edit")
	}
	return router, cookie, editors
}

// It needs the database: a stylesheet's form with no script — the review's P6 — carries every stylesheet the
// scanner accepts, whatever its signs and its line breaks, and one byte more is refused by the scanner, in
// its own words, with the source kept on the page.
func TestStylesheetForm_CarriesWhatTheScannerAccepts(t *testing.T) {
	router, cookie, editors := stylesheetForms(t)
	comment := func(fill string, size int) string {
		body := strings.Repeat(fill, (size-4)/len(fill))
		return "/*" + body + strings.Repeat("x", size-4-len(body)) + "*/"
	}
	sources := map[string]string{
		"the review's case: 380,004 bytes of three-byte signs":  comment("ż€", 380004),
		"multibyte signs to the limit":                          comment("€", services.CSSMaxBytes),
		"line breaks to the limit, each sent as two bytes":      comment("\n", services.CSSMaxBytes),
		"what a URL-encoded form writes as three, to the limit": comment("{};:#%&+=", services.CSSMaxBytes),
	}
	for kind, editor := range editors {
		save := strings.TrimSuffix(editor, "/edit") + "/save"
		page := tests.NewRequest(t, router, editor).Host(serverHost).Cookie(cookie).Do()
		require.Equal(t, http.StatusOK, page.Code)
		form := page.Document().Find(`form[data-note-save]`)
		require.Equal(t, "multipart/form-data", form.AttrOr("enctype", ""), "%s: the form as a browser with no script sends it", kind)
		require.Equal(t, save, form.AttrOr("action", ""))
		send := func(source string) *tests.Response {
			version := tests.NewRequest(t, router, editor).Host(serverHost).Cookie(cookie).Do().Document().Find(`input[name="version"]`).AttrOr("value", "")
			return tests.NewRequest(t, router, save).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).
				PostMultipart(url.Values{"content": {source}, "version": {version}}).Do()
		}
		for name, source := range sources {
			require.Len(t, source, len(source))
			saved := send(source)
			require.Equal(t, http.StatusSeeOther, saved.Code, "%s: %s", kind, name)
			kept := tests.NewRequest(t, router, editor).Host(serverHost).Cookie(cookie).Do().Document().Find("textarea").Text()
			require.Equal(t, source, kept, "%s: %s: what was sent is what is kept", kind, name)
		}
		tooLong := send(comment("\n", services.CSSMaxBytes+1))
		require.Equal(t, http.StatusUnprocessableEntity, tooLong.Code, "%s: one byte more is the scanner's to refuse, not the route's", kind)
		assert.Contains(t, tooLong.Document().Find(`[role="alert"]`).Text(), "512 KB", kind)
		assert.Len(t, tooLong.Document().Find("textarea").Text(), services.CSSMaxBytes+1, "%s: the refused source stays on the page", kind)
	}
}

// It needs the database: the review's P7 — a stylesheet that opens on blank lines is on the editor's page
// with every one of them, as a browser's parser reads the text area, and a save of what was read changes
// nothing.
func TestStylesheetForm_KeepsTheLinesASourceOpensOn(t *testing.T) {
	router, cookie, editors := stylesheetForms(t)
	for kind, editor := range editors {
		save := strings.TrimSuffix(editor, "/edit") + "/save"
		for name, source := range map[string]string{
			"empty":               "",
			"no blank line":       ":root {}",
			"one blank line":      "\n:root {}",
			"two blank lines":     "\n\n:root {}",
			"blank lines alone":   "\n\n\n",
			"a blank line and CR": "\n\n:root {}\n",
		} {
			for range 2 { // what the page gives is sent back, twice: nothing is lost at any round
				page := tests.NewRequest(t, router, editor).Host(serverHost).Cookie(cookie).Do().Document()
				version := page.Find(`input[name="version"]`).AttrOr("value", "")
				sent := tests.NewRequest(t, router, save).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).
					PostMultipart(url.Values{"content": {source}, "version": {version}}).Do()
				require.Equal(t, http.StatusSeeOther, sent.Code, "%s: %s", kind, name)
				read := tests.NewRequest(t, router, editor).Host(serverHost).Cookie(cookie).Do().Document().Find("textarea").Text()
				require.Equal(t, source, read, "%s: %s", kind, name)
				source = read
			}
		}
	}
}

// It needs the database: the two routes that save a stylesheet take a body of their cap to the byte and
// refuse one byte more before a handler reads it — decision 3's exception — and the stylesheet is unchanged.
func TestStylesheetForm_ItsRoutesTakeTheirCapAndNoMore(t *testing.T) {
	router, cookie, editors := stylesheetForms(t)
	for kind, editor := range editors {
		save := strings.TrimSuffix(editor, "/edit") + "/save"
		read := func() (source, version string) {
			page := tests.NewRequest(t, router, editor).Host(serverHost).Cookie(cookie).Do().Document()
			return page.Find("textarea").Text(), page.Find(`input[name="version"]`).AttrOr("value", "")
		}
		// A form of exactly size bytes: the stylesheet, its version, and a field no handler reads, as long as
		// the size asks.
		send := func(content string, size int) int {
			_, version := read()
			form := func(pad int) (string, []byte) {
				var body bytes.Buffer
				writer := multipart.NewWriter(&body)
				require.NoError(t, writer.SetBoundary("linkwy-test-boundary"))
				for name, value := range map[string]string{"content": content, "version": version, "pad": strings.Repeat("a", pad)} {
					require.NoError(t, writer.WriteField(name, value))
				}
				require.NoError(t, writer.Close())
				return writer.FormDataContentType(), body.Bytes()
			}
			_, empty := form(0)
			contentType, body := form(size - len(empty))
			require.Len(t, body, size)
			return tests.NewRequest(t, router, save).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).PostBody(contentType, body).Do().Code
		}
		assert.Equal(t, http.StatusSeeOther, send(".at-the-cap {}", middleware.StylesheetBodyMax), "%s: a body of the cap is read and saved", kind)
		kept, _ := read()
		assert.Equal(t, ".at-the-cap {}", kept, kind)
		assert.Equal(t, http.StatusBadRequest, send(".past-the-cap {}", middleware.StylesheetBodyMax+1), "%s: one byte more is not read", kind)
		kept, _ = read()
		assert.Equal(t, ".at-the-cap {}", kept, "%s: and nothing of it is saved", kind)
	}
}
