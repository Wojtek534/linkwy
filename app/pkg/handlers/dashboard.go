package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// Dashboard serves the Dashboard: what is pinned, and what was used and added last. It answers as its frame
// alone until its package fills it.
type Dashboard struct {
	shell *shell
}

func init() {
	Register(new(Dashboard))
}

// Init takes what the handler needs from the container.
func (h *Dashboard) Init(c *services.Container) error {
	h.shell = newShell(c)
	return nil
}

// Routes returns the handler's rows of the route table.
func (h *Dashboard) Routes() []Route {
	return []Route{
		{Method: http.MethodGet, Path: "/dashboard", Name: routenames.Dashboard, Guard: GuardUser, Handler: h.Page},
	}
}

// Page renders the Dashboard.
func (h *Dashboard) Page(ctx echo.Context) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	return h.shell.render(ctx, lib, newEmptyPlace(webcomponents.NewHeading("Dashboard"),
		"Nothing pinned or used yet", "Your pinned links and notes, and what you used and added last, show here."))
}
