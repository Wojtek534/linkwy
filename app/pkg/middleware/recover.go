package middleware

import (
	"fmt"
	"runtime/debug"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
)

// Recover turns a panic in anything after it into an internal error: the log gets the panic and its stack, the
// client gets the error page and nothing of either, and the program keeps running.
func Recover() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) (err error) {
			defer func() {
				if recovered := recover(); recovered != nil {
					logx.Ctx(ctx).Error("a request panicked", "panic", fmt.Sprint(recovered), "stack", string(debug.Stack()))
					err = domain.NewInternalError(fmt.Errorf("panic: %v", recovered))
				}
			}()
			return next(ctx)
		}
	}
}
