package handlers

import (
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

// Workspace serves owned boards, card settings and their order controls.
type Workspace struct {
	shell      *shell
	workspaces adapter.WorkspaceRepository
	workpods   adapter.WorkpodRepository
}

func init() { Register(new(Workspace)) }

// Init takes the board and workpod stores from the container.
func (h *Workspace) Init(c *services.Container) error {
	h.shell, h.workspaces, h.workpods = newShell(c), c.Repository.WorkspaceRepository, c.Repository.WorkpodRepository
	return nil
}

// Routes returns the authenticated workspace routes.
func (h *Workspace) Routes() []Route {
	one := "/workspace/:" + paramUUID
	return []Route{
		{Method: http.MethodGet, Path: "/workspace/new", Name: routenames.WorkspaceNew, Guard: GuardUser, Handler: h.New},
		{Method: http.MethodPost, Path: "/workspace", Name: routenames.WorkspaceCreate, Guard: GuardUser, Handler: h.Create},
		{Method: http.MethodGet, Path: one, Name: routenames.Workspace, Guard: GuardUser, Handler: h.Board},
		{Method: http.MethodGet, Path: one + "/edit", Name: routenames.WorkspaceEdit, Guard: GuardUser, Handler: h.Edit},
		{Method: http.MethodPost, Path: one, Name: routenames.WorkspaceUpdate, Guard: GuardUser, Handler: h.Update},
		{Method: http.MethodPost, Path: "/workspace/order", Name: routenames.WorkspaceOrder, Guard: GuardUser, Handler: h.Order},
		{Method: http.MethodPost, Path: one + "/card", Name: routenames.WorkspaceCardAdd, Guard: GuardUser, Handler: h.AddCard},
		{Method: http.MethodPost, Path: one + "/card/:workpod", Name: routenames.WorkspaceCardUpdate, Guard: GuardUser, Handler: h.UpdateCard},
		{Method: http.MethodPost, Path: one + "/card/:workpod/remove", Name: routenames.WorkspaceCardRemove, Guard: GuardUser, Handler: h.RemoveCard},
		{Method: http.MethodPost, Path: one + "/cards/order", Name: routenames.WorkspaceCardsOrder, Guard: GuardUser, Handler: h.OrderCards},
		{Method: http.MethodPost, Path: one + "/delete", Name: routenames.WorkspaceDelete, Guard: GuardUser, Handler: h.Delete},
	}
}

func (h *Workspace) find(ctx echo.Context) (*ent.Workspace, error) {
	id, err := objectUUID(ctx, "workspace")
	if err != nil {
		return nil, err
	}
	record, err := h.workspaces.GetWorkspaceByUUID(ctx.Request().Context(), contextx.User(ctx).ID, id)
	if err != nil {
		return nil, workpodError(err)
	}
	return record, nil
}

func arrangeLink(page string, arranging bool) *webcomponents.Link {
	if arranging {
		return webcomponents.NewLink("Done arranging", page).AsSquare("check")
	}
	return webcomponents.NewLink("Arrange", page+"?arrange=1").AsSquare("sortable")
}

// Board renders card previews, or their drag handles and keyboard order actions in Arrange.
func (h *Workspace) Board(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	cards, err := h.workspaces.GetBoard(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID)
	if err != nil {
		return workpodError(err)
	}
	if ctx.QueryParam("add_workpod") == "1" {
		return h.addForms(ctx, lib, record, cards)
	}
	heading := webcomponents.NewHeading(named(record.Name, untitledWorkspace)).WithIcon(iconWorkspace, string(record.Color))
	heading.AddAction(webcomponents.KindLink, arrangeLink(address(ctx, routenames.Workspace, record.UUID), ctx.QueryParam("arrange") == "1"))
	heading.AddAction(webcomponents.KindLink, webcomponents.NewLink("Add workpod", param(cleanPlace(ctx), "add_workpod", "1")).WithIcon("plus").AsPrimaryButton())
	menu := webcomponents.NewMenu(contextx.CSRFToken(ctx)).AddLink("Edit workspace", withBack(address(ctx, routenames.WorkspaceEdit, record.UUID), cleanPlace(ctx)), "edit")
	addPinMenu(ctx, menu, domain.PinTypeWorkspace, record.UUID)
	menu.AddSeparator().AddDanger("Delete workspace", address(ctx, routenames.WorkspaceDelete, record.UUID), "trash")
	heading.AddOverflow("Workspace actions", menu)
	board := webcomponents.NewWorkspaceBoard("workspace-board", named(record.Name, untitledWorkspace)).WithEmpty(webcomponents.NewEmptyState("No workpods on this board yet", "Choose Add workpod to add an existing workpod or create one."))
	if ctx.QueryParam("arrange") == "1" {
		board.WithOrder("workspace-card-order", address(ctx, routenames.WorkspaceCardsOrder, record.UUID), contextx.CSRFToken(ctx))
	}
	for i, item := range cards {
		board.Add(h.boardCard(ctx, record, item, i, len(cards)))
	}
	body := []webcomponents.Part{{Kind: webcomponents.KindWorkspaceBoard, Component: board}}
	return h.shell.render(ctx, lib, placeView{Heading: heading, Body: body})
}

func (h *Workspace) boardCard(ctx echo.Context, board *ent.Workspace, item adapter.BoardCard, index, count int) *webcomponents.WorkpodCard {
	pod := item.Card.Edges.Workpod
	card := webcomponents.NewWorkpodCard(pod.UUID.String(), named(pod.Name, untitledWorkpod), address(ctx, routenames.Workpod, pod.UUID)).WithColor(string(item.Card.Color)).WithSize(string(item.Card.WorkpodSize)).WithMore(item.More).WithCount(nounCount(item.Total, "line"))
	for _, line := range item.Lines {
		doc := line.Edges.Document
		if doc.DocumentType == domain.DocumentTypeHeader {
			card.AddGroup(doc.Title, "")
			continue
		}
		route := routenames.Link
		if doc.DocumentType == domain.DocumentTypeNote {
			route = routenames.Note
		}
		card.AddLine(webcomponents.WorkpodLine{ID: doc.UUID.String(), Type: string(doc.DocumentType), Name: named(doc.Title, doc.URL), Href: address(ctx, route, doc.UUID), Site: doc.Domain})
	}
	menu := webcomponents.NewMenu(contextx.CSRFToken(ctx))
	if ctx.QueryParam("arrange") == "1" {
		menu = webcomponents.MoveMenu(address(ctx, routenames.WorkspaceCardsOrder, board.UUID), pod.UUID.String(), contextx.CSRFToken(ctx), index > 0, index < count-1)
	}
	menu.AddAction("Card settings", address(ctx, routenames.WorkspaceCardUpdate, board.UUID, pod.UUID), "edit").AddLink("Open workpod", address(ctx, routenames.Workpod, pod.UUID), iconWorkpod).AddAction("Remove from board", address(ctx, routenames.WorkspaceCardRemove, board.UUID, pod.UUID), "trash")
	addPinMenu(ctx, menu, domain.PinTypeWorkpod, pod.UUID)
	if pinState(ctx, domain.PinTypeWorkpod, pod.UUID) {
		card.AsPinned()
	}
	return card.WithActions(webcomponents.NewDropdown(webcomponents.NewButton("Actions of "+named(pod.Name, untitledWorkpod)).AsSquare("ellipsis-horizontal"), menu))
}

func (h *Workspace) addForms(ctx echo.Context, lib *places, record *ent.Workspace, cards []adapter.BoardCard) error {
	pods, err := h.workpods.WorkpodChoices(ctx.Request().Context(), contextx.User(ctx).ID)
	if err != nil {
		return workpodError(err)
	}
	present := map[int]bool{}
	for _, card := range cards {
		present[card.Card.WorkpodID] = true
	}
	back := address(ctx, routenames.Workspace, record.UUID)
	action := address(ctx, routenames.WorkspaceCardAdd, record.UUID)
	csrf := contextx.CSRFToken(ctx)
	title := "Add workpod to " + named(record.Name, untitledWorkspace)
	picker := webcomponents.NewPicker("existing-workpods", "Available workpods", action, "workpod", csrf).WithFilter("Find a workpod", "No matching workpods.")
	picker.Batch = true
	picker.Submit = webcomponents.NewButton("Add workpod").WithVariant(webcomponents.ButtonAccent).AsSubmit("", "")
	for _, pod := range pods {
		if !present[pod.ID] {
			picker.Add(pod.UUID.String(), named(pod.Name, untitledWorkpod), string(pod.Color), 0, false)
		}
	}
	fresh := webcomponents.NewForm(action+"?create=1", csrf, "Create and add").WithCancel("Cancel", back)
	fresh.Add(webcomponents.KindField, webcomponents.NewField("name", "Name"))
	addColorPicker(fresh, string(record.Color), "")
	if len(picker.Options) == 0 {
		return h.shell.workForm(ctx, lib, webcomponents.NewHeading(title), fresh, nil)
	}
	if ctx.Request().Header.Get("X-Linkwy-Dialog") == "1" {
		dialog := webcomponents.NewTaskPane(title, fresh, picker)
		dialog.Tabs = webcomponents.NewTabs("Add workpod").Add("Add existing", "#existing").Add("Create new", "#new").WithCurrent("#existing")
		return h.shell.renderer.RenderPart(ctx, "dialog", dialog)
	}
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading(title), Body: []webcomponents.Part{{Kind: webcomponents.KindPicker, Component: picker}, {Kind: webcomponents.KindForm, Component: fresh}}})
}

// AddCard appends the selected workpods or creates one on the board.
func (h *Workspace) AddCard(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	if ctx.QueryParam("create") == "1" {
		return h.createCard(ctx, record)
	}
	ids, err := catalogIDs(ctx, "workpod")
	if err != nil {
		return err
	}
	err = h.workspaces.AddCard(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, ids...)
	if err != nil {
		return workpodError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Workspace, record.UUID))
}
