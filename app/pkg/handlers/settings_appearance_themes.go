package handlers

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/form"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// themeNameForm is the one field that starts a theme; the store checks its characters and byte limit too.
type themeNameForm struct {
	Name string `form:"name" label:"Name" validate:"required,max=150" help:"Letters, digits, spaces, dots, underscores and hyphens; 150 bytes at most."`
}

// Manage lists themes, with the install and create forms below them.
func (h *Appearance) Manage(ctx echo.Context) error { return h.renderManage(ctx, "", nil) }

func themeListRoute(ctx echo.Context) string {
	if adminThemes(ctx) {
		return routenames.AdminAppearanceThemes
	}
	return routenames.SettingsAppearanceThemes
}

func themeInstallRoute(ctx echo.Context) string {
	if adminThemes(ctx) {
		return routenames.AdminAppearanceThemeInstall
	}
	return routenames.SettingsAppearanceThemeInstall
}

func themeRemoveRoute(ctx echo.Context) string {
	if adminThemes(ctx) {
		return routenames.AdminAppearanceThemeRemove
	}
	return routenames.SettingsAppearanceThemeRemove
}

func (h *Appearance) renderManage(ctx echo.Context, name string, failed map[string]string) error {
	owner := contextx.User(ctx)
	service := h.themeService(ctx)
	themes, err := service.List(ctx.Request().Context(), owner.UUID)
	if err != nil {
		return themeError(err)
	}
	heading := webcomponents.NewHeading("Manage themes").WithCount(nounCount(len(themes), "theme")).WithTrail(webcomponents.NewTrail().Add("Settings", address(ctx, routenames.Settings)).Add("Appearance", address(ctx, routenames.SettingsAppearance)).Add("Manage themes", address(ctx, routenames.SettingsAppearanceThemes)))
	table := webcomponents.NewTable("Installed themes, shipped first, then shared and your own; by name within each group").AddColumn("Swatch").AddColumn("Name").AddColumn("Version").AddColumn("Author").AddColumn("Source").AddActions("Actions")
	for _, theme := range themes {
		source := "Your own"
		if theme.Scope.Shipped() {
			source = "Shipped"
		} else if theme.Scope.Shared() {
			source = "Shared"
			if h.edition == domain.EditionDesktop {
				source = "Your own"
			}
		}
		menu := webcomponents.NewMenu(contextx.CSRFToken(ctx)).AddLink("View CSS", address(ctx, routenames.SettingsAppearanceThemeEdit, url.PathEscape(theme.Name)), "edit")
		if service.Writable(owner.UUID, theme) {
			if !adminThemes(ctx) {
				menu.Items[0].Label = "Edit CSS"
			}
			menu.AddDanger("Remove theme", address(ctx, themeRemoveRoute(ctx), url.PathEscape(theme.Name)), "trash")
		}
		table.AddRow(webcomponents.PartCell(webcomponents.KindSwatch, webcomponents.NewSwatch(theme.Name)), webcomponents.TextCell(theme.Name), webcomponents.TextCell(theme.Version), webcomponents.TextCell(theme.Author), webcomponents.MutedCell(source), webcomponents.PartCell(webcomponents.KindDropdown, webcomponents.NewDropdown(webcomponents.NewButton("Actions for "+theme.Name).AsSquare("ellipsis-horizontal"), menu)))
	}
	upload := webcomponents.NewForm(address(ctx, themeInstallRoute(ctx)), contextx.CSRFToken(ctx), "Install theme").Add(webcomponents.KindFileUpload, webcomponents.NewFileUpload(webcomponents.NewField("archive", "Theme archive").WithHelp(fmt.Sprintf("A .zip with manifest.json and theme.css; %d MB at most.", h.installMB)).WithError(failed["archive"]), ".zip"))
	scope := h.store.Own(owner.UUID)
	if adminThemes(ctx) {
		scope = h.store.Shared()
		heading = webcomponents.NewHeading("Shared themes").WithCount(nounCount(len(themes), "theme")).WithTrail(webcomponents.NewTrail().Add("Admin", address(ctx, routenames.Admin)).Add("Shared themes", address(ctx, routenames.AdminAppearanceThemes)))
	}
	folder := webcomponents.NewKeyValue().AtMeasure().AddControl("Themes folder", "Add or edit theme folders here with your own editor.", webcomponents.KindClipboard, webcomponents.NewClipboard("Copy folder path", h.store.Dir(scope, services.AppearanceThemes)).WithValueShown())
	view := placeView{Heading: heading, Swatches: true, Body: []webcomponents.Part{
		{Kind: webcomponents.KindTable, Component: table},
		{Kind: webcomponents.KindSection, Component: webcomponents.NewSection("theme-install", "Install theme").Add(webcomponents.KindForm, upload)},
	}}
	if !adminThemes(ctx) {
		create, err := webcomponents.NewForm(address(ctx, routenames.SettingsAppearanceThemeCreate), contextx.CSRFToken(ctx), "Create theme").From(themeNameForm{Name: name}, failed, nil)
		if err != nil {
			return domain.NewInternalError(err)
		}
		view.Tabs = settingsTabs(ctx, routenames.SettingsAppearance)
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindSection, Component: webcomponents.NewSection("theme-create", "Create theme").WithText("Start with Linkwy's colours, then edit the CSS.").Add(webcomponents.KindForm, create)})
	}
	view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindKeyValue, Component: folder})
	return h.renderThemePage(ctx, view, statusOf(failed))
}

func (h *Appearance) renderThemePage(ctx echo.Context, view placeView, status int) error {
	if adminThemes(ctx) {
		view.status = status
		return h.shell.renderAdmin(ctx, view)
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	return h.shell.renderStatus(ctx, lib, view, status)
}

// Install sends the uploaded bytes through the signed archive reader before the theme service sees them.
func (h *Appearance) Install(ctx echo.Context) error {
	header, err := ctx.FormFile("archive")
	if ctx.Request().MultipartForm != nil {
		defer func() {
			if err := ctx.Request().MultipartForm.RemoveAll(); err != nil {
				logx.Ctx(ctx).Warn("temporary theme upload could not be removed", logx.Err(err))
			}
		}()
	}
	if err != nil {
		return h.renderManage(ctx, "", map[string]string{"archive": "Choose a .zip theme archive."})
	}
	file, err := header.Open()
	if err != nil {
		return domain.NewInternalError(err)
	}
	defer file.Close()
	entries, err := services.ReadZip(file, header.Size, h.install)
	var installed string
	if err == nil {
		installed, err = h.themeService(ctx).Install(ctx.Request().Context(), contextx.User(ctx).UUID, entries)
	}
	if err != nil {
		if themeInputError(err) {
			return h.renderManage(ctx, "", map[string]string{"archive": err.Error()})
		}
		return themeError(err)
	}
	sharedChange(ctx, "a theme was installed for everyone", installed)
	return ctx.Redirect(http.StatusSeeOther, address(ctx, themeListRoute(ctx)))
}

// sharedChange writes the line of an admin's change to what every account may load: what was done, to
// which theme or pack, and by whom. A change to an account's own files writes none.
func sharedChange(ctx echo.Context, done, name string) {
	if !adminThemes(ctx) {
		return
	}
	logx.Ctx(ctx).Info(done, "name", name, "admin", contextx.User(ctx).UUID.String())
}

func themeInputError(err error) bool {
	for _, known := range []error{services.ErrZip, services.ErrManifest, services.ErrCSS, services.ErrAppearanceName, services.ErrThemeInstall, services.ErrThemeExists, services.ErrAppearanceTooLarge} {
		if errors.Is(err, known) {
			return true
		}
	}
	return false
}

// Create checks the name, creates the folder and opens the new stylesheet for editing.
func (h *Appearance) Create(ctx echo.Context) error {
	var values themeNameForm
	submitted, err := form.Submit(ctx, &values)
	if err != nil {
		return domain.NewValidationError("The name could not be read.")
	}
	if !submitted.Valid() {
		return h.renderManage(ctx, values.Name, submitted.Errors())
	}
	name, err := h.themes.Create(ctx.Request().Context(), contextx.User(ctx).UUID, values.Name)
	if err != nil {
		if themeInputError(err) {
			return h.renderManage(ctx, values.Name, map[string]string{"name": err.Error()})
		}
		return themeError(err)
	}
	if err := h.appearance.SetTheme(ctx.Request().Context(), contextx.User(ctx).ID, name); err != nil {
		return domain.NewDatabaseError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAppearanceThemeEdit, url.PathEscape(name)))
}

// Remove first asks on a separate page; confirmation can remove only this handler's writable scope.
func (h *Appearance) Remove(ctx echo.Context) error {
	name := pathParam(ctx, paramName)
	service := h.themeService(ctx)
	owner := contextx.User(ctx)
	theme, err := service.Find(ctx.Request().Context(), owner.UUID, name)
	if err != nil {
		return themeError(err)
	}
	if !service.Writable(owner.UUID, theme) {
		return themeError(fs.ErrNotExist)
	}
	if ctx.FormValue(fieldConfirmed) == confirmedYes {
		if err := service.Remove(ctx.Request().Context(), owner.UUID, name); err != nil {
			return themeError(err)
		}
		sharedChange(ctx, "a theme was removed for everyone", name)
		if !adminThemes(ctx) {
			kept, err := h.appearance.GetAppearance(ctx.Request().Context(), owner.ID)
			if err != nil {
				return domain.NewDatabaseError(err)
			}
			if kept.Theme == name {
				if err := h.appearance.SetTheme(ctx.Request().Context(), owner.ID, domain.DefaultTheme); err != nil {
					return domain.NewDatabaseError(err)
				}
			}
		}
		return ctx.Redirect(http.StatusSeeOther, address(ctx, themeListRoute(ctx)))
	}
	asked := webcomponents.NewForm(address(ctx, themeRemoveRoute(ctx), url.PathEscape(name)), contextx.CSRFToken(ctx), "Remove theme").WithHidden(fieldConfirmed, confirmedYes).AsDanger().WithCancel("Keep it", address(ctx, themeListRoute(ctx)))
	view := placeView{Heading: webcomponents.NewHeading("Remove theme").WithTrail(webcomponents.NewTrail().Add("Themes", address(ctx, themeListRoute(ctx))).Add("Remove theme", address(ctx, themeRemoveRoute(ctx), url.PathEscape(name)))), Body: []webcomponents.Part{
		{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage("Remove “"+name+"”?", "Its files are deleted. Accounts using it return to Linkwy's colours.").WithVariant(webcomponents.MessageWarning)},
		{Kind: webcomponents.KindForm, Component: asked},
	}}
	return h.renderThemePage(ctx, view, http.StatusOK)
}
