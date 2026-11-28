package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/logx"
)

const (
	headerRequestID = "X-Request-Id"
	requestIDSize   = 16 // bytes
)

// Request gives the request an identifier of its own and a logger that carries it, sends the identifier back in
// a header, and writes one line when the request is answered: the method, the path without its query, the
// status, the time taken and the sender's address — never a header and never a body.
func Request() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			id := newRequestID()
			contextx.SetRequestID(ctx, id)
			ctx.Response().Header().Set(headerRequestID, id)
			logger := logx.With("request_id", id)
			logx.Set(ctx, logger)

			started := time.Now()
			if err := next(ctx); err != nil {
				ctx.Error(err) // the error handler answers now, so the line below knows the status
			}
			logger.Info("request",
				"method", ctx.Request().Method,
				"path", ctx.Request().URL.Path,
				"status", ctx.Response().Status,
				"duration_ms", time.Since(started).Milliseconds(),
				"remote_ip", ctx.RealIP(),
			)
			return nil
		}
	}
}

// newRequestID returns a random identifier for one request.
func newRequestID() string {
	id := make([]byte, requestIDSize)
	_, _ = rand.Read(id) // crypto/rand never fails: it stops the program where the system has no random source
	return hex.EncodeToString(id)
}
