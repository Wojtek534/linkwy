package handlers

import (
	"net/http"
	"slices"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

func orderSelection(ctx echo.Context, current []uuid.UUID) ([]uuid.UUID, error) {
	if move := ctx.QueryParam("move"); move != "" {
		id, err := uuid.Parse(ctx.QueryParam("id"))
		if err != nil {
			return nil, domain.NewNotFoundError("item")
		}
		i := slices.Index(current, id)
		if i < 0 {
			return nil, domain.NewNotFoundError("item")
		}
		j := i
		switch move {
		case "up":
			j--
		case "down":
			j++
		default:
			return nil, domain.NewValidationError("Choose Move up or Move down.")
		}
		if j >= 0 && j < len(current) {
			current[i], current[j] = current[j], current[i]
		}
		return current, nil
	}
	values, err := ctx.FormParams()
	if err != nil {
		return nil, domain.NewValidationError("The order could not be read.")
	}
	var ids []uuid.UUID
	for _, value := range values["order"] {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, domain.NewNotFoundError("item")
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// Order saves the user's complete workspace order or one keyboard move.
func (h *Workspace) Order(ctx echo.Context) error {
	boards, err := h.shell.places.ListWorkspaces(ctx.Request().Context(), contextx.User(ctx).ID)
	if err != nil {
		return workpodError(err)
	}
	var current []uuid.UUID
	for _, board := range boards {
		current = append(current, board.UUID)
	}
	ids, err := orderSelection(ctx, current)
	if err != nil {
		return err
	}
	if err := h.workspaces.OrderWorkspaces(ctx.Request().Context(), contextx.User(ctx).ID, ids); err != nil {
		return workpodError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.WorkspaceNew))
}

// OrderCards saves the board's complete card order or one keyboard move.
func (h *Workspace) OrderCards(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	cards, err := h.workspaces.ListCards(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID)
	if err != nil {
		return workpodError(err)
	}
	var current []uuid.UUID
	for _, card := range cards {
		current = append(current, card.Edges.Workpod.UUID)
	}
	ids, err := orderSelection(ctx, current)
	if err != nil {
		return err
	}
	if err := h.workspaces.OrderCards(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, ids); err != nil {
		return workpodError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Workspace, record.UUID)+"?arrange=1")
}

// RemoveCard keeps the workpod and removes only its membership of the addressed board.
func (h *Workspace) RemoveCard(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(ctx.Param("workpod"))
	if err != nil {
		return domain.NewNotFoundError("workpod")
	}
	if err := h.workspaces.RemoveCard(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, id); err != nil {
		return workpodError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Workspace, record.UUID))
}

// Delete confirms the named workspace before moving it to the Trash, preserving its workpods.
func (h *Workspace) Delete(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	if ctx.FormValue(fieldConfirmed) == confirmedYes {
		if err := h.workspaces.MarkWorkspaceDeleted(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID); err != nil {
			return workpodError(err)
		}
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Workpods)+"?deleted="+string(domain.TrashKindWorkspace)+"."+record.UUID.String())
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	asked := webcomponents.NewForm(address(ctx, routenames.WorkspaceDelete, record.UUID), contextx.CSRFToken(ctx), "Delete workspace").WithHidden(fieldConfirmed, confirmedYes).AsDanger().WithCancel("Keep it", address(ctx, routenames.Workspace, record.UUID))
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading("Delete workspace"), Body: []webcomponents.Part{{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage("Delete “"+named(record.Name, untitledWorkspace)+"”?", "Its workpods stay in All workpods.").WithVariant(webcomponents.MessageWarning)}, {Kind: webcomponents.KindForm, Component: asked}}})
}
