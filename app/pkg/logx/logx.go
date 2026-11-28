// Package logx is the one logger the program writes through: Go's log/slog, with every secret taken out of a line
// before it is written.
package logx

import (
	"io"
	"log/slog"
	"strings"
	"sync/atomic"

	"github.com/labstack/echo/v4"
)

// Format is the form a log line takes.
type Format string

// The forms a log line can take: text for a person at the desktop, JSON for a server's collector.
const (
	FormatText Format = "text"
	FormatJSON Format = "json"
)

const (
	contextKey = "linkwy.logger"
	redacted   = "[redacted]"
	keyError   = "error"
)

// secretWords are the words that mark a field as a secret, wherever they stand in its name: the field is written,
// its value never is.
var secretWords = []string{
	"password", "passwd", "secret", "token", "cookie", "authorization", "session", "csrf", "api_key", "apikey",
	"encryption_key", "private_key", "access_key", "recovery_code", "nonce",
}

// logger is the program's logger. It discards every line until Init gives it somewhere to write.
var logger atomic.Pointer[slog.Logger]

// Init sets where the program's log goes, in which form, and from which level up.
func Init(w io.Writer, format Format, level slog.Level) {
	logger.Store(New(w, format, level))
}

// New returns a logger that writes to w and redacts secrets. The program's own is set with Init; a test makes
// one to read what a request logged.
func New(w io.Writer, format Format, level slog.Level) *slog.Logger {
	options := &slog.HandlerOptions{Level: level, ReplaceAttr: redact}
	if format == FormatJSON {
		return slog.New(slog.NewJSONHandler(w, options))
	}
	return slog.New(slog.NewTextHandler(w, options))
}

// redact replaces the value of a field whose name marks it as a secret, and writes every time in UTC.
func redact(_ []string, attr slog.Attr) slog.Attr {
	if attr.Key == slog.TimeKey && attr.Value.Kind() == slog.KindTime {
		return slog.Time(attr.Key, attr.Value.Time().UTC())
	}
	name := strings.ToLower(attr.Key)
	for _, word := range secretWords {
		if strings.Contains(name, word) {
			return slog.String(attr.Key, redacted)
		}
	}
	return attr
}

// base returns the program's logger, or one that discards where Init has not run.
func base() *slog.Logger {
	if l := logger.Load(); l != nil {
		return l
	}
	return slog.New(slog.DiscardHandler)
}

// Set gives the request its own logger, which carries the request's identifier into every line.
func Set(ctx echo.Context, l *slog.Logger) {
	ctx.Set(contextKey, l)
}

// Ctx returns the request's logger, or the program's where the request has none yet.
func Ctx(ctx echo.Context) *slog.Logger {
	if l, ok := ctx.Get(contextKey).(*slog.Logger); ok {
		return l
	}
	return base()
}

// With returns the program's logger with the fields added to every line it writes.
func With(args ...any) *slog.Logger {
	return base().With(args...)
}

// Err returns an error as the field every line carries it in.
func Err(err error) slog.Attr {
	return slog.Any(keyError, err)
}

// Debug writes a line only a developer needs.
func Debug(msg string, args ...any) {
	base().Debug(msg, args...)
}

// Info writes a line on what the program did.
func Info(msg string, args ...any) {
	base().Info(msg, args...)
}

// Warn writes a line on something that went wrong and was handled.
func Warn(msg string, args ...any) {
	base().Warn(msg, args...)
}

// Error writes a line on something that went wrong and was not handled.
func Error(msg string, args ...any) {
	base().Error(msg, args...)
}
