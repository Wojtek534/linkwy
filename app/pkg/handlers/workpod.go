package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

const titleWorkpods = "All workpods"

// Workpod serves All workpods and a workpod's own page. Each answers as its frame alone until its package
// fills it.
type Workpod struct {
	shell *shell
}

func init() {
	Register(new(Workpod))
}

// Init takes what the handler needs from the container.
func (h *Workpod) Init(c *services.Container) error {
	h.shell = newShell(c)
	return nil
}

// Routes returns the handler's rows of the route table.
func (h *Workpod) Routes() []Route {
	return []Route{
		{Method: http.MethodGet, Path: "/workpod", Name: routenames.Workpods, Guard: GuardUser, Handler: h.List},
		{Method: http.MethodGet, Path: "/workpod/:" + paramUUID, Name: routenames.Workpod, Guard: GuardUser, Handler: h.Page},
	}
}

// List renders All workpods.
func (h *Workpod) List(ctx echo.Context) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	return h.shell.render(ctx, lib, newEmptyPlace(webcomponents.NewHeading(titleWorkpods),
		"No workpods yet", "A workpod is an ordered list of links and notes for one piece of work."))
}

// Page renders one workpod's page under its trail: 404 where the user has no such workpod.
func (h *Workpod) Page(ctx echo.Context) error {
	id, err := objectUUID(ctx, "workpod")
	if err != nil {
		return err
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	workpod, err := h.shell.places.GetWorkpodByUUID(ctx.Request().Context(), contextx.User(ctx).ID, id)
	if ent.IsNotFound(err) {
		return domain.NewNotFoundError("workpod")
	}
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	name := named(workpod.Name, untitledWorkpod)
	trail := webcomponents.NewTrail().Add(titleWorkpods, address(ctx, routenames.Workpods)).Add(name, address(ctx, routenames.Workpod, workpod.UUID))
	heading := webcomponents.NewHeading(name).WithIcon(iconWorkpod, string(workpod.Color)).WithTrail(trail)
	return h.shell.render(ctx, lib, newEmptyPlace(heading,
		"No items in this workpod yet", "Links, notes and headers you add show here, in your order."))
}
