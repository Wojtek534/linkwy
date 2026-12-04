package middleware

import (
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
)

const (
	// bodyLimit is the most a request's body may hold: a form of the app is far smaller.
	bodyLimit = "1M"
	// uploadLimit is the most the body of a route that takes a file may hold: an archive of 5 MB — a
	// theme, an icon pack — and the 64 KB a form may add around it.
	uploadLimit = "5184KiB"
)

// BodyLimit refuses a request whose body is larger than its route may take, by the length it declares and
// again as it is read, so no request can make the program hold more than that. A route takes a form's size;
// only one that upload names — by its method and its path as the route table writes it — takes a file's.
func BodyLimit(upload func(method, path string) bool) echo.MiddlewareFunc {
	form, file := echomw.BodyLimit(bodyLimit), echomw.BodyLimit(uploadLimit)
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		asForm, asFile := form(next), file(next)
		return func(ctx echo.Context) error {
			if upload != nil && upload(ctx.Request().Method, ctx.Path()) {
				return asFile(ctx)
			}
			return asForm(ctx)
		}
	}
}
