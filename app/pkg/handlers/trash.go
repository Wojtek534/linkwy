package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// Trash serves deleted records, their restoration and confirmed permanent removal.
type Trash struct {
	shell *shell
	trash adapter.TrashRepository
}

func init() { Register(new(Trash)) }

// Init takes the owned Trash store and page shell.
func (h *Trash) Init(c *services.Container) error {
	h.shell, h.trash = newShell(c), c.Repository.TrashRepository
	return nil
}

// Routes returns the Trash view and authenticated lifecycle actions.
func (h *Trash) Routes() []Route {
	return []Route{
		{Method: http.MethodGet, Path: "/library/trash", Name: routenames.LibraryTrash, Guard: GuardUser, Handler: h.List},
		{Method: http.MethodPost, Path: "/trash/:kind/:" + paramUUID + "/restore", Name: routenames.TrashRestore, Guard: GuardUser, Handler: h.Restore},
		{Method: http.MethodGet, Path: "/trash/:kind/:" + paramUUID + "/delete", Name: routenames.TrashDelete + ".view", Guard: GuardUser, Handler: h.Delete},
		{Method: http.MethodPost, Path: "/trash/:kind/:" + paramUUID + "/delete", Name: routenames.TrashDelete, Guard: GuardUser, Handler: h.Delete},
		{Method: http.MethodGet, Path: "/trash/empty", Name: routenames.TrashEmpty + ".view", Guard: GuardUser, Handler: h.Empty},
		{Method: http.MethodPost, Path: "/trash/empty", Name: routenames.TrashEmpty, Guard: GuardUser, Handler: h.Empty},
	}
}

// List renders the requested deletion-ordered page with retained and expiry dates.
func (h *Trash) List(ctx echo.Context) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	page, _ := strconv.Atoi(ctx.QueryParam("page"))
	page = max(1, page)
	result, err := h.trash.ListTrash(ctx.Request().Context(), contextx.User(ctx).ID, page)
	if err != nil {
		return workpodError(err)
	}
	page = result.Page
	table := webcomponents.NewTable("Trash").AddColumn("Kind").AddColumn("Name").AddColumn("Deleted").AddColumn("Goes forever").AddActions("Actions").WithEmpty(webcomponents.NewEmptyState("The Trash is empty", "Deleted items wait here for 30 days before they go for good."))
	for _, item := range result.Items {
		menu := webcomponents.NewMenu(contextx.CSRFToken(ctx)).AddAction("Restore", withBack(address(ctx, routenames.TrashRestore, string(item.Kind), item.UUID), cleanPlace(ctx)), "refresh").AddLink("Delete forever", withBack(address(ctx, routenames.TrashDelete, string(item.Kind), item.UUID), cleanPlace(ctx)), "trash")
		table.AddRow(webcomponents.TextCell(string(item.Kind)), webcomponents.TextCell(item.Name), webcomponents.MutedCell(item.DeletedAt.Format(dateLayout)), webcomponents.MutedCell(item.DeletedAt.AddDate(0, 0, 30).Format(dateLayout)), webcomponents.PartCell(webcomponents.KindDropdown, webcomponents.NewDropdown(webcomponents.NewButton("Actions of "+item.Name).AsSquare("ellipsis-horizontal"), menu)))
	}
	heading := webcomponents.NewHeading("Trash").WithCount(nounCount(result.Total, "item"))
	if result.Total > 0 {
		heading.AddAction(webcomponents.KindLink, webcomponents.NewLink("Empty the Trash", withBack(address(ctx, routenames.TrashEmpty), cleanPlace(ctx))).AsButton())
	}
	view := placeView{Heading: heading, Body: []webcomponents.Part{{Kind: webcomponents.KindTable, Component: table}}}
	if result.Total > domain.DocumentPageSize {
		from := (page-1)*domain.DocumentPageSize + 1
		pagination := webcomponents.NewPagination(min(from, result.Total), min(from+len(result.Items)-1, result.Total), result.Total)
		if page > 1 {
			pagination.WithPrevious(address(ctx, routenames.LibraryTrash) + "?page=" + strconv.Itoa(page-1))
		}
		if (page-1)*domain.DocumentPageSize+len(result.Items) < result.Total {
			pagination.WithNext(address(ctx, routenames.LibraryTrash) + "?page=" + strconv.Itoa(page+1))
		}
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindPagination, Component: pagination})
	}
	return h.shell.render(ctx, lib, view)
}

// Restore conditionally restores an owned deleted object and returns to its origin.
func (h *Trash) Restore(ctx echo.Context) error {
	id, err := objectUUID(ctx, "deleted object")
	if err != nil {
		return err
	}
	item, err := h.trash.GetDeleted(ctx.Request().Context(), contextx.User(ctx).ID, domain.TrashKind(ctx.Param("kind")), id)
	if err != nil {
		return workpodError(err)
	}
	if err := h.trash.Restore(ctx.Request().Context(), contextx.User(ctx).ID, item.Kind, id); err != nil {
		if errors.Is(err, domain.ErrLinkExists) {
			return domain.NewValidationError("A live link already has this address. The original remains in the Trash.")
		}
		return workpodError(err)
	}
	return showResult(ctx, backOf(ctx), "Restored "+string(item.Kind)+" “"+item.Name+"”")
}

// Delete confirms the owned deleted object's name before removing it permanently.
func (h *Trash) Delete(ctx echo.Context) error {
	id, err := objectUUID(ctx, "deleted object")
	if err != nil {
		return err
	}
	kind := domain.TrashKind(ctx.Param("kind"))
	item, err := h.trash.GetDeleted(ctx.Request().Context(), contextx.User(ctx).ID, kind, id)
	if err != nil {
		return workpodError(err)
	}
	if confirmed(ctx) {
		if err := h.trash.DeleteForever(ctx.Request().Context(), contextx.User(ctx).ID, kind, id); err != nil {
			return workpodError(err)
		}
		return showResult(ctx, returnTo(ctx, address(ctx, routenames.LibraryTrash)), "Deleted “"+item.Name+"” forever")
	}
	return h.confirm(ctx, "Delete forever", "Delete “"+item.Name+"” forever?", "It cannot be restored after this.", address(ctx, routenames.TrashDelete, string(kind), id))
}

// Empty confirms the current user's Trash count before permanently removing it.
func (h *Trash) Empty(ctx echo.Context) error {
	result, err := h.trash.ListTrash(ctx.Request().Context(), contextx.User(ctx).ID, 1)
	if err != nil {
		return workpodError(err)
	}
	if confirmed(ctx) {
		if err := h.trash.EmptyTrash(ctx.Request().Context(), contextx.User(ctx).ID); err != nil {
			return workpodError(err)
		}
		return showResult(ctx, address(ctx, routenames.LibraryTrash), "Deleted "+nounCount(result.Total, "item")+" forever")
	}
	return h.confirm(ctx, "Empty the Trash", "Delete "+nounCount(result.Total, "item")+" forever?", "Nothing emptied from the Trash can be restored.", address(ctx, routenames.TrashEmpty))
}

func (h *Trash) confirm(ctx echo.Context, title, question, explanation, action string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	asked := webcomponents.NewForm(carry(ctx, action), contextx.CSRFToken(ctx), title).WithHidden(fieldConfirmed, confirmedYes).AsDanger().WithCancel("Keep it", returnTo(ctx, address(ctx, routenames.LibraryTrash)))
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading(title), Body: []webcomponents.Part{{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage(question, explanation).WithVariant(webcomponents.MessageWarning)}, {Kind: webcomponents.KindForm, Component: asked}}})
}

// trashedPage distinguishes an owned, recoverable document from a missing one.
func (s *shell) trashedPage(ctx echo.Context, kind domain.TrashKind, missing error) error {
	id, err := objectUUID(ctx, string(kind))
	if err != nil {
		return missing
	}
	item, err := s.trash.GetDeleted(ctx.Request().Context(), contextx.User(ctx).ID, kind, id)
	if err != nil {
		return missing
	}
	lib, err := s.load(ctx)
	if err != nil {
		return err
	}
	message := webcomponents.NewMessage("In the Trash", "This "+string(kind)+" stays in the Trash until "+item.DeletedAt.AddDate(0, 0, 30).Format(dateLayout)+".").WithLink("Open Trash", address(ctx, routenames.LibraryTrash))
	restore := webcomponents.NewForm(withBack(address(ctx, routenames.TrashRestore, string(kind), id), cleanPlace(ctx)), contextx.CSRFToken(ctx), "Restore")
	return s.render(ctx, lib, placeView{Heading: webcomponents.NewHeading(item.Name), Body: []webcomponents.Part{{Kind: webcomponents.KindMessage, Component: message}, {Kind: webcomponents.KindForm, Component: restore}}})
}
