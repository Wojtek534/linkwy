package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/page"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

const (
	pageDevScripts  = "pages/dev_scripts"
	pageDevFragment = "pages/dev_fragment"
)

// devCheck is one row of the scripts page: a script's part, by the name its module marks it with.
type devCheck struct {
	Name  string
	Label string
}

// Dev serves the development pages. A release has none of them: the handler gives the route table no row
// unless the build is a developer's own.
type Dev struct {
	renderer    *services.Renderer
	development bool
}

func init() {
	Register(new(Dev))
}

// Init takes what the handler needs from the container.
func (h *Dev) Init(c *services.Container) error {
	h.renderer = c.Renderer
	h.development = c.Development
	return nil
}

// Routes returns the handler's rows of the route table, and none in a release.
func (h *Dev) Routes() []Route {
	if !h.development {
		return nil
	}
	return []Route{
		{Method: http.MethodGet, Path: "/dev/scripts", Name: routenames.DevScripts, Guard: GuardUser, Handler: h.Scripts},
		{Method: http.MethodGet, Path: "/dev/scripts/fragment", Name: routenames.DevScriptsFragment, Guard: GuardUser, Handler: h.Fragment},
	}
}

// Scripts renders the page on which every vendored script is set to work and says whether it did.
func (h *Dev) Scripts(ctx echo.Context) error {
	p := page.New(ctx)
	p.Layout = page.LayoutDev
	p.Name = pageDevScripts
	p.Title = "Scripts"
	p.Data = map[string]any{
		"FragmentRoute": routenames.DevScriptsFragment,
		"Checks": []devCheck{
			{Name: "module", Label: "A module of the app, and the module it imports"},
			{Name: "policy", Label: "The content policy refused nothing"},
			{Name: "alpine", Label: "Alpine, in its build for a strict policy"},
			{Name: "persist", Label: "Alpine's persist plugin"},
			{Name: "sort", Label: "Alpine's sort plugin"},
			{Name: "focus", Label: "Alpine's focus plugin"},
			{Name: "collapse", Label: "Alpine's collapse plugin"},
			{Name: "anchor", Label: "Alpine's anchor plugin"},
			{Name: "intersect", Label: "Alpine's intersect plugin"},
			{Name: "htmx", Label: "htmx fetched a part of the page"},
			{Name: "htmx-config", Label: "htmx evaluates nothing and writes no style"},
		},
	}
	if err := h.renderer.RenderPage(ctx, p); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}

// Fragment renders the part the scripts page fetches with htmx.
func (h *Dev) Fragment(ctx echo.Context) error {
	p := page.New(ctx)
	p.Layout = page.LayoutDev
	p.Name = pageDevFragment
	p.Title = "Fetched by htmx"
	if err := h.renderer.RenderPage(ctx, p); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}
