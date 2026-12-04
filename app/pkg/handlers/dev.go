package handlers

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/form"
	"github.com/wojtek534/linkwy/app/pkg/htmx"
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
	icons       []string
	development bool
	look        *look
}

func init() {
	Register(new(Dev))
}

// Init takes what the handler needs from the container.
func (h *Dev) Init(c *services.Container) error {
	h.renderer = c.Renderer
	h.look = newLook(c)
	h.icons = c.Icons.Names()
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
		{Method: http.MethodPost, Path: "/dev/components", Name: routenames.DevComponentsSubmit, Guard: GuardUser, Handler: h.ComponentsSubmit},
		{Method: http.MethodPost, Path: devToastPath, Name: routenames.DevComponentsToast, Guard: GuardUser, Handler: h.Toast},
		{Method: http.MethodGet, Path: devPanePath, Name: routenames.DevComponentsPane, Guard: GuardUser, Handler: h.Pane},
		{Method: http.MethodGet, Path: devSearchPath, Name: routenames.DevComponentsSearch, Guard: GuardUser, Handler: h.Search},
		{Method: http.MethodGet, Path: "/dev/components/suggest", Name: routenames.DevComponentsSuggest, Guard: GuardUser, Handler: h.Suggest},
		{Method: http.MethodGet, Path: "/dev/scripts", Name: routenames.DevScripts, Guard: GuardUser, Handler: h.Scripts},
		{Method: http.MethodGet, Path: "/dev/scripts/fragment", Name: routenames.DevScriptsFragment, Guard: GuardUser, Handler: h.Fragment},
	}
}

// Scripts renders the page on which every vendored script is set to work and says whether it did.
func (h *Dev) Scripts(ctx echo.Context) error {
	p := page.New(ctx)
	p.Layout = page.LayoutDev
	p.Look = h.look.of(ctx)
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
	p.Look = h.look.of(ctx)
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
	Title         string
	Scope         string // the class that sets the mode for everything inside
	Buttons       []devSample
	Links         []devSample
	Fields        []devSample
	TextAreas     []devSample
	Selects       []devSample
	Comboboxes    []devSample
	Autocompletes []devSample
	FileUploads   []devSample
	Checkboxes    []devSample
	Switches      []devSample
	Dropdowns     []devSample
	Dialogs       []devOpened
	Messages      []devSample
	Structure     []devGroup
	Lists         []devGroup
	Shell         []devGroup
}

// devOpened is a dialog with the button that opens it.
type devOpened struct {
	Caption string
	Opener  *webcomponents.Button
	Confirm bool // the dialog is a confirm, printed by the confirm's template
	Dialog  any
}

const (
	// devSuggestPath is the address the sample autocompletes are fed from.
	devSuggestPath = "/dev/components/suggest"
	// devToastPath is the address the sample actions are sent to: it answers with a toast.
	devToastPath = "/dev/components/toast"
)

// devForm is the sample form: one field of each control, as a handler declares a form.
type devForm struct {
	Address string `form:"address" label:"Address" kind:"url" validate:"required,http_url,max=2000" help:"The page the link opens." placeholder:"https://example.com" autocomplete:"url"`
	Title   string `form:"title" label:"Title" validate:"max=200"`
	Notes   string `form:"notes" label:"Notes" kind:"textarea" validate:"max=2000"`
	Display string `form:"display" label:"Display" kind:"select" validate:"required,oneof=headlines list cards" width:"medium"`
	Catalog string `form:"catalog" label:"Catalog" kind:"combobox" validate:"required" width:"medium"`
	Tag     string `form:"tag" label:"Tag" kind:"autocomplete" source:"/dev/components/suggest" validate:"max=50" width:"medium"`
	Archive string `form:"archive" label:"Archive" kind:"fileupload" accept:".zip" help:"Not read: the sample only shows the control."`
	Pinned  bool   `form:"pinned" label:"Pin it to the sidebar"`
	Refetch bool   `form:"refetch" label:"Fetch the page's title" kind:"switch" help:"A switch in a form is sent with it."`
}

// Components renders the state sheet: every component in every state, once in Linkwy Light and once in
// Linkwy Dark, then one whole form to fill in. Hover, focus and press are the browser's own, and show when a
// control is used.
func (h *Dev) Components(ctx echo.Context) error {
	return h.components(ctx, devForm{Display: "list"}, nil, false)
}

// ComponentsSubmit takes the sample form and shows it again: with what is wrong beside each field, or with the
// word that everything passed. It stores nothing.
func (h *Dev) ComponentsSubmit(ctx echo.Context) error {
	var sent devForm
	submission, err := form.Submit(ctx, &sent)
	if err != nil {
		return domain.NewValidationError("That form could not be read")
	}
	return h.components(ctx, sent, submission.Errors(), submission.Valid())
}

// components renders the page around the sample form as it stands.
func (h *Dev) components(ctx echo.Context, values devForm, errors map[string]string, passed bool) error {
	p := page.New(ctx)
	p.Layout = page.LayoutDev
	p.Look = h.look.of(ctx)
	p.Name = pageDevComponents
	p.Title = "Components"
	p.Look.Extra = append(p.Look.Extra, h.look.swatchesAddress(ctx))
	sample, err := webcomponents.NewForm("/dev/components", p.CSRF, "Save link").
		WithCancel("Cancel", "/dev/components").
		From(values, errors, map[string][]webcomponents.Option{
			"display": devDisplays(),
			"catalog": append([]webcomponents.Option{{Value: "", Label: ""}}, devCatalogs()...),
		})
	if err != nil {
		return domain.NewInternalError(err)
	}
	if len(errors) > 0 {
		p.StatusCode = http.StatusUnprocessableEntity
	}
	p.Data = map[string]any{
		"Sheets": []devSheet{
			newDevSheet("Linkwy Light", "theme-light", "light", p.CSRF, h.icons),
			newDevSheet("Linkwy Dark", "theme-dark", "dark", p.CSRF, h.icons),
		},
		"Form":   sample,
		"Passed": passed,
	}
	if err := h.renderer.RenderPage(ctx, p); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}

// Toast answers a sample action. To htmx it sends nothing but the event that shows a toast: a result, or an
// action that ran with the way to undo it, as the request's kind asks. A form sent with no script is led back
// to the sheet.
func (h *Dev) Toast(ctx echo.Context) error {
	if !htmx.IsRequest(ctx) {
		return ctx.Redirect(http.StatusSeeOther, ctx.Echo().Reverse(routenames.DevComponents))
	}
	toast := webcomponents.NewToast("The link was saved.")
	switch {
	case ctx.QueryParam("kind") == "undo":
		toast = webcomponents.NewToast("3 links moved to the trash.").WithVariant(webcomponents.ToastInfo).WithAction("Undo", devToastPath)
	case ctx.QueryParam("kind") == "order":
		toast = webcomponents.NewToast("The new order is saved.")
	}
	if err := htmx.Trigger(ctx, webcomponents.ToastEvent, toast); err != nil {
		return domain.NewInternalError(err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// Suggest answers a sample autocomplete: the tags that hold what was typed, as the options alone.
func (h *Dev) Suggest(ctx echo.Context) error {
	typed := ""
	for _, values := range ctx.QueryParams() {
		if len(values) > 0 && strings.TrimSpace(values[0]) != "" {
			typed = strings.ToLower(strings.TrimSpace(values[0]))
		}
	}
	var matches []webcomponents.Option
	for _, tag := range []string{"article", "book", "design", "go", "htmx", "later", "recipe", "reference", "tool", "video"} {
		if typed != "" && strings.Contains(tag, typed) {
			matches = append(matches, webcomponents.Option{Value: tag, Label: tag})
		}
	}
	if err := h.renderer.RenderPart(ctx, "autocomplete-options", matches); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}

// devDisplays returns the library's three ways to show its items.
func devDisplays() []webcomponents.Option {
	return []webcomponents.Option{
		{Value: "headlines", Label: "Headlines"},
		{Value: "list", Label: "List"},
		{Value: "cards", Label: "Cards"},
	}
}

// devCatalogs returns catalogs enough to need a search: more than fifteen.
func devCatalogs() []webcomponents.Option {
	names := []string{
		"Accounts", "Articles", "Books", "Cooking", "Design", "Films", "Finance", "Games", "Go", "Health", "Home",
		"Music", "News", "Photography", "Reading", "Reference", "Shopping", "Travel", "Videos", "Work",
	}
	catalogs := make([]webcomponents.Option, 0, len(names))
	for _, name := range names {
		catalogs = append(catalogs, webcomponents.Option{Value: strings.ToLower(name), Label: name})
	}
	return catalogs
}

// newDevSheet builds one mode's sheet. The mode ends every field's name, so that no two controls of the page
// share an id.
func newDevSheet(title, scope, mode, csrf string, icons []string) devSheet {
	name := func(field string) string { return field + "-" + mode }
	return devSheet{
		Title:     title,
		Scope:     scope,
		Structure: newDevStructure(mode, csrf),
		Lists:     newDevLists(mode, csrf),
		Shell:     append(newDevShell(mode, csrf), newDevContent(mode, csrf, icons)...),
		Dropdowns: []devSample{
			{"The main action's menu", webcomponents.NewDropdown(
				webcomponents.NewButton("Add").WithVariant(webcomponents.ButtonAccent).WithIcon("plus"),
				webcomponents.NewMenu(csrf).AddLink("Link", "#", "link").AddLink("Note", "#", "note").AddLink("Catalog", "#", "catalog").AddLink("Workpod", "#", "workpod"))},
			{"A choice in force", webcomponents.NewDropdown(
				webcomponents.NewButton("Sort by").WithIconAfter("dropdown-arrow"),
				webcomponents.NewMenu(csrf).AddCurrent("Newest first", "#", "calendar-arrow-down").AddLink("Oldest first", "#", "calendar-arrow-up").AddLink("Title, A to Z", "#", "arrow-down-a-z"))},
			{"A row's actions, hung from the end", webcomponents.NewDropdown(
				webcomponents.NewButton("More actions").AsSquare("ellipsis-horizontal"),
				webcomponents.NewMenu(csrf).AddLink("Open", "#", "external").AddLink("Edit", "#", "edit").AddAction("Pin to the sidebar", devToastPath, "pin").
					AddSeparator().AddDanger("Move to the trash", devToastPath+"?kind=undo", "trash")).WithAlignEnd()},
		},
		Dialogs: []devOpened{
			{
				Caption: "A dialog: one short task, with its action and the way out",
				Opener:  webcomponents.NewButton("Rename").WithIcon("edit").OpensDialog(name("rename")),
				Dialog: webcomponents.NewDialog(name("rename"), "Rename the catalog Reading",
					webcomponents.NewForm(devToastPath, csrf, "Rename catalog").
						Add(webcomponents.KindField, webcomponents.NewField(name("catalog-name"), "Name").WithValue("Reading"))).
					WithText("Its links and its rules keep their place."),
			},
			{
				Caption: "A confirm: it names the object and the count",
				Opener:  webcomponents.NewButton("Delete catalog").WithVariant(webcomponents.ButtonDanger).WithIcon("trash").OpensDialog(name("delete")),
				Confirm: true,
				Dialog: webcomponents.NewConfirm(name("delete"), "Delete the catalog Reading?", "Its 12 links stay in the library. Its 3 rules are deleted with it, and cannot be brought back.",
					devToastPath, csrf, "Delete catalog"),
			},
		},
		Messages: newDevMessages(),
		Buttons: []devSample{
			{"Neutral", webcomponents.NewButton("Add to catalog")},
			{"Neutral, with an icon", webcomponents.NewButton("Import links").WithIcon("import")},
			{"Neutral, the icon after", webcomponents.NewButton("Sort by").WithIconAfter("dropdown-arrow")},
			{"Accent: the one main action", webcomponents.NewButton("Add link").WithVariant(webcomponents.ButtonAccent).WithIcon("plus")},
			{"Danger: an action that deletes", webcomponents.NewButton("Delete catalog").WithVariant(webcomponents.ButtonDanger).WithIcon("trash")},
			{"An icon alone", webcomponents.NewButton("Search").AsSquare("search")},
			{"Ghost: a quiet action in a bar", webcomponents.NewButton("Fold the sidebar").WithVariant(webcomponents.ButtonGhost).AsSquare("toggleleft")},
			{"Ghost, a toggle that is on", webcomponents.NewButton("Show details").WithVariant(webcomponents.ButtonGhost).WithIcon("info").AsToggle(true)},
			{"Small: in a pager or a toast", webcomponents.NewButton("Undo").WithSize(webcomponents.ButtonSmall)},
			{"Hooked to a page's script, hidden until the script shows it: a workpod's Open all links", webcomponents.NewButton("Open all links").WithIcon("external").
				WithHook("open-all", "Your browser stopped some of the tabs. Allow pop-ups for Linkwy, then open them again.")},
			{"Large: a page's main action", webcomponents.NewButton("Get started").WithVariant(webcomponents.ButtonAccent).WithSize(webcomponents.ButtonLarge)},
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
			{"A block's action that leads to another page, as a neutral button", webcomponents.NewLink("Add a rule", "#rules").AsButton()},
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
		Comboboxes: []devSample{
			{"A choice made: type to search", webcomponents.NewCombobox(webcomponents.NewField(name("catalog"), "Catalog").WithValue("reading").WithWidth(webcomponents.FieldMedium), devCatalogs()...)},
			{"Optional and in error", webcomponents.NewCombobox(webcomponents.NewField(name("parent"), "Parent catalog").AsOptional().WithWidth(webcomponents.FieldMedium).WithError("A catalog cannot stand inside itself. Choose another."), devCatalogs()...)},
		},
		Autocompletes: []devSample{
			{"Suggestions as the user types", webcomponents.NewAutocomplete(webcomponents.NewField(name("tag"), "Tag").AsOptional().WithWidth(webcomponents.FieldMedium).WithHelp("Type a letter: the tags you have are offered."), devSuggestPath)},
		},
		FileUploads: []devSample{
			{"At rest", webcomponents.NewFileUpload(webcomponents.NewField(name("archive"), "Linkwy archive").WithHelp("The .zip file an export wrote."), ".zip")},
			{"In error", webcomponents.NewFileUpload(webcomponents.NewField(name("pack"), "Icon pack").WithError("The file is larger than 5 MB. Choose a smaller pack."), ".zip")},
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
	return webcomponents.NewSelect(field, devDisplays()...)
}

// newDevMessages builds the sample messages: a note, a result, a caution and a failure.
func newDevMessages() []devSample {
	return []devSample{
		{"A note", webcomponents.NewMessage("A new release is ready", "Linkwy 1.2.0 can be downloaded.").WithLink("See what is new", "#")},
		{"A result", webcomponents.NewMessage("The backup was written", "Today at 09:14, 2.1 MB.").WithVariant(webcomponents.MessageSuccess)},
		{"A caution", webcomponents.NewMessage("No backup folder is set", "Linkwy writes a daily backup once you choose a folder.").WithVariant(webcomponents.MessageWarning).WithLink("Choose a folder", "#")},
		{"A failure", webcomponents.NewMessage("The last backup failed", "The folder could not be written to. Check that it still exists.").WithVariant(webcomponents.MessageDanger)},
	}
}
