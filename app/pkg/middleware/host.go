package middleware

import (
	"net"
	"slices"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
)

// HostCheck lets through only a request addressed to the desktop's own loopback address and port. Any page the
// user opens can send a request to a loopback port, and a name an attacker points at 127.0.0.1 reaches it too;
// neither can make the browser send this Host.
func HostCheck(port int) echo.MiddlewareFunc {
	allowed := []string{
		net.JoinHostPort("127.0.0.1", strconv.Itoa(port)),
		net.JoinHostPort("localhost", strconv.Itoa(port)),
	}
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			if !slices.Contains(allowed, ctx.Request().Host) {
				logx.Ctx(ctx).Warn("a request for another host was refused", "host", ctx.Request().Host)
				return domain.NewAuthorizationError("This address is not Linkwy's own.")
			}
			return next(ctx)
		}
	}
}
