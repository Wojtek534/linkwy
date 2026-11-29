package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/page"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

const (
	pageDevComponents = "pages/dev_components"
	pageDevScripts    = "pages/dev_scripts"
	pageDevFragment   = "pages/dev_fragment"
)

// devCheck is one row of the scripts page: a script's part, by the name its module marks it with.
type devCheck struct {
	Name  string
	Label string
}

// Dev serves the development pages. A release has none of them: the handler gives the route table no row
// unless the build is a developer's own.
type Dev struct {
	renderer    *services.Renderer
	development bool
}

func init() {
	Register(new(Dev))
}

// Init takes what the handler needs from the container.
func (h *Dev) Init(c *services.Container) error {
	h.renderer = c.Renderer
	h.development = c.Development
	return nil
}

// Routes returns the handler's rows of the route table, and none in a release.
func (h *Dev) Routes() []Route {
	if !h.development {
		return nil
	}
	return []Route{
		{Method: http.MethodGet, Path: "/dev/components", Name: routenames.DevComponents, Guard: GuardUser, Handler: h.Components},
		{Method: http.MethodGet, Path: "/dev/scripts", Name: routenames.DevScripts, Guard: GuardUser, Handler: h.Scripts},
		{Method: http.MethodGet, Path: "/dev/scripts/fragment", Name: routenames.DevScriptsFragment, Guard: GuardUser, Handler: h.Fragment},
	}
}

// Scripts renders the page on which every vendored script is set to work and says whether it did.
func (h *Dev) Scripts(ctx echo.Context) error {
	p := page.New(ctx)
	p.Layout = page.LayoutDev
	p.Name = pageDevScripts
	p.Title = "Scripts"
	p.Data = map[string]any{
		"FragmentRoute": routenames.DevScriptsFragment,
		"Checks": []devCheck{
			{Name: "module", Label: "A module of the app, and the module it imports"},
			{Name: "policy", Label: "The content policy refused nothing"},
			{Name: "alpine", Label: "Alpine, in its build for a strict policy"},
			{Name: "persist", Label: "Alpine's persist plugin"},
			{Name: "sort", Label: "Alpine's sort plugin"},
			{Name: "focus", Label: "Alpine's focus plugin"},
			{Name: "collapse", Label: "Alpine's collapse plugin"},
			{Name: "anchor", Label: "Alpine's anchor plugin"},
			{Name: "intersect", Label: "Alpine's intersect plugin"},
			{Name: "htmx", Label: "htmx fetched a part of the page"},
			{Name: "htmx-config", Label: "htmx evaluates nothing and writes no style"},
		},
	}
	if err := h.renderer.RenderPage(ctx, p); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}

// Fragment renders the part the scripts page fetches with htmx.
func (h *Dev) Fragment(ctx echo.Context) error {
	p := page.New(ctx)
	p.Layout = page.LayoutDev
	p.Name = pageDevFragment
	p.Title = "Fetched by htmx"
	if err := h.renderer.RenderPage(ctx, p); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}

// devSample is one component in one state, with the words that say which.
type devSample struct {
	Caption   string
	Component any
}

// devSheet is every component in every state a page can print, in one mode.
type devSheet struct {
	Title      string
	Scope      string // the class that sets the mode for everything inside
	Buttons    []devSample
	Links      []devSample
	Fields     []devSample
	TextAreas  []devSample
	Selects    []devSample
	Checkboxes []devSample
	Switches   []devSample
}

// Components renders the state sheet: every component in every state, once in Linkwy Light and once in
// Linkwy Dark. Hover, focus and press are the browser's own, and show when a control is used.
func (h *Dev) Components(ctx echo.Context) error {
	p := page.New(ctx)
	p.Layout = page.LayoutDev
	p.Name = pageDevComponents
	p.Title = "Components"
	p.Data = map[string]any{
		"Sheets": []devSheet{
			newDevSheet("Linkwy Light", "theme-light", "light"),
			newDevSheet("Linkwy Dark", "theme-dark", "dark"),
		},
	}
	if err := h.renderer.RenderPage(ctx, p); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}

// newDevSheet builds one mode's sheet. The mode ends every field's name, so that no two controls of the page
// share an id.
func newDevSheet(title, scope, mode string) devSheet {
	name := func(field string) string { return field + "-" + mode }
	return devSheet{
		Title: title,
		Scope: scope,
		Buttons: []devSample{
			{"Neutral", webcomponents.NewButton("Add to catalog")},
			{"Neutral, with an icon", webcomponents.NewButton("Import links").WithIcon("import")},
			{"Neutral, the icon after", webcomponents.NewButton("Sort by").WithIconAfter("dropdown-arrow")},
			{"Accent: the one main action", webcomponents.NewButton("Add link").WithVariant(webcomponents.ButtonAccent).WithIcon("plus")},
			{"Danger: an action that deletes", webcomponents.NewButton("Delete catalog").WithVariant(webcomponents.ButtonDanger).WithIcon("trash")},
			{"An icon alone", webcomponents.NewButton("Search").AsSquare("search")},
			{"Busy", webcomponents.NewButton("Saving changes").WithIcon("save").WithBusy()},
			{"Busy, accent", webcomponents.NewButton("Adding link").WithVariant(webcomponents.ButtonAccent).WithBusy()},
			{"Disabled: the page says why", webcomponents.NewButton("Empty trash").WithDisabled()},
		},
		Links: []devSample{
			{"On its own", webcomponents.NewLink("All links", "#")},
			{"With an icon", webcomponents.NewLink("Catalogs", "#").WithIcon("catalog")},
			{"The current item", webcomponents.NewLink("Dashboard", "#").WithIcon("dashboard").AsCurrent()},
			{"In a sentence", webcomponents.NewLink("the trusted sites list", "#").AsInline()},
			{"Leaving Linkwy", webcomponents.NewLink("linkwy.com", "https://linkwy.com").AsExternal()},
		},
		Fields: []devSample{
			{"At rest", webcomponents.NewField(name("title"), "Title")},
			{"Filled, with help", webcomponents.NewField(name("address"), "Address").WithType(webcomponents.FieldURL).WithValue("https://linkwy.com").WithHelp("The page the link opens.")},
			{"Optional, with an example", webcomponents.NewField(name("email"), "Email").WithType(webcomponents.FieldEmail).WithAutocomplete("email").WithPlaceholder("name@example.com").AsOptional()},
			{"In error: what was typed is kept", webcomponents.NewField(name("port"), "Port").WithType(webcomponents.FieldNumber).WithWidth(webcomponents.FieldShort).WithValue("70000").WithError("Enter a port from 1 to 65535.")},
			{"Disabled", webcomponents.NewField(name("edition"), "Edition").WithWidth(webcomponents.FieldMedium).WithValue("Desktop").WithDisabled()},
		},
		TextAreas: []devSample{
			{"At rest", webcomponents.NewTextArea(webcomponents.NewField(name("description"), "Description").AsOptional())},
			{"In error", webcomponents.NewTextArea(webcomponents.NewField(name("css"), "CSS").
				WithValue("@import url(https://example.com/a.css);").
				WithError("A snippet cannot load a file from another site. Remove the @import.")).WithRows(3)},
		},
		Selects: []devSample{
			{"A choice made", newDevSelect(webcomponents.NewField(name("display"), "Display").WithValue("list").WithWidth(webcomponents.FieldMedium))},
			{"Disabled", newDevSelect(webcomponents.NewField(name("display-fixed"), "Display").WithValue("cards").WithWidth(webcomponents.FieldMedium).WithDisabled())},
		},
		Checkboxes: []devSample{
			{"Empty", webcomponents.NewCheckbox(name("tags"), "Copy the tags")},
			{"Ticked, with help", webcomponents.NewCheckbox(name("notes"), "Include notes").WithChecked().WithHelp("Each note is written as a Markdown file.")},
			{"In error", webcomponents.NewCheckbox(name("confirm"), "I have a backup of this library").WithError("Tick the box to go on.")},
			{"Disabled", webcomponents.NewCheckbox(name("icons"), "Fetch icons").WithChecked().WithDisabled()},
		},
		Switches: []devSample{
			{"Off", webcomponents.NewSwitch(name("updates"), "Look for a new release").WithHelp("Once a day. Linkwy offers the release and never installs it.")},
			{"On", webcomponents.NewSwitch(name("login"), "Start at login").WithOn()},
			{"Disabled", webcomponents.NewSwitch(name("safe"), "Check links with Safe Browsing").WithHelp("Add your key first.").WithDisabled()},
		},
	}
}

// newDevSelect returns the sheet's select: the library's three ways to show its items, around the field.
func newDevSelect(field *webcomponents.Field) *webcomponents.Select {
	return webcomponents.NewSelect(field,
		webcomponents.Option{Value: "headlines", Label: "Headlines"},
		webcomponents.Option{Value: "list", Label: "List"},
		webcomponents.Option{Value: "cards", Label: "Cards"},
	)
}
