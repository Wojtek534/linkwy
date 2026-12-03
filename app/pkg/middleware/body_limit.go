package middleware

import (
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
)

// bodyLimit is the most a request's body may hold: a form of the app is far smaller. A route that takes a file
// sets its own, larger cap.
const bodyLimit = "1M"

// BodyLimit refuses a request whose body is larger than a form can be, by the length it declares and again as it
// is read, so no request can make the program hold more than that.
func BodyLimit() echo.MiddlewareFunc {
	return echomw.BodyLimit(bodyLimit)
}
