package middleware

import (
	"time"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
)

const (
	rateLimit        = 30              // requests a second one sender may keep up
	rateLimitBurst   = 90              // requests one sender may send at once: a page and what it loads
	rateLimitExpires = 3 * time.Minute // how long a sender's count is kept after its last request
)

// RateLimit holds every sender to a number of requests a second, counted by the sender's address as the router
// finds it: the connection's, or the forwarded address of a proxy the host names — never by a header any other
// sender wrote.
func RateLimit() echo.MiddlewareFunc {
	return echomw.RateLimiterWithConfig(echomw.RateLimiterConfig{
		Store: echomw.NewRateLimiterMemoryStoreWithConfig(echomw.RateLimiterMemoryStoreConfig{
			Rate:      rateLimit,
			Burst:     rateLimitBurst,
			ExpiresIn: rateLimitExpires,
		}),
		IdentifierExtractor: func(ctx echo.Context) (string, error) {
			return ctx.RealIP(), nil
		},
		ErrorHandler: func(_ echo.Context, err error) error {
			return domain.NewInternalError(err) // a limiter that cannot count refuses
		},
		DenyHandler: func(ctx echo.Context, identifier string, _ error) error {
			logx.Ctx(ctx).Warn("a sender passed the rate limit", "remote_ip", identifier)
			return domain.NewRateLimitError()
		},
	})
}
