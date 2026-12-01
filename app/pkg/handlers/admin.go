package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// adminPage is one page of the admin area: its route, its address, its place in the area's sidebar and the
// words of its empty frame.
type adminPage struct {
	id         string
	name       string
	path       string
	group      string
	label      string
	icon       string
	serverOnly bool // a desktop has one user, so it has no such page
	emptyTitle string
	emptyText  string
}

// stands reports whether the edition has the page.
func (p adminPage) stands(edition domain.Edition) bool {
	return !p.serverOnly || edition == domain.EditionServer
}

// adminGroups lists the groups of the admin area's sidebar, in their order.
var adminGroups = []string{"People", "Content", "System"}

// adminPages lists the pages of the admin area, in the sidebar's order.
var adminPages = []adminPage{
	{
		id: "users", name: routenames.AdminUsers, path: "/admin/user", group: "People", label: "Users", icon: "users", serverOnly: true,
		emptyTitle: "No accounts to show yet", emptyText: "Every account of this server shows here, to add, to reset or to deactivate.",
	},
	{
		id: "trusted-domains", name: routenames.AdminTrustedDomains, path: "/admin/trusted-domain", group: "Content", label: "Trusted domains", icon: "globe",
		emptyTitle: "No changes to the trusted sites", emptyText: "Sites added to the built-in list of trusted sites, or taken out of it, show here.",
	},
	{
		id: "tasks", name: routenames.AdminTasks, path: "/admin/task", group: "System", label: "Tasks", icon: "cron",
		emptyTitle: "No tasks to run yet", emptyText: "Each background job shows here, with the button that runs it now.",
	},
}

// Admin serves the admin area, for an administrator alone: on the desktop that is the local user. Each page
// answers as its frame alone until its package fills it.
type Admin struct {
	shell   *shell
	edition domain.Edition
}

func init() {
	Register(new(Admin))
}

// Init takes what the handler needs from the container.
func (h *Admin) Init(c *services.Container) error {
	h.shell = newShell(c)
	h.edition = c.Config.Edition
	return nil
}

// Routes returns the handler's rows of the route table: the area's own address, and one row for each page
// the edition has.
func (h *Admin) Routes() []Route {
	routes := []Route{
		{Method: http.MethodGet, Path: "/admin", Name: routenames.Admin, Guard: GuardAdmin, Handler: h.First},
	}
	for _, p := range adminPages {
		if p.stands(h.edition) {
			routes = append(routes, Route{Method: http.MethodGet, Path: p.path, Name: p.name, Guard: GuardAdmin, Handler: h.page(p)})
		}
	}
	return routes
}

// First leads from the admin area's own address to the page its sidebar's Admin link opens.
func (h *Admin) First(ctx echo.Context) error {
	return ctx.Redirect(http.StatusFound, address(ctx, routenames.AdminTasks))
}

// page returns the function that renders one page of the admin area.
func (h *Admin) page(open adminPage) echo.HandlerFunc {
	return func(ctx echo.Context) error {
		return h.shell.renderAdmin(ctx, newEmptyPlace(webcomponents.NewHeading(open.label), open.emptyTitle, open.emptyText))
	}
}
