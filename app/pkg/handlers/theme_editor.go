package handlers

import (
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// Edit opens an owned stylesheet for editing, or a shipped or shared one read-only.
func (h *Appearance) Edit(ctx echo.Context) error {
	name := pathParam(ctx, paramName)
	theme, source, version, err := h.themes.Source(ctx.Request().Context(), contextx.User(ctx).UUID, name)
	if err != nil {
		return themeError(err)
	}
	return h.renderEditor(ctx, theme, source, version, "", http.StatusOK)
}

func (h *Appearance) renderEditor(ctx echo.Context, theme services.Theme, source, version, failed string, status int) error {
	save := ""
	if h.themes.Writable(contextx.User(ctx).UUID, theme) {
		save = address(ctx, routenames.SettingsAppearanceThemeSave, url.PathEscape(theme.Name))
	}
	return h.renderStylesheet(ctx, stylesheetEditor{ID: "theme", Name: theme.Name, Label: "theme.css", Source: source, Version: version, Done: address(ctx, routenames.SettingsAppearanceThemes), Save: save, Trail: webcomponents.NewTrail().Add("Settings", address(ctx, routenames.Settings)).Add("Appearance", address(ctx, routenames.SettingsAppearance)).Add("Themes", address(ctx, routenames.SettingsAppearanceThemes)).Add(theme.Name, address(ctx, routenames.SettingsAppearanceThemeEdit, url.PathEscape(theme.Name)))}, failed, status)
}

// Save keeps source verbatim after newline normalization, with a stale version answered as 409.
func (h *Appearance) Save(ctx echo.Context) error {
	owner := contextx.User(ctx)
	name := pathParam(ctx, paramName)
	theme, _, _, err := h.themes.Source(ctx.Request().Context(), owner.UUID, name)
	if err != nil {
		return themeError(err)
	}
	if !h.themes.Writable(owner.UUID, theme) {
		return themeError(fs.ErrNotExist)
	}
	version := ctx.FormValue("version")
	source := strings.ReplaceAll(strings.ReplaceAll(ctx.FormValue("content"), "\r\n", "\n"), "\r", "\n")
	saved, err := h.themes.Save(ctx.Request().Context(), owner.UUID, name, version, source)
	if err == nil {
		if wantsNoteJSON(ctx) {
			return ctx.JSON(http.StatusOK, map[string]string{"version": saved})
		}
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAppearanceThemeEdit, url.PathEscape(name)))
	}
	status := http.StatusUnprocessableEntity
	if errors.Is(err, services.ErrThemeStale) {
		status = http.StatusConflict
	} else if !errors.Is(err, services.ErrCSS) {
		return themeError(err)
	}
	if wantsNoteJSON(ctx) {
		return ctx.JSON(status, map[string]any{"errors": map[string]string{"content": err.Error()}})
	}
	return h.renderEditor(ctx, theme, source, version, err.Error(), status)
}

// stylesheetEditor supplies the existing Note and Editor components for a theme or a snippet.
type stylesheetEditor struct {
	ID, Name, Label, Source, Version, Done, Save string
	Trail                                        *webcomponents.Trail
}

func (h *Appearance) renderStylesheet(ctx echo.Context, sheet stylesheetEditor, failed string, status int) error {
	editor := webcomponents.NewEditor(sheet.ID+"-editor", "content", sheet.Label, sheet.Source, sheet.Version).WithLanguage("css")
	note := webcomponents.NewNote(sheet.ID, sheet.Name).AsStylesheet().AsEditing(editor).WithToggle(sheet.Done).WithTrail(sheet.Trail).WithErrors("", failed)
	if sheet.Save != "" {
		note.WithSave(sheet.Save, contextx.CSRFToken(ctx))
	} else {
		editor.AsReadOnly()
	}
	return h.renderThemePage(ctx, placeView{Heading: webcomponents.NewHeading(sheet.Name), Note: note}, status)
}
