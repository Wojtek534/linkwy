package server

import (
	"bytes"
	"html"
	"maps"
	"net/http"
	"strconv"
	"strings"
)

// DesktopScript adds a native window's private script to full HTML pages using their existing CSP nonce.
// The caller must authenticate the window before using this wrapper. No Wails runtime handshake is needed.
func DesktopScript(script string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !strings.Contains(r.Header.Get("Accept"), "text/html") {
			next.ServeHTTP(w, r)
			return
		}
		response := &downloadResponse{header: make(http.Header), status: http.StatusOK}
		next.ServeHTTP(response, r)
		body := response.body.Bytes()
		_, policy, found := strings.Cut(response.header.Get("Content-Security-Policy"), "script-src 'nonce-")
		nonce, _, ended := strings.Cut(policy, "'")
		if response.status == http.StatusOK && strings.HasPrefix(response.header.Get("Content-Type"), "text/html") && found && ended && nonce != "" && bytes.Contains(body, []byte("</body>")) {
			// The first-run creator and other standalone pages have no library bar.
			// Supply a native caption surface without changing the browser layout.
			if !bytes.Contains(body, []byte(`class="lw-titlebar"`)) {
				body = bytes.Replace(body, []byte("<body>"), []byte(`<body><header class="lw-titlebar" data-native-caption><span data-part="brand">Linkwy</span><span data-part="space"></span></header>`), 1)
			}
			injected := []byte(`<script type="module" nonce="` + html.EscapeString(nonce) + `">` + script + "</script></body>")
			body = bytes.Replace(body, []byte("</body>"), injected, 1)
			response.header.Set("Content-Length", strconv.Itoa(len(body)))
			response.header.Set("Cache-Control", "no-store")
		}
		maps.Copy(w.Header(), response.header)
		w.WriteHeader(response.status)
		// A disconnected web view has no further error channel.
		_, _ = w.Write(body)
	})
}
