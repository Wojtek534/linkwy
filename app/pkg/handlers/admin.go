package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tasks"
)

// adminPage is one page of the admin area: its route, its address, its place in the area's sidebar.
type adminPage struct {
	id         string
	name       string
	path       string
	group      string
	label      string
	icon       string
	serverOnly bool // a desktop has one user, so it has no such page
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
	},
	{
		id: "trusted-domains", name: routenames.AdminTrustedDomains, path: domainPath, group: "Content", label: domainTitle, icon: "globe",
	},
	{
		id: "tasks", name: routenames.AdminTasks, path: "/admin/task", group: "System", label: "Tasks", icon: "cron",
	},
}

// Admin serves the admin area, for an administrator alone: on the desktop that is the local user. Each page
// uses the same guarded sidebar with a desktop or server account.
type Admin struct {
	shell   *shell
	jobs    *tasks.Service
	metrics bool
}

func init() {
	Register(new(Admin))
}

// Init takes what the handler needs from the container.
func (h *Admin) Init(c *services.Container) error {
	h.shell = newShell(c)
	h.jobs, h.metrics = c.Tasks, c.Config.Metrics.Enabled
	return nil
}

// Routes returns the handler's rows of the route table: the area's own address, and one row for each page
// the edition has.
func (h *Admin) Routes() []Route {
	routes := []Route{
		{Method: http.MethodGet, Path: "/admin", Name: routenames.Admin, Guard: GuardAdmin, Handler: h.First},
	}
	routes = append(routes,
		Route{Method: http.MethodGet, Path: tasksPath, Name: routenames.AdminTasks, Guard: GuardAdmin, Handler: h.Tasks},
		Route{Method: http.MethodGet, Path: tasksPath + "/:view", Name: routenames.AdminTaskView, Guard: GuardAdmin, Handler: h.Tasks},
		Route{Method: http.MethodGet, Path: tasksPath + "/task/:id", Name: routenames.AdminTaskDetail, Guard: GuardAdmin, Handler: h.Task},
		Route{Method: http.MethodGet, Path: tasksPath + "/completed/:id", Name: routenames.AdminCompletedTask, Guard: GuardAdmin, Handler: h.Task})
	if h.metrics {
		routes = append(routes, Route{Method: http.MethodGet, Path: "/metrics", Name: routenames.AdminMetrics, Guard: GuardAdmin, Handler: h.Metrics})
	}
	return routes
}

// First leads from the admin area's own address to the page its sidebar's Admin link opens.
func (h *Admin) First(ctx echo.Context) error {
	return ctx.Redirect(http.StatusFound, address(ctx, routenames.AdminTasks))
}
