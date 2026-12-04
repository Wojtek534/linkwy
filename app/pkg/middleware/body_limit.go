package middleware

import (
	"strconv"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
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
)

const (
	// bodyLimit is the most a request's body may hold: a form of the app is far smaller.
	bodyLimit = "1M"
	// uploadLimit is the most the body of a route that takes a file may hold: an archive of 5 MB — a
	// theme, an icon pack — and the 64 KB a form may add around it.
	uploadLimit = "5184KiB"
	// stylesheetMax is the most a stylesheet may hold: services.CSSMaxBytes, which the scanner holds it to
	// and a test holds this to.
	stylesheetMax = 512 << 10
	// StylesheetBodyMax is the most the body of a route that saves a stylesheet may hold, 1,032 KiB: the
	// largest stylesheet with every byte of it a line break, which a browser sends as two, and 8 KiB for
	// the form's other fields and the marks between them. A stylesheet the scanner accepts always fits, and
	// one it refuses for its size is still read whole where it is under twice the limit, so that the
	// scanner answers and not the route.
	StylesheetBodyMax = 2*stylesheetMax + 8<<10
)

// BodyLimit refuses a request whose body is larger than its route may take, by the length it declares and
// again as it is read, so no request can make the program hold more than that. A route takes a form's size;
// only one that kind names otherwise — by its method and its path as the route table writes it — takes a
// file's or a stylesheet's.
func BodyLimit(kind func(method, path string) BodyKind) echo.MiddlewareFunc {
	form, file := echomw.BodyLimit(bodyLimit), echomw.BodyLimit(uploadLimit)
	stylesheet := echomw.BodyLimit(strconv.Itoa(StylesheetBodyMax) + "B")
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		asForm, asFile, asStylesheet := form(next), file(next), stylesheet(next)
		return func(ctx echo.Context) error {
			if kind == nil {
				return asForm(ctx)
			}
			switch kind(ctx.Request().Method, ctx.Path()) {
			case BodyFile:
				return asFile(ctx)
			case BodyStylesheet:
				return asStylesheet(ctx)
			default:
				return asForm(ctx)
			}
		}
	}
}
