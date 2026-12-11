package handlers

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/middleware"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

// NewRouter builds the program's router: every request's middleware in its order, then the route table of the
// registered handlers and of extra, each route in the group of its guard. It fails — and the program does not
// start — on a route that names no guard, has no name or stands twice.
func NewRouter(c *services.Container, extra ...Route) (*echo.Echo, error) {
	routes, err := routeTable(c, extra)
	if err != nil {
		return nil, err
	}
	extractor, err := senderAddress(c)
	if err != nil {
		return nil, err
	}
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.IPExtractor = extractor
	e.HTTPErrorHandler = errorHandler(c)

	// Before the route is found, so that a refusal, a redirect and an unknown address pass through them too.
	e.Pre(middleware.Recover(), middleware.Request(), middleware.SecurityHeaders(c.Config.Edition))
	if c.Config.Edition == domain.EditionDesktop {
		e.Pre(middleware.HostCheck(c.Config.Port()))
	}
	e.Pre(echomw.RemoveTrailingSlashWithConfig(echomw.TrailingSlashConfig{RedirectCode: http.StatusPermanentRedirect}))
	bodies := map[string]middleware.BodyKind{}
	for _, route := range routes {
		switch {
		case route.Upload:
			bodies[route.Method+" "+route.Path] = middleware.BodyFile
		case route.Stylesheet:
			bodies[route.Method+" "+route.Path] = middleware.BodyStylesheet
		case route.Import:
			bodies[route.Method+" "+route.Path] = middleware.BodyImport
		}
	}
	limits := middleware.BodyLimits{File: c.Config.Upload.AppearanceBytes(), Import: c.Config.Upload.ImportBytes()}
	e.Use(middleware.RateLimit(), middleware.BodyLimit(limits, func(method, path string) middleware.BodyKind { return bodies[method+" "+path] }))

	// Each route is given the chain of its guard. A route that takes a cookie reads the session's user and is
	// checked for forgery; the API's takes a key alone, and an open one nothing at all. An address in no row has
	// no chain and no handler: the router answers it as not found.
	store := middleware.NewSessionStore(c.ORM, c.Config.Edition)
	user := middleware.LoadUser(c.Config.Edition, c.ORM, store, c.LocalUser)
	csrf := middleware.CSRF(c.Config.Edition)
	chains := map[Guard][]echo.MiddlewareFunc{
		GuardPublic: {user, csrf},
		GuardOpen:   {},
		GuardUser:   {user, csrf, middleware.RequireUser()},
		GuardAdmin:  {user, csrf, middleware.RequireAdmin(), store.RequireFresh()},
		GuardAPIKey: {middleware.RequireAPIKey(c.ORM)},
	}
	for _, route := range routes {
		e.Add(route.Method, route.Path, route.Handler, chains[route.Guard]...).Name = route.Name
	}
	c.Routes.Use(e.Reverse) // from here a template's `route` knows every address
	return e, nil
}

// senderAddress returns how a request's sender is found. The sender is who the connection comes from, never a
// header's word — unless the connection comes from a proxy the host names in http.trusted_proxies: then it is
// the nearest address in X-Forwarded-For that is no named proxy. Loopback, link-local and private addresses
// are believed only when named, so a neighbour on the same network cannot speak for another.
func senderAddress(c *services.Container) (echo.IPExtractor, error) {
	proxies, err := c.Config.Proxies()
	if err != nil || len(proxies) == 0 {
		return echo.ExtractIPDirect(), err
	}
	options := []echo.TrustOption{echo.TrustLoopback(false), echo.TrustLinkLocal(false), echo.TrustPrivateNet(false)}
	for _, prefix := range proxies {
		options = append(options, echo.TrustIPRange(&net.IPNet{IP: prefix.Addr().AsSlice(), Mask: net.CIDRMask(prefix.Bits(), prefix.Addr().BitLen())}))
	}
	return echo.ExtractIPFromXFFHeader(options...), nil
}

// routeTable returns every route of the registered handlers and of extra, and fails on a row the router must
// not serve.
func routeTable(c *services.Container, extra []Route) ([]Route, error) {
	var routes []Route
	for _, makeHandler := range registered {
		h := makeHandler()
		if err := h.Init(c); err != nil {
			return nil, fmt.Errorf("starting the handler %T: %w", h, err)
		}
		routes = append(routes, h.Routes()...)
	}
	routes = append(routes, extra...)
	names, places := map[string]bool{}, map[string]bool{}
	for _, route := range routes {
		place := route.Method + " " + route.Path
		switch {
		case !route.Guard.IsValid():
			return nil, fmt.Errorf("the route %s names no guard: it is refused", place)
		case route.Name == "" || route.Handler == nil || route.Method == "" || route.Path == "":
			return nil, fmt.Errorf("the route %s is not whole: it needs a method, a path, a name and a handler", place)
		case strings.HasPrefix(route.Path, "/api/v1/") && route.Guard != GuardAPIKey && (route.Method != http.MethodGet || route.Path != "/api/v1/info" || route.Guard != GuardOpen):
			return nil, fmt.Errorf("the API route %s must require an API key", place)
		case route.Upload && (route.Method != http.MethodPost || route.Guard == GuardPublic || route.Guard == GuardOpen):
			return nil, fmt.Errorf("the route %s takes a file: it must be a POST behind a guard that names its user", place)
		case route.Stylesheet && (route.Method != http.MethodPost || route.Guard == GuardPublic || route.Guard == GuardOpen):
			return nil, fmt.Errorf("the route %s takes a stylesheet: it must be a POST behind a guard that names its user", place)
		case route.Import && (route.Method != http.MethodPost || route.Guard == GuardPublic || route.Guard == GuardOpen):
			return nil, fmt.Errorf("the route %s takes an import: it must be a POST behind a guard that names its user", place)
		case route.sizes() > 1:
			return nil, fmt.Errorf("the route %s names more than one of a file, a stylesheet and an import: a route has one size", place)
		case names[route.Name]:
			return nil, fmt.Errorf("the route name %q stands twice", route.Name)
		case places[place]:
			return nil, fmt.Errorf("the route %s stands twice", place)
		}
		names[route.Name], places[place] = true, true
	}
	if len(routes) == 0 {
		return nil, errors.New("the route table is empty")
	}
	return routes, nil
}
