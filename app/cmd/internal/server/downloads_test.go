package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDesktopDownloads_SavesAttachmentsAndKeepsThePage(t *testing.T) {
	for _, path := range []string{"/export/links.json", "/export/links.csv", "/export/links.html", "/export/notes.zip", "/export/archive", "/workpod/example/export"} {
		t.Run(path, func(t *testing.T) {
			var savedName string
			var savedBytes []byte
			handler := DesktopDownloads(func(name string, data []byte) {
				savedName, savedBytes = name, data
			})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Disposition", `attachment; filename="library.json"`)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte("export bytes"))
			}))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, http.NoBody))
			assert.Equal(t, "library.json", savedName)
			assert.Equal(t, []byte("export bytes"), savedBytes)
			assert.Equal(t, http.StatusNoContent, response.Code)
			assert.Empty(t, response.Body.String())
			assert.Empty(t, response.Header().Get("Content-Disposition"))
			assert.Equal(t, "no-store", response.Header().Get("Cache-Control"))
		})
	}
}

func TestDesktopDownloads_PreservesErrorsAndOtherPages(t *testing.T) {
	for _, test := range []struct {
		path   string
		status int
	}{
		{path: "/export/notes.zip", status: http.StatusBadRequest},
		{path: "/export/archive", status: http.StatusForbidden},
		{path: "/settings/import-export", status: http.StatusOK},
		{path: "/export/links.json", status: http.StatusOK},
	} {
		t.Run(test.path+http.StatusText(test.status), func(t *testing.T) {
			handler := DesktopDownloads(func(string, []byte) { t.Error("a page was saved as an export") })(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte("original page"))
			}))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, http.NoBody))
			assert.Equal(t, test.status, response.Code)
			assert.Equal(t, "text/html", response.Header().Get("Content-Type"))
			assert.Equal(t, "original page", response.Body.String())
		})
	}
}
