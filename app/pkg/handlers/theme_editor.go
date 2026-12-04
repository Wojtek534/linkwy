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
	editor := webcomponents.NewEditor("theme-editor", "content", "theme.css", source, version).WithLanguage("css")
	note := webcomponents.NewNote("theme", theme.Name).AsStylesheet().AsEditing(editor).WithToggle(address(ctx, routenames.SettingsAppearanceThemes)).WithTrail(webcomponents.NewTrail().Add("Settings", address(ctx, routenames.Settings)).Add("Appearance", address(ctx, routenames.SettingsAppearance)).Add("Themes", address(ctx, routenames.SettingsAppearanceThemes)).Add(theme.Name, address(ctx, routenames.SettingsAppearanceThemeEdit, url.PathEscape(theme.Name)))).WithErrors("", failed)
	if h.themes.Writable(contextx.User(ctx).UUID, theme) {
		note.WithSave(address(ctx, routenames.SettingsAppearanceThemeSave, url.PathEscape(theme.Name)), contextx.CSRFToken(ctx))
	} else {
		editor.AsReadOnly()
	}
	return h.renderThemePage(ctx, placeView{Heading: webcomponents.NewHeading(theme.Name), Note: note}, status)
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
