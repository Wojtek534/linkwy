package handlers

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// Pin handles authenticated pin and unpin actions on live owned targets.
type Pin struct {
	shell *shell
	pins  adapter.PinRepository
}

func init() { Register(new(Pin)) }

// Init takes the pin store and shell from the container.
func (h *Pin) Init(c *services.Container) error {
	h.shell, h.pins = newShell(c), c.Repository.PinRepository
	return nil
}

// Routes returns object-bearing pin actions protected by the user guard.
func (h *Pin) Routes() []Route {
	return []Route{
		{Method: http.MethodPost, Path: "/pin/order", Name: routenames.PinOrder, Guard: GuardUser, Handler: h.Order},
		{Method: http.MethodPost, Path: "/pin/:kind/:" + paramUUID, Name: routenames.Pin, Guard: GuardUser, Handler: h.Add},
		{Method: http.MethodPost, Path: "/pin/:kind/:" + paramUUID + "/remove", Name: routenames.PinRemove, Guard: GuardUser, Handler: h.Remove},
	}
}

// Add pins the owned target once and returns to the originating page.
func (h *Pin) Add(ctx echo.Context) error { return h.change(ctx, false) }

// Remove unpins the owned target, safely accepting a second press.
func (h *Pin) Remove(ctx echo.Context) error { return h.change(ctx, true) }

func (h *Pin) change(ctx echo.Context, remove bool) error {
	id, err := objectUUID(ctx, "pin target")
	if err != nil {
		return err
	}
	kind := domain.PinType(ctx.Param("kind"))
	if remove {
		err = h.pins.Unpin(ctx.Request().Context(), contextx.User(ctx).ID, kind, id)
	} else {
		err = h.pins.Pin(ctx.Request().Context(), contextx.User(ctx).ID, kind, id)
	}
	if err != nil {
		return workpodError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, backOf(ctx))
}

func pinAddress(ctx echo.Context, kind domain.PinType, id uuid.UUID, pinned bool) string {
	route := routenames.Pin
	if pinned {
		route = routenames.PinRemove
	}
	return withBack(address(ctx, route, string(kind), id), ctx.Request().URL.RequestURI())
}

func (s *shell) addPanePin(ctx echo.Context, pane *webcomponents.Pane, kind domain.PinType, id uuid.UUID) error {
	pinned, err := s.pins.IsPinned(ctx.Request().Context(), contextx.User(ctx).ID, kind, id)
	if err != nil {
		return workpodError(err)
	}
	route := routenames.Pin
	if pinned {
		route = routenames.PinRemove
	}
	pane.WithPin(withBack(address(ctx, route, string(kind), id), backOf(ctx)), pinned)
	return nil
}

func pinObjectAddress(ctx echo.Context, kind domain.PinType, id uuid.UUID) string {
	route := map[domain.PinType]string{domain.PinTypeLink: routenames.Link, domain.PinTypeNote: routenames.Note, domain.PinTypeCatalog: routenames.LibraryCatalog, domain.PinTypeWorkspace: routenames.Workspace, domain.PinTypeWorkpod: routenames.Workpod}[kind]
	return address(ctx, route, id)
}

func pinGroupLabel(kind domain.PinType) string {
	return map[domain.PinType]string{domain.PinTypeLink: "Pinned links", domain.PinTypeNote: "Pinned notes", domain.PinTypeCatalog: "Pinned catalogs", domain.PinTypeWorkspace: "Pinned workspaces", domain.PinTypeWorkpod: "Pinned workpods"}[kind]
}

const requestPins = "linkwy.request-pins"

func pinState(ctx echo.Context, kind domain.PinType, id uuid.UUID) bool {
	states, ok := ctx.Get(requestPins).(map[domain.PinType]map[uuid.UUID]bool)
	return ok && states[kind][id]
}

func addPinMenu(ctx echo.Context, menu *webcomponents.Menu, kind domain.PinType, id uuid.UUID) {
	pinned := pinState(ctx, kind, id)
	label, icon := "Pin", "pin"
	if pinned {
		label, icon = "Unpin", "pin-slash"
	}
	menu.AddAction(label, pinAddress(ctx, kind, id, pinned), icon)
}

func markRowPin(row *webcomponents.Row, pinned bool) *webcomponents.Row {
	row.Pinned = pinned
	return row
}

// Order accepts a permutation of the visible pins for this account.
func (h *Pin) Order(ctx echo.Context) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	current := make([]uuid.UUID, 0, len(lib.pinned))
	for _, object := range lib.pinned {
		current = append(current, object.PinUUID)
	}
	ids, err := orderSelection(ctx, current)
	if err != nil {
		return err
	}
	remaining := make(map[uuid.UUID]bool, len(current))
	for _, id := range current {
		remaining[id] = true
	}
	for _, id := range ids {
		if !remaining[id] {
			return domain.NewNotFoundError("pin")
		}
		delete(remaining, id)
	}
	if len(remaining) != 0 {
		return domain.NewValidationError("Order every visible pin.")
	}
	if err = h.pins.OrderSidebarPins(ctx.Request().Context(), contextx.User(ctx).ID, ids); err != nil {
		return workpodError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, returnTo(ctx, address(ctx, routenames.Dashboard)))
}
