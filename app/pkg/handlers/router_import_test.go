package handlers

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/middleware"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// keeping returns a route that takes an import and keeps its file in the upload store, as an import's own
// route does, answering with the bytes kept; kept counts the files it kept.
func keeping(uploads func() *services.Uploads, limit func() int64, kept *int) Route {
	return Route{Method: http.MethodPost, Path: "/import-probe", Name: "import probe", Guard: GuardUser, Import: true, Handler: func(ctx echo.Context) error {
		upload, err := uploads().KeepFile(ctx.Request(), contextx.User(ctx).UUID, "file", limit())
		if err != nil {
			return domain.NewValidationError("The file was not taken", err.Error())
		}
		*kept++
		return ctx.String(http.StatusOK, strconv.FormatInt(upload.Size, 10))
	}}
}

// It needs the database: a route whose row says it takes an import takes a file of the import's cap, to the
// byte, and no other route does.
func TestRouter_LetsAnImportThroughToItsCap(t *testing.T) {
	t.Setenv("LW_UPLOAD_IMPORT_MB", "2")
	var (
		c    *services.Container
		kept int
		ran  int
	)
	router, c, _ := newRouter(t, domain.EditionDesktop,
		keeping(func() *services.Uploads { return c.Uploads }, func() int64 { return c.Config.Upload.ImportBytes() }, &kept),
		probe(http.MethodPost, "/form", GuardUser, &ran))
	send := func(path string, size int) *tests.Response {
		return tests.NewRequest(t, router, path).PostFile("file", "library.zip", bytes.Repeat([]byte("a"), size)).Header("Sec-Fetch-Site", "same-origin").Do()
	}

	whole := send("/import-probe", 2<<20)
	require.Equal(t, http.StatusOK, whole.Code, "a file of the cap, to the byte, with its form around it")
	assert.Equal(t, strconv.Itoa(2<<20), whole.Body.String())
	assert.Equal(t, http.StatusBadRequest, send("/import-probe", 2<<20+1).Code, "one byte over the cap: its store refuses it")
	assert.Equal(t, http.StatusBadRequest, send("/import-probe", 2<<20+middleware.FormAround).Code, "past the form around it: the route refuses it unread")
	assert.Equal(t, 1, kept)
	assert.Equal(t, http.StatusBadRequest, send("/form", 2<<20).Code, "2 MB on a form's route")
	assert.Zero(t, ran)
}

// It needs the database: the two caps are the settings', so a server that sets them larger takes larger files.
func TestRouter_TakesTheSizesTheSettingsGive(t *testing.T) {
	t.Setenv("LW_UPLOAD_IMPORT_MB", "60")
	t.Setenv("LW_UPLOAD_APPEARANCE_MB", "8")
	var (
		c    *services.Container
		kept int
		ran  int
	)
	install := probe(http.MethodPost, "/install", GuardUser, &ran)
	install.Upload = true
	router, c, _ := newRouter(t, domain.EditionServer,
		keeping(func() *services.Uploads { return c.Uploads }, func() int64 { return c.Config.Upload.ImportBytes() }, &kept), install)
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	cookie := signIn(t, c, owner)
	request := func(path string) *tests.Request {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", "same-origin")
	}
	file := func(size int) []byte { return bytes.Repeat([]byte("a"), size) }

	taken := request("/import-probe").PostFile("file", "library.zip", file(55<<20)).Do()
	require.Equal(t, http.StatusOK, taken.Code, "55 MB where the server's cap is 60")
	assert.Equal(t, strconv.Itoa(55<<20), taken.Body.String())
	assert.Equal(t, http.StatusBadRequest, request("/import-probe").PostFile("file", "library.zip", file(61<<20)).Do().Code, "61 MB")
	assert.Equal(t, 1, kept)

	assert.Equal(t, http.StatusOK, request("/install").PostFile("archive", "theme.zip", file(7<<20)).Do().Code, "an archive of 7 MB where the cap is 8")
	assert.Equal(t, http.StatusBadRequest, request("/install").PostFile("archive", "theme.zip", file(9<<20)).Do().Code, "9 MB")
	assert.Equal(t, 1, ran)
	assert.Equal(t, int64(8<<20), services.InstallLimits(c.Config.Upload.AppearanceBytes()).Packed, "and the archive's reader is given the same cap")
}

// It needs the database, and a server on a port of its own: a route that takes an import is given its own
// time to read its body and to answer, where every other route's body has the server's.
func TestRouter_GivesAnImportItsOwnTimeToArrive(t *testing.T) {
	const serverTime, pause = 150 * time.Millisecond, 600 * time.Millisecond
	require.Greater(t, middleware.ImportReadTime, 4*pause, "the import's own time must outlast the test's pause")
	read := func(ctx echo.Context) error {
		body, err := io.ReadAll(ctx.Request().Body)
		if err != nil {
			return domain.NewValidationError("The body did not arrive", err.Error())
		}
		return ctx.String(http.StatusOK, strconv.Itoa(len(body)))
	}
	router, _, _ := newRouter(t, domain.EditionDesktop,
		Route{Method: http.MethodPost, Path: "/slow-import", Name: "slow import", Guard: GuardUser, Import: true, Handler: read},
		Route{Method: http.MethodPost, Path: "/slow-form", Name: "slow form", Guard: GuardUser, Handler: read})
	server := httptest.NewUnstartedServer(router)
	server.Config.ReadTimeout, server.Config.WriteTimeout = serverTime, serverTime
	server.Start()
	t.Cleanup(server.Close)

	// send writes a request's headers and half its body, waits past the server's own time, writes the rest,
	// and returns the status of the answer, or 0 where the server closed the connection without one.
	send := func(path string) int {
		var dialer net.Dialer
		connection, err := dialer.DialContext(t.Context(), "tcp", server.Listener.Addr().String())
		require.NoError(t, err)
		defer connection.Close()
		body := strings.Repeat("a", 2000)
		_, err = fmt.Fprintf(connection, "POST %s HTTP/1.1\r\nHost: %s\r\nSec-Fetch-Site: same-origin\r\nContent-Type: text/plain\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", path, tests.DesktopHost, len(body), body[:1000])
		require.NoError(t, err)
		time.Sleep(pause)
		if _, err := connection.Write([]byte(body[1000:])); err != nil {
			return 0
		}
		answer, err := http.ReadResponse(bufio.NewReader(connection), nil)
		if err != nil {
			return 0
		}
		defer answer.Body.Close()
		return answer.StatusCode
	}
	assert.Equal(t, http.StatusOK, send("/slow-import"), "an import that arrives slower than the server's own time is read whole and answered")
	assert.NotEqual(t, http.StatusOK, send("/slow-form"), "a form that slow is not")
}
