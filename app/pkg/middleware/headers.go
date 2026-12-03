package middleware

import (
	"crypto/rand"
	"encoding/base64"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

const (
	nonceSize = 16 // bytes

	// The policy names this program alone and evaluates nothing: a script runs only with the response's nonce,
	// nothing is loaded from another address, nothing may frame a page, and a form posts only to the program.
	contentSecurityPolicy = "default-src 'none'; script-src 'nonce-%NONCE%'; style-src 'self'; img-src 'self'; " +
		"font-src 'self'; connect-src 'self'; manifest-src 'self'; form-action 'self'; frame-ancestors 'none'; " +
		"base-uri 'none'; object-src 'none'"
	// What the product does not use is switched off.
	permissionsPolicy = "accelerometer=(), camera=(), geolocation=(), gyroscope=(), magnetometer=(), " +
		"microphone=(), payment=(), usb=()"
	strictTransport = "max-age=63072000; includeSubDomains"
	// An answer may hold what is its user's alone, so nothing between the program and the browser keeps it. A
	// file of the program itself says otherwise, in its own handler.
	cacheNever  = "no-store"
	schemeHTTPS = "https"
)

// SecurityHeaders sets the headers every response carries — a page, an API answer, an error, a redirect — and
// records the response's nonce for the templates. A server adds the transport header when the request came over
// HTTPS; the desktop, on plain loopback, never does.
func SecurityHeaders(edition domain.Edition) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			nonce := newNonce()
			contextx.SetNonce(ctx, nonce)
			header := ctx.Response().Header()
			header.Set("Content-Security-Policy", strings.Replace(contentSecurityPolicy, "%NONCE%", nonce, 1))
			header.Set("X-Content-Type-Options", "nosniff")
			header.Set("Referrer-Policy", "no-referrer")
			header.Set("Permissions-Policy", permissionsPolicy)
			header.Set("Cross-Origin-Opener-Policy", "same-origin")
			header.Set("Cross-Origin-Resource-Policy", "same-origin")
			header.Set(echo.HeaderCacheControl, cacheNever)
			if edition == domain.EditionServer && cameOverHTTPS(ctx) {
				header.Set("Strict-Transport-Security", strictTransport)
			}
			return next(ctx)
		}
	}
}

// cameOverHTTPS reports whether the request reached the server over HTTPS: on a connection of its own, or by
// the word of the reverse proxy in front of it. A sender can write that header too, and gains nothing by it: a
// browser takes the transport header only from an answer that did come over HTTPS.
func cameOverHTTPS(ctx echo.Context) bool {
	return ctx.Request().TLS != nil || ctx.Request().Header.Get(echo.HeaderXForwardedProto) == schemeHTTPS
}

// newNonce returns the random value one response's scripts must carry.
func newNonce() string {
	nonce := make([]byte, nonceSize)
	_, _ = rand.Read(nonce) // crypto/rand never fails: it stops the program where the system has no random source
	return base64.RawStdEncoding.EncodeToString(nonce)
}
