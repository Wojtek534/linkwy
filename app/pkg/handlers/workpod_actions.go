package handlers

import (
	"net/http"
	"slices"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// Order takes a complete line permutation, or one keyboard move, with line UUIDs rather than document UUIDs.
func (h *Workpod) Order(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	lines, err := h.workpods.ListLines(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID)
	if err != nil {
		return workpodError(err)
	}
	var ids []uuid.UUID
	if move := ctx.QueryParam("move"); move != "" {
		id, err := uuid.Parse(ctx.QueryParam("id"))
		if err != nil {
			return domain.NewNotFoundError("line")
		}
		for _, line := range lines {
			ids = append(ids, line.UUID)
		}
		i := slices.Index(ids, id)
		if i < 0 {
			return domain.NewNotFoundError("line")
		}
		j := i
		switch move {
		case "up":
			j--
		case "down":
			j++
		default:
			return domain.NewValidationError("Choose Move up or Move down.")
		}
		if j >= 0 && j < len(ids) {
			ids[i], ids[j] = ids[j], ids[i]
		}
	} else {
		values, err := ctx.FormParams()
		if err != nil {
			return domain.NewValidationError("The order could not be read.")
		}
		for _, value := range values["order"] {
			id, err := uuid.Parse(value)
			if err != nil {
				return domain.NewNotFoundError("line")
			}
			ids = append(ids, id)
		}
	}
	if err := h.workpods.OrderLines(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, ids); err != nil {
		return workpodError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Workpod, record.UUID))
}

// Delete confirms a workpod by name before moving it to the Trash.
func (h *Workpod) Delete(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	if ctx.FormValue(fieldConfirmed) == confirmedYes {
		if err := h.workpods.MarkWorkpodDeleted(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID); err != nil {
			return workpodError(err)
		}
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Workpods)+"?deleted="+string(domain.TrashKindWorkpod)+"."+record.UUID.String())
	}
	return h.confirmRemoval(ctx, "Delete workpod", "Delete “"+record.Name+"”?", "Its links and notes stay in your library.", address(ctx, routenames.WorkpodDelete, record.UUID), address(ctx, routenames.Workpod, record.UUID))
}

// RemoveLine confirms permanent header removal, or removes only a link's or note's membership.
func (h *Workpod) RemoveLine(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(ctx.Param("line"))
	if err != nil {
		return domain.NewNotFoundError("line")
	}
	lines, err := h.workpods.ListLines(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID)
	if err != nil {
		return workpodError(err)
	}
	var line *ent.DocumentToWorkpod
	for _, candidate := range lines {
		if candidate.UUID == id {
			line = candidate
			break
		}
	}
	if line == nil {
		return domain.NewNotFoundError("line")
	}
	if line.Edges.Document.DocumentType == domain.DocumentTypeHeader && ctx.FormValue(fieldConfirmed) != confirmedYes {
		return h.confirmRemoval(ctx, "Remove header", "Remove “"+line.Edges.Document.Title+"”?", "This header is deleted permanently.", address(ctx, routenames.WorkpodLineRemove, record.UUID, id), address(ctx, routenames.Workpod, record.UUID))
	}
	if err := h.workpods.RemoveLine(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, id); err != nil {
		return workpodError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Workpod, record.UUID))
}

func (h *Workpod) confirmRemoval(ctx echo.Context, title, question, explanation, action, back string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	asked := webcomponents.NewForm(action, contextx.CSRFToken(ctx), title).WithHidden(fieldConfirmed, confirmedYes).AsDanger().WithCancel("Keep it", back)
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading(title), Body: []webcomponents.Part{
		{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage(question, explanation).WithVariant(webcomponents.MessageWarning)},
		{Kind: webcomponents.KindForm, Component: asked},
	}})
}

// Tags renders the workpod's tag picker.
func (h *Workpod) Tags(ctx echo.Context) error { return h.workpodTags(ctx, false) }

// SaveTags saves the owned tags selected for an owned workpod.
func (h *Workpod) SaveTags(ctx echo.Context) error { return h.workpodTags(ctx, true) }

func (h *Workpod) workpodTags(ctx echo.Context, save bool) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	if save {
		ids, err := catalogIDs(ctx, "tag")
		if err != nil {
			return err
		}
		if err := h.workpods.SetWorkpodTags(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, ids); err != nil {
			return workpodError(err)
		}
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Workpod, record.UUID))
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	records, err := h.workpods.ListWorkpods(ctx.Request().Context(), contextx.User(ctx).ID)
	if err != nil {
		return workpodError(err)
	}
	checked := map[int]bool{}
	for _, item := range records {
		if item.ID == record.ID {
			for _, link := range item.Edges.TagLinks {
				checked[link.TagID] = true
			}
		}
	}
	picker := webcomponents.NewPicker("workpod-tags", "Tags on "+record.Name, address(ctx, routenames.WorkpodTagsSave, record.UUID), "tag", contextx.CSRFToken(ctx))
	for _, tag := range lib.tags {
		picker.Add(tag.UUID.String(), tag.Name, string(tag.Color), 0, checked[tag.ID])
	}
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading("Tags on " + record.Name), Body: []webcomponents.Part{{Kind: webcomponents.KindPicker, Component: picker}}})
}
