package middleware

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"

	"github.com/wojtek534/linkwy/app/pkg/logx"
)

// BodyKind is what a route's body may hold, and so how large it may be.
type BodyKind int

const (
	// BodyForm is a form of the app: every route's, unless its row says otherwise.
	BodyForm BodyKind = iota
	// BodyFile is an archive — a theme, an icon pack — with its form around it.
	BodyFile
	// BodyStylesheet is a form that carries one stylesheet, a theme's or a snippet's, as an editor saves it.
	BodyStylesheet
	// BodyImport is a file to import — a bookmarks file, a CSV, a Linkwy archive — with its form around it.
	BodyImport
)

const (
	// bodyLimit is the most a request's body may hold: a form of the app is far smaller.
	bodyLimit = "1M"
	// FormAround is the most a form may add around the file it carries: its other fields and the marks
	// between its parts, 64 KiB.
	FormAround = 64 << 10
	// stylesheetMax is the most a stylesheet may hold: services.CSSMaxBytes, which the scanner holds it to
	// and a test holds this to.
	stylesheetMax = 512 << 10
	// StylesheetBodyMax is the most the body of a route that saves a stylesheet may hold, 1,032 KiB: the
	// largest stylesheet with every byte of it a line break, which a browser sends as two, and 8 KiB for
	// the form's other fields and the marks between them. A stylesheet the scanner accepts always fits, and
	// one it refuses for its size is still read whole where it is under twice the limit, so that the
	// scanner answers and not the route.
	StylesheetBodyMax = 2*stylesheetMax + 8<<10
	// ImportReadTime is how long a route that takes a file to import may take to read its body: a slow
	// line sends the largest file in it, where every other route's body has the server's own, shorter time.
	ImportReadTime = 10 * time.Minute
	// importAnswerTime is how long such a route has, after its body's time, to write its answer.
	importAnswerTime = time.Minute
)

// BodyLimits are the sizes of the two kinds of file a route may take, in bytes, as the settings give them.
type BodyLimits struct {
	// File is the most an archive of a theme or an icon pack may hold.
	File int64
	// Import is the most a file to import may hold.
	Import int64
}

// BodyLimit refuses a request whose body is larger than its route may take, by the length it declares and
// again as it is read, so no request can make the program hold more than that. A route takes a form's size;
// only one that kind names otherwise — by its method and its path as the route table writes it — takes a
// file's, a stylesheet's or an import's, each with the form around it. A route that takes an import is also
// given ImportReadTime to send it, through the request's own deadline.
func BodyLimit(limits BodyLimits, kind func(method, path string) BodyKind) echo.MiddlewareFunc {
	bytesOf := func(size int64) string { return strconv.FormatInt(size, 10) + "B" }
	form := echomw.BodyLimit(bodyLimit)
	file := echomw.BodyLimit(bytesOf(limits.File + FormAround))
	stylesheet := echomw.BodyLimit(bytesOf(StylesheetBodyMax))
	imported := echomw.BodyLimit(bytesOf(limits.Import + FormAround))
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		asForm, asFile, asStylesheet, asImport := form(next), file(next), stylesheet(next), imported(next)
		return func(ctx echo.Context) error {
			if kind == nil {
				return asForm(ctx)
			}
			switch kind(ctx.Request().Method, ctx.Path()) {
			case BodyFile:
				return asFile(ctx)
			case BodyStylesheet:
				return asStylesheet(ctx)
			case BodyImport:
				allowImportTime(ctx)
				return asImport(ctx)
			default:
				return asForm(ctx)
			}
		}
	}
}

// allowImportTime moves the deadlines of one request's connection: ImportReadTime to read its body, and a
// minute more to write its answer, which the server's own time for an answer would end before a slow body
// did. A connection that has no deadline to move — a test's recorder — keeps what it has.
func allowImportTime(ctx echo.Context) {
	connection := http.NewResponseController(ctx.Response().Writer)
	read := time.Now().Add(ImportReadTime)
	for _, err := range []error{connection.SetReadDeadline(read), connection.SetWriteDeadline(read.Add(importAnswerTime))} {
		if err != nil && !errors.Is(err, http.ErrNotSupported) {
			logx.Ctx(ctx).Warn("an import keeps the server's own time: its deadline could not be moved", logx.Err(err))
		}
	}
}
