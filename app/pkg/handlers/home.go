package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/page"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

const pageHome = "pages/home"

// PathUp is the address that answers whether the program runs; the health command asks it.
const PathUp = "/up"

// Home serves what the bare program has: its first page, and the answer that it runs.
type Home struct {
	renderer *services.Renderer
	edition  domain.Edition
	version  string
}

func init() {
	Register(new(Home))
}

// Init takes what the handler needs from the container.
func (h *Home) Init(c *services.Container) error {
	h.renderer = c.Renderer
	h.edition = c.Config.Edition
	h.version = c.Version
	return nil
}

// Routes returns the handler's rows of the route table.
func (h *Home) Routes() []Route {
	return []Route{
		{Method: http.MethodGet, Path: "/", Name: routenames.Home, Guard: GuardUser, Handler: h.Page},
		{Method: http.MethodGet, Path: PathUp, Name: routenames.Up, Guard: GuardPublic, Handler: h.Up},
	}
}

// Page renders the program's first page, which says that it runs, in which edition and at which version.
func (h *Home) Page(ctx echo.Context) error {
	p := page.New(ctx)
	p.Name = pageHome
	p.Title = "Linkwy is running"
	p.Data = map[string]string{"Edition": string(h.edition), "Version": h.version}
	if err := h.renderer.RenderPage(ctx, p); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}

// Up answers 200 and one word while the program runs, and says nothing else about it.
func (h *Home) Up(ctx echo.Context) error {
	return ctx.String(http.StatusOK, "ok")
}
