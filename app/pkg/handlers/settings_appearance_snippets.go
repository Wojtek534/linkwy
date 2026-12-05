package handlers

import (
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/form"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

type snippetNameForm struct {
	Name string `form:"name" label:"Snippet name" validate:"required,max=150" help:"A file name, with or without .css; 150 bytes at most including the extension."`
}

func (h *Appearance) snippets(ctx echo.Context) *services.Snippets {
	return services.NewSnippets(h.store, h.appearance, contextx.User(ctx))
}

func (h *Appearance) snippetRoutes() []Route {
	return []Route{
		{Method: http.MethodPost, Path: "/settings/appearance/snippets", Name: routenames.SettingsAppearanceSnippetCreate, Guard: GuardUser, Handler: h.SnippetCreate},
		{Method: http.MethodPost, Path: "/settings/appearance/snippets/order", Name: routenames.SettingsAppearanceSnippetOrder, Guard: GuardUser, Handler: h.SnippetOrder},
		{Method: http.MethodPost, Path: "/settings/appearance/snippets/:name/toggle", Name: routenames.SettingsAppearanceSnippetToggle, Guard: GuardUser, Handler: h.SnippetToggle},
		{Method: http.MethodGet, Path: "/settings/appearance/snippets/:name/edit", Name: routenames.SettingsAppearanceSnippetEdit, Guard: GuardUser, Handler: h.SnippetEdit},
		{Method: http.MethodPost, Path: "/settings/appearance/snippets/:name/save", Name: routenames.SettingsAppearanceSnippetSave, Guard: GuardUser, Stylesheet: true, Handler: h.SnippetSave},
		{Method: http.MethodPost, Path: "/settings/appearance/snippets/:name/remove", Name: routenames.SettingsAppearanceSnippetRemove, Guard: GuardUser, Handler: h.SnippetRemove},
		{Method: http.MethodPost, Path: "/settings/appearance/reload", Name: routenames.SettingsAppearanceReload, Guard: GuardUser, Handler: h.Reload},
	}
}

func (h *Appearance) snippetSection(ctx echo.Context, failed map[string]string) (*webcomponents.Section, error) {
	list, err := h.snippets(ctx).List(ctx.Request().Context(), contextx.User(ctx).ID)
	if err != nil {
		return nil, themeError(err)
	}
	section := webcomponents.NewSection("appearance-snippets", "CSS snippets").WithText("Enabled snippets apply after the theme, in this order. Disabled snippets follow by name.")
	if failed["snippet"] != "" {
		section.Add(webcomponents.KindMessage, webcomponents.NewMessage("Snippet not changed", failed["snippet"]).WithVariant(webcomponents.MessageDanger))
	}
	if len(list) == 0 {
		section.WithText("No CSS snippets yet. Create one or add a .css file to your snippets folder, then reload.")
	} else {
		order := address(ctx, routenames.SettingsAppearanceSnippetOrder)
		table := webcomponents.NewTable("CSS snippets: enabled files in cascade order, then disabled files by name").WithOrder("snippet-order", order, contextx.CSRFToken(ctx)).AddColumn("Snippet").AddActions("Actions")
		active := 0
		for _, snippet := range list {
			if snippet.Enabled {
				active++
			}
		}
		for i, snippet := range list {
			switcher := webcomponents.NewSwitch("enabled", snippet.Name)
			switcher.ID = "snippet-" + sumOf(snippet.Name)
			switcher.On = snippet.Enabled
			toggle := webcomponents.NewForm(address(ctx, routenames.SettingsAppearanceSnippetToggle, url.PathEscape(snippet.Name)), contextx.CSRFToken(ctx), "Apply").Add(webcomponents.KindSwitch, switcher)
			menu := webcomponents.NewMenu(contextx.CSRFToken(ctx)).AddLink("Edit CSS", address(ctx, routenames.SettingsAppearanceSnippetEdit, url.PathEscape(snippet.Name)), "edit")
			if snippet.Enabled {
				menu.Items = append(menu.Items, webcomponents.MoveMenu(order, snippet.Name, contextx.CSRFToken(ctx), i > 0, i < active-1).Items...)
			}
			menu.AddSeparator().AddDanger("Remove snippet", address(ctx, routenames.SettingsAppearanceSnippetRemove, url.PathEscape(snippet.Name)), "trash")
			table.AddSortableRow(snippet.Name, webcomponents.PartCell(webcomponents.KindForm, toggle), webcomponents.PartCell(webcomponents.KindDropdown, webcomponents.NewDropdown(webcomponents.NewButton("Actions for "+snippet.Name).AsSquare("ellipsis-horizontal"), menu).WithAlignEnd()))
		}
		section.Add(webcomponents.KindTable, table)
	}
	create, err := webcomponents.NewForm(address(ctx, routenames.SettingsAppearanceSnippetCreate), contextx.CSRFToken(ctx), "New snippet").From(snippetNameForm{Name: ctx.FormValue("name")}, failed, nil)
	if err != nil {
		return nil, domain.NewInternalError(err)
	}
	section.Add(webcomponents.KindForm, create)
	folder := webcomponents.NewKeyValue().AtMeasure().AddControl("Snippets folder", "Add or edit CSS files here with your own editor.", webcomponents.KindClipboard, webcomponents.NewClipboard("Copy folder path", h.store.Dir(h.store.Own(contextx.User(ctx).UUID), services.AppearanceSnippets)).WithValueShown())
	section.Add(webcomponents.KindKeyValue, folder).Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.SettingsAppearanceReload), contextx.CSRFToken(ctx), "Reload snippets"))
	return section, nil
}

func (h *Appearance) snippetFailure(ctx echo.Context, err error) error {
	for _, known := range []error{services.ErrCSS, services.ErrAppearanceTooLarge, services.ErrSnippetExists, services.ErrSnippetOrder, services.ErrSnippetLimit, services.ErrAppearanceName} {
		if errors.Is(err, known) {
			return h.renderAppearance(ctx, nil, map[string]string{"snippet": err.Error()})
		}
	}
	return themeError(err)
}

// SnippetCreate starts an empty, disabled CSS file and opens its versioned editor.
func (h *Appearance) SnippetCreate(ctx echo.Context) error {
	var values snippetNameForm
	submitted, err := form.Submit(ctx, &values)
	if err != nil {
		return domain.NewValidationError("The snippet name could not be read.")
	}
	if !submitted.Valid() {
		return h.renderAppearance(ctx, nil, submitted.Errors())
	}
	name, err := h.snippets(ctx).Create(ctx.Request().Context(), contextx.User(ctx).ID, values.Name)
	if err != nil {
		if errors.Is(err, services.ErrAppearanceName) || errors.Is(err, services.ErrSnippetExists) || errors.Is(err, services.ErrAppearanceFull) {
			return h.renderAppearance(ctx, nil, map[string]string{"name": err.Error()})
		}
		return themeError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAppearanceSnippetEdit, url.PathEscape(name)))
}

// SnippetToggle saves the switch's absolute state, so retries cannot invert an account's choice.
func (h *Appearance) SnippetToggle(ctx echo.Context) error {
	value := ctx.FormValue("enabled")
	if value != "" && value != "true" && value != "false" {
		return domain.NewValidationError("Choose on or off.")
	}
	if err := h.snippets(ctx).SetEnabled(ctx.Request().Context(), contextx.User(ctx).ID, pathParam(ctx, paramName), value == "true"); err != nil {
		return h.snippetFailure(ctx, err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAppearance))
}

// SnippetOrder handles the existing table's drag order and its keyboard Move up / Move down menu.
func (h *Appearance) SnippetOrder(ctx echo.Context) error {
	service := h.snippets(ctx)
	list, err := service.List(ctx.Request().Context(), contextx.User(ctx).ID)
	if err != nil {
		return themeError(err)
	}
	var names []string
	for _, snippet := range list {
		if snippet.Enabled {
			names = append(names, snippet.Name)
		}
	}
	if move := ctx.QueryParam("move"); move != "" {
		i := slices.Index(names, ctx.QueryParam("id"))
		if i < 0 {
			return themeError(fs.ErrNotExist)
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
		if j >= 0 && j < len(names) {
			names[i], names[j] = names[j], names[i]
		}
	} else {
		sent, err := ctx.FormParams()
		if err != nil {
			return domain.NewValidationError("The snippet order could not be read.")
		}
		all := sent["order"]
		seen := make(map[string]bool, len(all))
		names = nil
		for _, name := range all {
			i := slices.IndexFunc(list, func(snippet services.Snippet) bool { return snippet.Name == name })
			if i < 0 {
				return themeError(fs.ErrNotExist)
			}
			if seen[name] {
				return h.snippetFailure(ctx, services.ErrSnippetOrder)
			}
			seen[name] = true
			if list[i].Enabled {
				names = append(names, name)
			}
		}
		if len(all) != len(list) {
			return h.snippetFailure(ctx, services.ErrSnippetOrder)
		}
	}
	if err := service.SetOrder(ctx.Request().Context(), contextx.User(ctx).ID, names); err != nil {
		return h.snippetFailure(ctx, err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAppearance))
}

// SnippetEdit reuses the stylesheet editor of themes for one owned snippet.
func (h *Appearance) SnippetEdit(ctx echo.Context) error {
	name := pathParam(ctx, paramName)
	source, version, err := h.snippets(ctx).Source(ctx.Request().Context(), contextx.User(ctx).ID, name)
	if err != nil {
		return themeError(err)
	}
	return h.renderSnippetEditor(ctx, name, source, version, "", http.StatusOK)
}

func (h *Appearance) renderSnippetEditor(ctx echo.Context, name, source, version, failed string, status int) error {
	return h.renderStylesheet(ctx, stylesheetEditor{ID: "snippet", Name: name, Label: name, Source: source, Version: version, Done: address(ctx, routenames.SettingsAppearance), Save: address(ctx, routenames.SettingsAppearanceSnippetSave, url.PathEscape(name)), Trail: webcomponents.NewTrail().Add("Settings", address(ctx, routenames.Settings)).Add("Appearance", address(ctx, routenames.SettingsAppearance)).Add(name, address(ctx, routenames.SettingsAppearanceSnippetEdit, url.PathEscape(name)))}, failed, status)
}

// SnippetSave uses the same scanner and versioned save protocol as a theme's CSS editor.
func (h *Appearance) SnippetSave(ctx echo.Context) error {
	name := pathParam(ctx, paramName)
	version := ctx.FormValue("version")
	source := strings.ReplaceAll(strings.ReplaceAll(ctx.FormValue("content"), "\r\n", "\n"), "\r", "\n")
	saved, err := h.snippets(ctx).Save(ctx.Request().Context(), contextx.User(ctx).ID, name, source, version)
	if err == nil {
		if wantsNoteJSON(ctx) {
			return ctx.JSON(http.StatusOK, map[string]string{"version": saved})
		}
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAppearanceSnippetEdit, url.PathEscape(name)))
	}
	status := http.StatusUnprocessableEntity
	if errors.Is(err, services.ErrSnippetStale) {
		status = http.StatusConflict
	} else if !errors.Is(err, services.ErrCSS) {
		return themeError(err)
	}
	if wantsNoteJSON(ctx) {
		return ctx.JSON(status, map[string]any{"errors": map[string]string{"content": err.Error()}})
	}
	return h.renderSnippetEditor(ctx, name, source, version, err.Error(), status)
}

// SnippetRemove confirms on a page before disabling and deleting the account's file.
func (h *Appearance) SnippetRemove(ctx echo.Context) error {
	name := pathParam(ctx, paramName)
	service := h.snippets(ctx)
	list, err := service.List(ctx.Request().Context(), contextx.User(ctx).ID)
	if err != nil {
		return themeError(err)
	}
	if !slices.ContainsFunc(list, func(snippet services.Snippet) bool { return snippet.Name == name }) {
		return themeError(fs.ErrNotExist)
	}
	if ctx.FormValue(fieldConfirmed) == confirmedYes {
		if err := service.Remove(ctx.Request().Context(), contextx.User(ctx).ID, name); err != nil {
			return themeError(err)
		}
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAppearance))
	}
	asked := webcomponents.NewForm(address(ctx, routenames.SettingsAppearanceSnippetRemove, url.PathEscape(name)), contextx.CSRFToken(ctx), "Remove snippet").WithHidden(fieldConfirmed, confirmedYes).AsDanger().WithCancel("Keep it", address(ctx, routenames.SettingsAppearance))
	return h.renderThemePage(ctx, placeView{Heading: webcomponents.NewHeading("Remove snippet").WithTrail(webcomponents.NewTrail().Add("Appearance", address(ctx, routenames.SettingsAppearance)).Add("Remove snippet", address(ctx, routenames.SettingsAppearanceSnippetRemove, url.PathEscape(name)))), Body: []webcomponents.Part{{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage("Remove “"+name+"”?", "Its CSS file is deleted and removed from the enabled order.").WithVariant(webcomponents.MessageWarning)}, {Kind: webcomponents.KindForm, Component: asked}}}, http.StatusOK)
}

// Reload rereads files by returning to the uncached Appearance page.
func (h *Appearance) Reload(ctx echo.Context) error {
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAppearance))
}
