package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// addPage is one thing the Add menu makes: its route, its address, its words in the menu and the words of its
// empty frame.
type addPage struct {
	name      string
	path      string
	label     string
	icon      string
	emptyText string
}

// addPages lists the things the Add menu makes, in the menu's order.
var addPages = []addPage{
	{name: routenames.LinkNew, path: "/link/new", label: "New link", icon: iconLink, emptyText: "A link is saved from its address on this page."},
	{name: routenames.NoteNew, path: "/note/new", label: "New note", icon: iconNote, emptyText: "A note is written on this page."},
	{name: routenames.CatalogNew, path: "/catalog/new", label: "New catalog", icon: iconCatalog, emptyText: "A catalog is named, and placed under another, on this page."},
	{name: routenames.WorkpodNew, path: "/workpod/new", label: "New workpod", icon: iconWorkpod, emptyText: "A workpod is named on this page."},
	{name: routenames.WorkspaceNew, path: "/workspace/new", label: "New workspace", icon: iconWorkspace, emptyText: "A workspace is named on this page."},
}

// addMenu builds the menu of the things to make under its button: a link, a note, a catalog, a workpod, a
// workspace, then Import, which is a page of Settings.
func addMenu(ctx echo.Context, trigger *webcomponents.Button) *webcomponents.Dropdown {
	menu := webcomponents.NewMenu(contextx.CSRFToken(ctx))
	for _, p := range addPages {
		menu.AddLink(p.label, address(ctx, p.name), p.icon)
	}
	menu.AddSeparator().AddLink("Import", address(ctx, routenames.SettingsImportExport), "import")
	return webcomponents.NewDropdown(trigger, menu)
}

// Add serves the pages the Add menu leads to, one for each thing it makes. Each answers as its frame alone
// until its package builds its form, as the link's has.
type Add struct {
	shell *shell
}

func init() {
	Register(new(Add))
}

// Init takes what the handler needs from the container.
func (h *Add) Init(c *services.Container) error {
	h.shell = newShell(c)
	return nil
}

// Routes returns the handler's rows of the route table, one for each thing the menu makes.
func (h *Add) Routes() []Route {
	routes := make([]Route, 0, len(addPages))
	for _, p := range addPages {
		if p.name == routenames.LinkNew || p.name == routenames.CatalogNew || p.name == routenames.NoteNew || p.name == routenames.WorkpodNew || p.name == routenames.WorkspaceNew {
			continue // a link's own handler serves the page it is saved on
		}
		routes = append(routes, Route{Method: http.MethodGet, Path: p.path, Name: p.name, Guard: GuardUser, Handler: h.page(p)})
	}
	return routes
}

// page returns the function that renders the page one thing is made on.
func (h *Add) page(open addPage) echo.HandlerFunc {
	return func(ctx echo.Context) error {
		lib, err := h.shell.load(ctx)
		if err != nil {
			return err
		}
		return h.shell.render(ctx, lib, newEmptyPlace(webcomponents.NewHeading(open.label), "Nothing to fill in yet", open.emptyText))
	}
}
