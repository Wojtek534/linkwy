package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// settingsPage is one page of Settings: its route, its address, its name and the words of its empty frame.
type settingsPage struct {
	name       string
	path       string
	label      string
	emptyTitle string
	emptyText  string
}

// settingsPages lists the pages of Settings, in the order of their tabs.
var settingsPages = []settingsPage{
	{
		name: routenames.SettingsAccount, path: "/settings/account", label: "Account",
		emptyTitle: "Nothing to set here yet", emptyText: "Your name, and on a server your password, are set on this page.",
	},
	{
		name: routenames.SettingsAppearance, path: "/settings/appearance", label: "Appearance",
		emptyTitle: "Nothing to choose here yet", emptyText: "The theme, the CSS snippets and the icon pack are chosen on this page.",
	},
	{
		name: routenames.SettingsTags, path: "/settings/tags", label: "Tags",
		emptyTitle: "No tags yet", emptyText: "Every tag shows here, with its colour, its order and its rules.",
	},
	{
		name: routenames.SettingsRules, path: "/settings/rules", label: "Rules",
		emptyTitle: "No rules yet", emptyText: "Every rule shows here, linked to its catalog or its tag.",
	},
	{
		name: routenames.SettingsImportExport, path: "/settings/import-export", label: "Import & export",
		emptyTitle: "Nothing to export yet", emptyText: "Links, notes, catalogs and workpods are imported and exported on this page, and the backups are set.",
	},
	{
		name: routenames.SettingsServices, path: "/settings/services", label: "Services",
		emptyTitle: "No service to set yet", emptyText: "The Safe Browsing key and the service that fetches a site's icon are set on this page.",
	},
	{
		name: routenames.SettingsAPIKeys, path: "/settings/api-keys", label: "API keys",
		emptyTitle: "No API keys yet", emptyText: "The keys of your scripts and of your browser extensions show here.",
	},
}

// Settings serves the pages of Settings, each marked by its tab. Each answers as its frame alone until its
// package fills it.
type Settings struct {
	shell *shell
}

func init() {
	Register(new(Settings))
}

// Init takes what the handler needs from the container.
func (h *Settings) Init(c *services.Container) error {
	h.shell = newShell(c)
	return nil
}

// Routes returns the handler's rows of the route table: Settings' own address, and one row for each page.
func (h *Settings) Routes() []Route {
	routes := []Route{
		{Method: http.MethodGet, Path: "/settings", Name: routenames.Settings, Guard: GuardUser, Handler: h.First},
	}
	for _, p := range settingsPages {
		if p.name == routenames.SettingsAppearance || p.name == routenames.SettingsServices || p.name == routenames.SettingsTags || p.name == routenames.SettingsRules {
			continue // the Services page has a handler of its own
		}
		routes = append(routes, Route{Method: http.MethodGet, Path: p.path, Name: p.name, Guard: GuardUser, Handler: h.page(p)})
	}
	return routes
}

// First leads from Settings' own address to its first page.
func (h *Settings) First(ctx echo.Context) error {
	return ctx.Redirect(http.StatusFound, address(ctx, settingsPages[0].name))
}

// page returns the function that renders one page of Settings under the tabs of them all.
func (h *Settings) page(open settingsPage) echo.HandlerFunc {
	return func(ctx echo.Context) error {
		lib, err := h.shell.load(ctx)
		if err != nil {
			return err
		}
		view := newEmptyPlace(webcomponents.NewHeading(open.label), open.emptyTitle, open.emptyText)
		if open.name == routenames.SettingsImportExport {
			view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindLink, Component: webcomponents.NewLink("Choose catalog and tag templates", address(ctx, routenames.Start)).AsButton()})
		}
		view.Tabs = settingsTabs(ctx, open.name)
		return h.shell.render(ctx, lib, view)
	}
}

// settingsTabs returns the tabs of the pages of Settings, with the page of that route's name marked as open.
func settingsTabs(ctx echo.Context, open string) *webcomponents.Tabs {
	tabs := webcomponents.NewTabs("Settings")
	for _, p := range settingsPages {
		tabs.Add(p.label, address(ctx, p.name))
	}
	return tabs.WithCurrent(address(ctx, open))
}
