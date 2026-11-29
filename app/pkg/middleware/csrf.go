package middleware

import (
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
)

const (
	// CSRFContextKey is where a request's forgery token stands for the templates, which print it into each form.
	CSRFContextKey = contextx.CSRFKey
	// CSRFFormField is the name of the form field the token comes back in.
	CSRFFormField = "_csrf"
	// CSRFHeader is the name of the header the token comes back in, where a script sends the request.
	CSRFHeader = "X-Csrf-Token"

	csrfCookie    = "linkwy-csrf"
	messageForged = "This request did not come from Linkwy's own page. Reload the page and try again."
)

// CSRF refuses a request that changes state unless it proves it comes from Linkwy's own page: by the browser's
// own word on where it comes from, or by the token the page was given. A GET changes nothing and passes. Every
// refusal is logged and answered alike, whichever proof was missing.
func CSRF(edition domain.Edition) echo.MiddlewareFunc {
	check := echomw.CSRFWithConfig(echomw.CSRFConfig{
		TokenLookup:    "header:" + CSRFHeader + ",form:" + CSRFFormField,
		ContextKey:     CSRFContextKey,
		CookieName:     cookieName(edition, csrfCookie),
		CookiePath:     "/",
		CookieSecure:   edition == domain.EditionServer,
		CookieHTTPOnly: true, // the token reaches a form through its template, never through a script
		CookieSameSite: cookieSameSite,
	})
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			passed := false
			err := check(func(ctx echo.Context) error {
				passed = true
				return next(ctx)
			})(ctx)
			if err != nil && !passed {
				logx.Ctx(ctx).Warn("a forged request was refused", logx.Err(err), "remote_ip", ctx.RealIP())
				return domain.NewAuthorizationError(messageForged)
			}
			return err
		}
	}
}
