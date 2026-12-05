// Package tests holds what the program's tests share: the container built as the program builds it, on a
// temporary folder, and a way to send it a request and read the answer.
package tests

import (
	"bytes"
	"io"
	"log/slog"
	"maps"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

// DesktopHost is the address a browser sends the desktop edition its requests to.
const DesktopHost = "127.0.0.1:8455"

// NewContainer builds the container of the given edition on a temporary data folder, shut down when the test
// ends. The program's log goes to the returned buffer, as JSON lines, from the debug level up.
func NewContainer(t *testing.T, edition domain.Edition) (*services.Container, *bytes.Buffer) {
	t.Helper()
	t.Setenv("LW_EDITION", string(edition))
	t.Setenv("LW_DATA_DIR", t.TempDir())
	t.Setenv("LW_HTTP_HOST", "")
	t.Setenv("LW_HTTP_PORT", "")
	t.Setenv("LW_LOG_LEVEL", "debug")
	c, err := services.NewContainer(t.Context(), "test")
	require.NoError(t, err)
	// Ordinary feature fixtures start after onboarding; first-run tests explicitly set the flag again.
	if c.LocalUser != nil {
		require.NoError(t, c.Repository.UserRepository.EndFirstRun(t.Context(), c.LocalUser.ID))
		c.LocalUser.IsFirstLogin = false
	}
	t.Cleanup(func() { require.NoError(t, c.Shutdown(t.Context())) })

	log := new(bytes.Buffer)
	logx.Init(&syncWriter{w: log}, logx.FormatJSON, slog.LevelDebug)
	t.Cleanup(func() { logx.Init(io.Discard, logx.FormatJSON, slog.LevelError) })
	return c, log
}

// Request is one request to the program, built up step by step and sent with Do.
type Request struct {
	t       *testing.T
	handler http.Handler
	method  string
	path    string
	host    string
	body    io.Reader
	header  http.Header
	cookies []*http.Cookie
	sender  string
}

// NewRequest returns a GET for the path, addressed as a browser addresses the desktop edition.
func NewRequest(t *testing.T, handler http.Handler, path string) *Request {
	t.Helper()
	return &Request{t: t, handler: handler, method: http.MethodGet, path: path, host: DesktopHost, header: http.Header{}}
}

// Host sends the request to another host than the desktop's own.
func (r *Request) Host(host string) *Request {
	r.host = host
	return r
}

// From sends the request from another address than the one every test's request comes from, so that a test
// which sends many is not counted as one sender in a hurry. The address is an IP with a port.
func (r *Request) From(sender string) *Request {
	r.sender = sender
	return r
}

// Header adds a header to the request.
func (r *Request) Header(name, value string) *Request {
	r.header.Set(name, value)
	return r
}

// Cookie sends a cookie with the request.
func (r *Request) Cookie(cookie *http.Cookie) *Request {
	r.cookies = append(r.cookies, cookie)
	return r
}

// Post makes the request a POST of the form's values.
func (r *Request) Post(form url.Values) *Request {
	r.method = http.MethodPost
	r.body = strings.NewReader(form.Encode())
	r.header.Set("Content-Type", "application/x-www-form-urlencoded")
	return r
}

// PostBody makes the request a POST of the bytes given, as the type given.
func (r *Request) PostBody(contentType string, body []byte) *Request {
	r.method = http.MethodPost
	r.body = bytes.NewReader(body)
	r.header.Set("Content-Type", contentType)
	return r
}

// PostMultipart makes the request a POST of the form's values as a browser sends a form whose encoding is
// multipart/form-data: each value a part, its line breaks sent as CR LF.
func (r *Request) PostMultipart(form url.Values) *Request {
	r.t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for name, values := range form {
		for _, value := range values {
			value = strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", "\n"), "\n", "\r\n")
			require.NoError(r.t, writer.WriteField(name, value))
		}
	}
	require.NoError(r.t, writer.Close())
	r.method = http.MethodPost
	r.body = &body
	r.header.Set("Content-Type", writer.FormDataContentType())
	return r
}

// PostFile makes the request a POST of a form in parts that carries one file, in the field given, under
// the name its sender gave it: what a form with a file upload sends.
func (r *Request) PostFile(field, name string, content []byte) *Request {
	r.t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(field, name)
	require.NoError(r.t, err)
	_, err = part.Write(content)
	require.NoError(r.t, err)
	require.NoError(r.t, writer.Close())
	r.method = http.MethodPost
	r.body = &body
	r.header.Set("Content-Type", writer.FormDataContentType())
	return r
}

// Do sends the request and returns the answer.
func (r *Request) Do() *Response {
	r.t.Helper()
	request := httptest.NewRequestWithContext(r.t.Context(), r.method, r.path, r.body)
	request.Host = r.host
	if r.sender != "" {
		request.RemoteAddr = r.sender
	}
	maps.Copy(request.Header, r.header)
	for _, cookie := range r.cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	r.handler.ServeHTTP(recorder, request)
	return &Response{t: r.t, ResponseRecorder: recorder}
}

// Response is the program's answer to one request.
type Response struct {
	*httptest.ResponseRecorder
	t *testing.T
}

// Document returns the answer's body, parsed as HTML.
func (r *Response) Document() *goquery.Document {
	r.t.Helper()
	document, err := goquery.NewDocumentFromReader(bytes.NewReader(r.Body.Bytes()))
	require.NoError(r.t, err)
	return document
}

// Cookie returns the cookie of that name the answer sets, or nil where it sets none.
func (r *Response) Cookie(name string) *http.Cookie {
	for _, cookie := range r.Result().Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}
