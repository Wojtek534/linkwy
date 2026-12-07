package server

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDesktopScript_UsesPageNonceWithoutTheWailsRuntime(t *testing.T) {
	handler := DesktopScript("activateNativePicker();", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-page-nonce'; connect-src 'self'")
		w.Header().Set("Content-Length", "0")
		_, _ = w.Write([]byte("<!doctype html><html><body>Backup folder</body></html>"))
	}))
	r := httptest.NewRequest(http.MethodGet, "/settings/import-export", http.NoBody)
	r.Header.Set("Accept", "text/html")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	assert.Contains(t, w.Body.String(), `<script type="module" nonce="page-nonce">activateNativePicker();</script></body>`)
	assert.Equal(t, strconv.Itoa(w.Body.Len()), w.Header().Get("Content-Length"))
	assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
}
