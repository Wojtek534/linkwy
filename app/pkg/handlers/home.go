package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/config"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

const (
	// PathUp is the address that answers whether the program runs; the health command asks it.
	PathUp = "/up"
	// robotsBody tells every crawler to stay out: a library is its user's own, and a server faces the internet.
	robotsBody = "User-agent: *\nDisallow: /\n"
)

// Home serves the addresses that are no page of the app: the program's own, which leads to the library; the
// answer that it runs; and on a server the word to crawlers.
type Home struct {
	config   config.Config
	accounts *services.OperatorAccounts
}

func init() {
	Register(new(Home))
}

// Init takes what the handler needs from the container.
func (h *Home) Init(c *services.Container) error {
	h.config = c.Config
	h.accounts = services.NewOperatorAccounts(c.Database.DB)
	return nil
}

// Routes returns the handler's rows of the route table. The desktop answers no crawler: it listens on its own
// computer alone.
func (h *Home) Routes() []Route {
	routes := []Route{
		{Method: http.MethodGet, Path: "/", Name: routenames.Home, Guard: GuardUser, Handler: h.Library},
		{Method: http.MethodGet, Path: PathUp, Name: routenames.Up, Guard: GuardOpen, Handler: h.Up},
	}
	if h.config.Edition == domain.EditionServer {
		routes[0].Guard = GuardPublic // the local operator can discover setup before a session exists
		routes = append(routes, Route{Method: http.MethodGet, Path: "/robots.txt", Name: routenames.Robots, Guard: GuardOpen, Handler: h.Robots})
	}
	return routes
}

// Library leads from the program's own address to All items, the place the app opens on.
func (h *Home) Library(ctx echo.Context) error {
	if contextx.User(ctx) == nil {
		if localSetup(h.config, ctx.Request()) {
			open, err := h.accounts.SetupOpen(ctx.Request().Context())
			if err != nil {
				return domain.NewDatabaseError(err)
			}
			if open {
				return ctx.Redirect(http.StatusFound, address(ctx, routenames.Setup))
			}
		}
		return domain.NewAuthenticationError("Please sign in to continue.")
	}
	return ctx.Redirect(http.StatusFound, address(ctx, routenames.Library))
}

// Up answers 200 and one word while the program runs, and says nothing else about it.
func (h *Home) Up(ctx echo.Context) error {
	return ctx.String(http.StatusOK, "ok")
}

// Robots answers every crawler that nothing here is to be indexed.
func (h *Home) Robots(ctx echo.Context) error {
	return ctx.String(http.StatusOK, robotsBody)
}
