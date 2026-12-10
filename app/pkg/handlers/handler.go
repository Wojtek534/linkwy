// Package handlers holds the program's routes: one type for each group of them, the one table they all stand
// in, the router built from that table, and the error handler every failed request ends in.
package handlers

import (
	"slices"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/services"
)

// Guard says who may call a route. A route's zero value names no guard, and the router refuses to be built
// with such a route in it: nobody chose who may call it.
type Guard string

// The guards a route can stand behind.
const (
	// GuardPublic lets anyone in. A public route is the listed exception.
	GuardPublic Guard = "public"
	// GuardOpen lets anyone in and takes no cookie and sets none: a file of the program itself and its two
	// public texts, whose answers a cache may keep and hand to the next visitor.
	GuardOpen Guard = "open"
	// GuardUser lets in whoever is signed in; on the desktop that is the local user.
	GuardUser Guard = "user"
	// GuardAdmin lets in an administrator.
	GuardAdmin Guard = "admin"
	// GuardAPIKey lets in a request that carries a valid API key, and takes no cookie.
	GuardAPIKey Guard = "api_key"
)

// Guards lists every Guard.
var Guards = []Guard{
	GuardPublic,
	GuardOpen,
	GuardUser,
	GuardAdmin,
	GuardAPIKey,
}

// IsValid reports whether g is one of the Guards.
func (g Guard) IsValid() bool {
	return slices.Contains(Guards, g)
}

// Route is one row of the route table: a method and a path, the name it is asked for by, the guard it stands
// behind and the function that answers it.
type Route struct {
	Method  string
	Path    string
	Name    string
	Guard   Guard
	Handler echo.HandlerFunc
	// Upload says the route takes a file — a theme's or an icon pack's archive — so its body may hold a
	// file's size where every other route's holds a form's.
	Upload bool
	// Stylesheet says the route saves a stylesheet — a theme's or a snippet's, from its editor — so its body
	// may hold the largest one as a browser sends it, and no more: far less than a file's.
	Stylesheet bool
	// Import says the route takes a file to import — a bookmarks file, a CSV, a Linkwy archive — so its body
	// may hold the import's size, which the settings give, and has ten minutes to arrive where every other
	// route's has the server's own time.
	Import bool
}

// sizes returns how many of the three sizes a route's row names: a route has one, or a form's.
func (r Route) sizes() int {
	named := 0
	for _, is := range []bool{r.Upload, r.Stylesheet, r.Import} {
		if is {
			named++
		}
	}
	return named
}

// Handler is a group of routes that belong together.
type Handler interface {
	// Init takes what the handler needs from the container.
	Init(c *services.Container) error
	// Routes returns the handler's rows of the route table.
	Routes() []Route
}

// Each router owns its handlers and the container they read and write.
var registered []func() Handler

// Register records the handler type. A second router must never rebind the first router's stores.
func Register[T any, P interface {
	*T
	Handler
}](_ P) {
	registered = append(registered, func() Handler { return P(new(T)) })
}
