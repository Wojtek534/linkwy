package handlers

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// TestStatic_ServesTheFilesOfThisBuild opens a database in a temporary folder.
func TestStatic_ServesTheFilesOfThisBuild(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionServer)
	router, err := NewRouter(c)
	require.NoError(t, err)
	prefix := "/static/" + c.Static.Tag() + "/"

	cases := []struct {
		name       string
		path       string
		wantStatus int
		wantType   string
	}{
		{name: "the stylesheet, to someone not signed in", path: prefix + "css/app.css", wantStatus: http.StatusOK, wantType: "text/css; charset=utf-8"},
		{name: "a script", path: prefix + "vendor/htmx.min.js", wantStatus: http.StatusOK, wantType: "text/javascript; charset=utf-8"},
		{name: "the font", path: prefix + "font/IBMPlexSans-Regular.woff2", wantStatus: http.StatusOK, wantType: "font/woff2"},
		{name: "another build's address", path: "/static/000000000000/css/app.css", wantStatus: http.StatusNotFound},
		{name: "a file that is not there", path: prefix + "css/none.css", wantStatus: http.StatusNotFound},
		{name: "a folder", path: prefix + "css", wantStatus: http.StatusNotFound},
		{name: "a kind of file that is not served", path: prefix + "js/globals.d.ts", wantStatus: http.StatusNotFound},
		{name: "a path that climbs out", path: prefix + "css/%2e%2e/%2e%2e/go.mod", wantStatus: http.StatusNotFound},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			response := tests.NewRequest(t, router, tt.path).Do()
			require.Equal(t, tt.wantStatus, response.Code)
			assert.Equal(t, "nosniff", response.Header().Get("X-Content-Type-Options"))
			if tt.wantStatus == http.StatusOK {
				assert.Equal(t, tt.wantType, response.Header().Get("Content-Type"))
				assert.Equal(t, cacheForever, response.Header().Get("Cache-Control"))
				assert.NotZero(t, response.Body.Len())
			} else {
				assert.Equal(t, "no-store", response.Header().Get("Cache-Control"), "an error was marked to be kept")
			}
		})
	}
}

// TestDev_PagesStandOnlyInADevelopmentBuild opens a database in a temporary folder.
func TestDev_PagesStandOnlyInADevelopmentBuild(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionDesktop)
	release, err := NewRouter(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, tests.NewRequest(t, release, "/dev/scripts").Host(tests.DesktopHost).Do().Code)

	c.Development = true
	development, err := NewRouter(c)
	require.NoError(t, err)
	response := tests.NewRequest(t, development, "/dev/scripts").Host(tests.DesktopHost).Do()
	require.Equal(t, http.StatusOK, response.Code)
	document := response.Document()

	// Every script runs by the response's nonce, and each address is a file of this build.
	scripts := document.Find("script")
	assert.Equal(t, 10, scripts.Length())
	nonce, _ := scripts.First().Attr("nonce")
	assert.Contains(t, response.Header().Get("Content-Security-Policy"), "script-src 'nonce-"+nonce+"'")
	for i := range scripts.Length() {
		script := scripts.Eq(i)
		assert.Equal(t, nonce, script.AttrOr("nonce", ""), "a script carries no nonce, or another response's")
		assert.Empty(t, script.Text(), "a script is written into the page")
		file := tests.NewRequest(t, development, script.AttrOr("src", "")).Host(tests.DesktopHost).Do()
		assert.Equal(t, http.StatusOK, file.Code, script.AttrOr("src", ""))
	}
	assert.Equal(t, 0, document.Find("style, [style]").Length(), "the page carries a style of its own")
	assert.Equal(t, 11, document.Find("[data-probe] svg.lw-icon").Length(), "a check's row has no icon")

	// htmx's part is the content alone, without its frame.
	fragment := tests.NewRequest(t, development, "/dev/scripts/fragment").Host(tests.DesktopHost).Header("HX-Request", "true").Do()
	require.Equal(t, http.StatusOK, fragment.Code)
	assert.Equal(t, `<p data-probe-fragment>Fetched by htmx.</p>`, fragment.Body.String())
}
