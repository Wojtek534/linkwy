package server

import (
	"bytes"
	"maps"
	"mime"
	"net/http"
	"strings"
)

// DesktopDownloads delivers exports to the desktop's save dialog. A 204 response keeps the web view
// on its current page; ordinary pages and failed exports keep their original response.
// The caller authenticates the native window before using this wrapper.
// save must return promptly, scheduling any user interaction outside the HTTP request's deadline.
func DesktopDownloads(save func(string, []byte)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path := r.URL.Path
			export := strings.HasPrefix(path, "/export/") || strings.HasPrefix(path, "/workpod/") && strings.HasSuffix(path, "/export")
			if r.Method != http.MethodGet || !export {
				next.ServeHTTP(w, r)
				return
			}
			response := &downloadResponse{header: make(http.Header), status: http.StatusOK}
			next.ServeHTTP(response, r)
			kind, params, err := mime.ParseMediaType(response.header.Get("Content-Disposition"))
			if response.status == http.StatusOK && err == nil && kind == "attachment" && params["filename"] != "" {
				w.Header().Set("Cache-Control", "no-store")
				w.WriteHeader(http.StatusNoContent)
				save(params["filename"], response.body.Bytes())
				return
			}
			maps.Copy(w.Header(), response.header)
			w.WriteHeader(response.status)
			// A disconnected web view has no further error channel.
			_, _ = w.Write(response.body.Bytes())
		})
	}
}

type downloadResponse struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func (r *downloadResponse) Header() http.Header { return r.header }

func (r *downloadResponse) WriteHeader(status int) { r.status = status }

func (r *downloadResponse) Write(data []byte) (int, error) { return r.body.Write(data) }
