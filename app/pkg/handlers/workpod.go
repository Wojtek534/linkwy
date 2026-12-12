package handlers

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

const titleWorkpods = "All workpods"

// Workpod serves ordered workpods, their forms, headers and membership pickers.
type Workpod struct {
	shell    *shell
	workpods adapter.WorkpodRepository
}

func init() { Register(new(Workpod)) }

// Init takes the owned workpod store and shell from the container.
func (h *Workpod) Init(c *services.Container) error {
	h.shell, h.workpods = newShell(c), c.Repository.WorkpodRepository
	return nil
}

// Routes returns the workpod routes, each requiring an authenticated user.
func (h *Workpod) Routes() []Route {
	one := "/workpod/:" + paramUUID
	return []Route{
		{Method: http.MethodGet, Path: "/workpod/new", Name: routenames.WorkpodNew, Guard: GuardUser, Handler: h.New},
		{Method: http.MethodPost, Path: "/workpod", Name: routenames.WorkpodCreate, Guard: GuardUser, Handler: h.Create},
		{Method: http.MethodGet, Path: "/workpod", Name: routenames.Workpods, Guard: GuardUser, Handler: h.List},
		{Method: http.MethodGet, Path: one, Name: routenames.Workpod, Guard: GuardUser, Handler: h.Page},
		{Method: http.MethodGet, Path: one + "/edit", Name: routenames.WorkpodEdit, Guard: GuardUser, Handler: h.Edit},
		{Method: http.MethodPost, Path: one, Name: routenames.WorkpodUpdate, Guard: GuardUser, Handler: h.Update},
		{Method: http.MethodGet, Path: one + "/header/new", Name: routenames.WorkpodHeaderNew, Guard: GuardUser, Handler: h.NewHeader},
		{Method: http.MethodPost, Path: one + "/header", Name: routenames.WorkpodHeaderCreate, Guard: GuardUser, Handler: h.CreateHeader},
		{Method: http.MethodGet, Path: one + "/header/:header/edit", Name: routenames.WorkpodHeaderEdit, Guard: GuardUser, Handler: h.EditHeader},
		{Method: http.MethodPost, Path: one + "/header/:header", Name: routenames.WorkpodHeaderUpdate, Guard: GuardUser, Handler: h.UpdateHeader},
		{Method: http.MethodPost, Path: one + "/order", Name: routenames.WorkpodOrder, Guard: GuardUser, Handler: h.Order},
		{Method: http.MethodGet, Path: one + "/line/:line/remove", Name: routenames.WorkpodLineRemove + ".view", Guard: GuardUser, Handler: h.RemoveLine},
		{Method: http.MethodPost, Path: one + "/line/:line/remove", Name: routenames.WorkpodLineRemove, Guard: GuardUser, Handler: h.RemoveLine},
		{Method: http.MethodPost, Path: one + "/delete", Name: routenames.WorkpodDelete, Guard: GuardUser, Handler: h.Delete},
		{Method: http.MethodGet, Path: "/document/:" + paramUUID + "/workpods", Name: routenames.DocumentWorkpods, Guard: GuardUser, Handler: h.DocumentWorkpods},
		{Method: http.MethodPost, Path: "/document/:" + paramUUID + "/workpods", Name: routenames.DocumentWorkpodsSave, Guard: GuardUser, Handler: h.SaveDocumentWorkpods},
		{Method: http.MethodGet, Path: one + "/tags", Name: routenames.WorkpodTags, Guard: GuardUser, Handler: h.Tags},
		{Method: http.MethodPost, Path: one + "/tags", Name: routenames.WorkpodTagsSave, Guard: GuardUser, Handler: h.SaveTags},
	}
}

func workpodError(err error) error {
	if ent.IsNotFound(err) {
		return domain.NewNotFoundError("workpod or item")
	}
	if _, ok := errors.AsType[*domain.AppError](err); ok {
		return err
	}
	return domain.NewDatabaseError(err)
}

func (h *Workpod) find(ctx echo.Context) (*ent.Workpod, error) {
	id, err := objectUUID(ctx, "workpod")
	if err != nil {
		return nil, err
	}
	record, err := h.shell.places.GetWorkpodByUUID(ctx.Request().Context(), contextx.User(ctx).ID, id)
	if err != nil {
		return nil, workpodError(err)
	}
	return record, nil
}

func workpodMenu(ctx echo.Context, record *ent.Workpod, menu *webcomponents.Menu) *webcomponents.Menu {
	menu.AddLink("Edit", withBack(address(ctx, routenames.WorkpodEdit, record.UUID), cleanPlace(ctx)), "edit")
	addPinMenu(ctx, menu, domain.PinTypeWorkpod, record.UUID)
	menu.AddLink("Tags", address(ctx, routenames.WorkpodTags, record.UUID), iconTag)
	menu.AddLink("Export", address(ctx, routenames.ExportWorkpod, record.UUID), "download")
	remove := address(ctx, routenames.WorkpodDelete, record.UUID)
	if ctx.Path() == "/workpod" {
		remove = withBack(remove, cleanPlace(ctx))
	}
	menu.AddSeparator().AddDanger("Delete workpod", remove, "trash")
	return menu
}

// List renders all active workpods as rows with their item, tag and workspace counts.
func (h *Workpod) List(ctx echo.Context) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	records, err := h.workpods.ListWorkpods(ctx.Request().Context(), contextx.User(ctx).ID)
	if err != nil {
		return workpodError(err)
	}
	list := webcomponents.NewWorkpodList("all-workpods", titleWorkpods).WithEmpty(webcomponents.NewEmptyState("No workpods yet", "A workpod gathers links, notes and headers for one piece of work.").WithAction(webcomponents.KindLink, webcomponents.NewLink("New workpod", address(ctx, routenames.WorkpodNew)).AsButton()))
	for _, record := range records {
		count := 0
		for _, line := range record.Edges.DocumentLinks {
			if line.Edges.Document.DocumentType != domain.DocumentTypeHeader {
				count++
			}
		}
		meta := nounCount(count, "item") + " | " + nounCount(len(record.Edges.TagLinks), "tag") + " | in " + nounCount(len(record.Edges.WorkspaceLinks), "workspace")
		menu := workpodMenu(ctx, record, webcomponents.NewMenu(contextx.CSRFToken(ctx)))
		actions := webcomponents.NewDropdown(webcomponents.NewButton("Actions of "+record.Name).AsSquare("ellipsis-horizontal"), menu).WithAlignEnd()
		list.Add(webcomponents.NewWorkpodCard(record.UUID.String(), named(record.Name, untitledWorkpod), address(ctx, routenames.Workpod, record.UUID)).WithColor(string(record.Color)).WithMeta(meta, record.CreatedAt.Format(dateLayout)).WithActions(actions))
	}
	heading := webcomponents.NewHeading(titleWorkpods).AddAction(webcomponents.KindLink, webcomponents.NewLink("New workpod", address(ctx, routenames.WorkpodNew)).AsButton())
	return h.shell.render(ctx, lib, placeView{Heading: heading, Body: []webcomponents.Part{{Kind: webcomponents.KindWorkspaceBoard, Component: list}}})
}

// Page renders every line in its saved order, using the Library's three display modes and detail pane.
func (h *Workpod) Page(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	lines, err := h.workpods.ListLines(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID)
	if err != nil {
		return workpodError(err)
	}
	name := named(record.Name, untitledWorkpod)
	trail := webcomponents.NewTrail().Add(titleWorkpods, address(ctx, routenames.Workpods)).Add(name, address(ctx, routenames.Workpod, record.UUID))
	heading := webcomponents.NewHeading(name).WithIcon(iconWorkpod, string(record.Color)).WithTrail(trail)
	view := newLibraryPlaceOf(heading, "workpod-"+record.UUID.String(), webcomponents.NewEmptyState("No items in this workpod yet", "Choose Add to workpod in an item's menu, or add a header here."))
	list := view.Body[len(view.Body)-1].Component.(*webcomponents.Library)
	if len(lines) > 1 {
		target := address(ctx, routenames.Workpod, record.UUID)
		arranging := ctx.QueryParam("arrange") == "1"
		if arranging {
			list.Order = &webcomponents.TableOrder{ID: "workpod-order", Action: address(ctx, routenames.WorkpodOrder, record.UUID), CSRF: contextx.CSRFToken(ctx)}
		}
		heading.AddAction(webcomponents.KindLink, arrangeLink(target, arranging))
	}
	hasLinks := false
	for i, line := range lines {
		doc := line.Edges.Document
		var row *webcomponents.Row
		if doc.DocumentType == domain.DocumentTypeHeader {
			row = webcomponents.NewHeaderRow(doc.UUID.String(), doc.Title, doc.Description)
		} else {
			row = newRow(ctx, doc, contextx.CSRFToken(ctx))
			if doc.DocumentType == domain.DocumentTypeLink {
				row.WithAddress(doc.URL)
				hasLinks = true
			}
		}
		row.WithActions(h.lineMenu(ctx, record, line, i, len(lines)))
		if list.Order != nil {
			row.OrderID = line.UUID.String()
		}
		list.Add(row)
	}
	heading.AddAction(webcomponents.KindLink, webcomponents.NewLink("Add items", address(ctx, routenames.Library)).WithIcon("plus").AsPrimaryButton())
	menu := webcomponents.NewMenu(contextx.CSRFToken(ctx)).AddLink("Add header", address(ctx, routenames.WorkpodHeaderNew, record.UUID), "plus")
	if hasLinks {
		open := webcomponents.NewButton("Open all links").WithIcon("external").WithHook("open-all", "Your browser blocked some tabs. Allow pop-ups for Linkwy, then try again.")
		menu.Items = append(menu.Items, webcomponents.MenuItem{Button: open})
	}
	heading.AddOverflow("Workpod actions", workpodMenu(ctx, record, menu.AddSeparator()))
	return h.shell.render(ctx, lib, view)
}

func (h *Workpod) lineMenu(ctx echo.Context, record *ent.Workpod, line *ent.DocumentToWorkpod, index, count int) *webcomponents.Dropdown {
	doc := line.Edges.Document
	menu := webcomponents.MoveMenu(address(ctx, routenames.WorkpodOrder, record.UUID), line.UUID.String(), contextx.CSRFToken(ctx), index > 0, index < count-1)
	if doc.DocumentType == domain.DocumentTypeHeader {
		menu.AddLink("Edit header", address(ctx, routenames.WorkpodHeaderEdit, record.UUID, doc.UUID), "edit")
	} else {
		route := routenames.Link
		if doc.DocumentType == domain.DocumentTypeNote {
			route = routenames.Note
		}
		addPinMenu(ctx, menu, domain.PinType(doc.DocumentType), doc.UUID)
		menu.AddLink("Open its page", address(ctx, route, doc.UUID), "external").AddLink("Add to workpod", withBack(address(ctx, routenames.DocumentWorkpods, doc.UUID), ctx.Request().URL.RequestURI()), iconWorkpod)
	}
	remove := address(ctx, routenames.WorkpodLineRemove, record.UUID, line.UUID)
	if doc.DocumentType == domain.DocumentTypeHeader {
		menu.AddSeparator().AddLink("Remove header", remove, "trash")
	} else {
		menu.AddDanger("Remove from workpod", remove, "trash")
	}
	return webcomponents.NewDropdown(webcomponents.NewButton("Actions of "+named(doc.Title, doc.URL)).AsSquare("ellipsis-horizontal"), menu).WithAlignEnd()
}
