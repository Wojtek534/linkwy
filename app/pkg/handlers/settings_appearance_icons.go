package handlers

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"strconv"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

func (h *Appearance) iconRoutes() []Route {
	routes := []Route{
		{Method: http.MethodPost, Path: "/settings/appearance/icons/pack", Name: routenames.SettingsAppearanceIconPack, Guard: GuardUser, Handler: h.ChooseIconPack},
		{Method: http.MethodPost, Path: "/settings/appearance/icons/install", Name: routenames.SettingsAppearanceIconInstall, Guard: GuardUser, Upload: true, Handler: h.InstallIconPack},
		{Method: http.MethodPost, Path: "/settings/appearance/icons/:name/remove", Name: routenames.SettingsAppearanceIconRemove, Guard: GuardUser, Handler: h.RemoveIconPack},
	}
	if h.edition == domain.EditionServer {
		routes = append(routes,
			Route{Method: http.MethodGet, Path: "/admin/appearance/icons", Name: routenames.AdminAppearanceIcons, Guard: GuardAdmin, Handler: h.SharedIcons},
			Route{Method: http.MethodPost, Path: "/admin/appearance/icons/pack", Name: routenames.AdminAppearanceIconPack, Guard: GuardAdmin, Handler: h.ChooseIconPack},
			Route{Method: http.MethodPost, Path: "/admin/appearance/icons/install", Name: routenames.AdminAppearanceIconInstall, Guard: GuardAdmin, Upload: true, Handler: h.InstallIconPack},
			Route{Method: http.MethodPost, Path: "/admin/appearance/icons/:name/remove", Name: routenames.AdminAppearanceIconRemove, Guard: GuardAdmin, Handler: h.RemoveIconPack},
		)
	}
	return routes
}

func iconRoute(ctx echo.Context, own, shared string) string {
	if adminThemes(ctx) {
		return shared
	}
	return own
}
func iconListRoute(ctx echo.Context) string {
	return iconRoute(ctx, routenames.SettingsAppearance, routenames.AdminAppearanceIcons)
}
func iconPackRoute(ctx echo.Context) string {
	return iconRoute(ctx, routenames.SettingsAppearanceIconPack, routenames.AdminAppearanceIconPack)
}
func iconInstallRoute(ctx echo.Context) string {
	return iconRoute(ctx, routenames.SettingsAppearanceIconInstall, routenames.AdminAppearanceIconInstall)
}
func iconRemoveRoute(ctx echo.Context) string {
	return iconRoute(ctx, routenames.SettingsAppearanceIconRemove, routenames.AdminAppearanceIconRemove)
}

func (h *Appearance) iconScope(ctx echo.Context) services.AppearanceScope {
	if adminThemes(ctx) {
		return h.store.Shared()
	}
	return h.store.Own(contextx.User(ctx).UUID)
}

func (h *Appearance) iconSection(ctx echo.Context, failed map[string]string) (*webcomponents.Section, error) {
	owner := contextx.User(ctx)
	kept, err := h.appearance.GetAppearance(ctx.Request().Context(), owner.ID)
	if err != nil {
		return nil, domain.NewDatabaseError(err)
	}
	user := owner.UUID
	if adminThemes(ctx) {
		user = uuid.Nil
	}
	packs := h.icons.List(user)
	visible := packs
	if adminThemes(ctx) {
		visible = h.icons.List(owner.UUID)
	}
	options := []webcomponents.Option{{Value: domain.DefaultIconPack, Label: "Linkwy"}}
	selected := domain.DefaultIconPack
	table := webcomponents.NewTable("Installed icon packs").AddColumn("Name").AddColumn("Version").AddColumn("Author").AddNumeric("Drawings").AddColumn("Source").AddActions("Actions")
	for _, pack := range visible {
		name := pack.Manifest.Name
		options = append(options, webcomponents.Option{Value: name, Label: name})
		if name == kept.IconPack {
			selected = name
		}
	}
	for _, pack := range packs {
		name := pack.Manifest.Name
		source := "Your own"
		if pack.Scope.Shared() && h.edition == domain.EditionServer {
			source = "Shared"
		}
		cell := webcomponents.MutedCell("Read only")
		if pack.Scope == h.iconScope(ctx) {
			menu := webcomponents.NewMenu(contextx.CSRFToken(ctx)).AddDanger("Remove icon pack", address(ctx, iconRemoveRoute(ctx), url.PathEscape(name)), "trash")
			cell = webcomponents.PartCell(webcomponents.KindDropdown, webcomponents.NewDropdown(webcomponents.NewButton("Actions for "+name).AsSquare("ellipsis-horizontal"), menu))
		}
		table.AddRow(webcomponents.TextCell(name), webcomponents.TextCell(pack.Manifest.Version), webcomponents.TextCell(pack.Manifest.Author), webcomponents.TextCell(strconv.Itoa(pack.Drawings)), webcomponents.MutedCell(source), cell)
	}
	values := struct {
		Pack string `form:"pack" label:"Icon pack" kind:"select" validate:"required"`
	}{Pack: selected}
	choose, err := webcomponents.NewForm(address(ctx, iconPackRoute(ctx)), contextx.CSRFToken(ctx), "Use icon pack").From(values, nil, map[string][]webcomponents.Option{"pack": options})
	if err != nil {
		return nil, domain.NewInternalError(err)
	}
	upload := webcomponents.NewForm(address(ctx, iconInstallRoute(ctx)), contextx.CSRFToken(ctx), "Install icon pack").Add(webcomponents.KindFileUpload, webcomponents.NewFileUpload(webcomponents.NewField("archive", "Icon pack archive").WithHelp(fmt.Sprintf("A .zip with manifest.json and SVG drawings; %d MB at most.", h.installMB)).WithError(failed["icon_archive"]), ".zip"))
	section := webcomponents.NewSection("appearance-icons", "Icons").WithText("The pack in use draws the interface. An object can use a drawing from any installed pack.").Add(webcomponents.KindForm, choose)
	if len(packs) > 0 {
		section.Add(webcomponents.KindTable, table)
	}
	section.Add(webcomponents.KindForm, upload)
	folder := webcomponents.NewKeyValue().AtMeasure().AddControl("Icons folder", "Add icon packs here with your own editor.", webcomponents.KindClipboard, webcomponents.NewClipboard("Copy folder path", h.store.Dir(h.iconScope(ctx), services.AppearanceIcons)).WithValueShown())
	section.Add(webcomponents.KindKeyValue, folder)
	if !adminThemes(ctx) && owner.UserRole == domain.UserRoleAdmin && h.edition == domain.EditionServer {
		section.Add(webcomponents.KindLink, webcomponents.NewLink("Manage shared icon packs", address(ctx, routenames.AdminAppearanceIcons)))
	}
	return section, nil
}

// SharedIcons renders the guarded shared-folder manager.
func (h *Appearance) SharedIcons(ctx echo.Context) error { return h.renderIcons(ctx, nil) }

func (h *Appearance) renderIcons(ctx echo.Context, failed map[string]string) error {
	if !adminThemes(ctx) {
		return h.renderAppearance(ctx, nil, failed)
	}
	section, err := h.iconSection(ctx, failed)
	if err != nil {
		return err
	}
	return h.renderThemePage(ctx, placeView{Heading: webcomponents.NewHeading("Shared icon packs"), Body: []webcomponents.Part{{Kind: webcomponents.KindSection, Component: section}}}, statusOf(failed))
}

// ChooseIconPack sets only this account's pack, after checking its visible installed packs.
func (h *Appearance) ChooseIconPack(ctx echo.Context) error {
	name := ctx.FormValue("pack")
	found := name == domain.DefaultIconPack
	for _, pack := range h.icons.List(contextx.User(ctx).UUID) {
		if pack.Manifest.Name == name {
			found = true
		}
	}
	if !found {
		return domain.NewNotFoundError("icon pack")
	}
	if err := h.appearance.SetIconPack(ctx.Request().Context(), contextx.User(ctx).ID, name); err != nil {
		return domain.NewDatabaseError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, iconListRoute(ctx)))
}

// InstallIconPack passes the archive to the signed reader and cleaner before writing any drawing.
func (h *Appearance) InstallIconPack(ctx echo.Context) error {
	header, err := ctx.FormFile("archive")
	if ctx.Request().MultipartForm != nil {
		defer func() {
			if err := ctx.Request().MultipartForm.RemoveAll(); err != nil {
				logx.Ctx(ctx).Warn("temporary icon upload could not be removed", logx.Err(err))
			}
		}()
	}
	if err != nil {
		return h.renderIcons(ctx, map[string]string{"icon_archive": "Choose a .zip icon pack archive."})
	}
	file, err := header.Open()
	if err != nil {
		return domain.NewInternalError(err)
	}
	defer file.Close()
	entries, err := services.ReadZip(file, header.Size, h.install)
	var manifest services.Manifest
	if err == nil {
		manifest, err = h.icons.Install(contextx.User(ctx).UUID, h.iconScope(ctx), entries)
	}
	if err != nil {
		if themeInputError(err) || errors.Is(err, services.ErrIconPack) {
			return h.renderIcons(ctx, map[string]string{"icon_archive": err.Error()})
		}
		return domain.NewInternalError(err)
	}
	sharedChange(ctx, "an icon pack was installed for everyone", manifest.Name)
	return ctx.Redirect(http.StatusSeeOther, address(ctx, iconListRoute(ctx)))
}

// RemoveIconPack asks first, then removes only a pack in this route's writable folder.
func (h *Appearance) RemoveIconPack(ctx echo.Context) error {
	name := pathParam(ctx, paramName)
	scope := h.iconScope(ctx)
	if _, err := h.store.ReadManifest(scope, services.AppearanceIcons, name); err != nil {
		return iconPackError(err)
	}
	if ctx.FormValue(fieldConfirmed) == confirmedYes {
		if err := h.icons.Remove(scope, name); err != nil {
			return iconPackError(err)
		}
		sharedChange(ctx, "an icon pack was removed for everyone", name)
		// The account that removed the pack no longer names it: a pack of that name installed later is in
		// use only once it is chosen. Another account that named a shared pack draws with Linkwy's own.
		owner := contextx.User(ctx)
		kept, err := h.appearance.GetAppearance(ctx.Request().Context(), owner.ID)
		if err != nil {
			return domain.NewDatabaseError(err)
		}
		if kept.IconPack == name {
			if err := h.appearance.SetIconPack(ctx.Request().Context(), owner.ID, domain.DefaultIconPack); err != nil {
				return domain.NewDatabaseError(err)
			}
		}
		return ctx.Redirect(http.StatusSeeOther, address(ctx, iconListRoute(ctx)))
	}
	asked := webcomponents.NewForm(address(ctx, iconRemoveRoute(ctx), url.PathEscape(name)), contextx.CSRFToken(ctx), "Remove icon pack").WithHidden(fieldConfirmed, confirmedYes).AsDanger().WithCancel("Keep it", address(ctx, iconListRoute(ctx)))
	return h.renderThemePage(ctx, placeView{Heading: webcomponents.NewHeading("Remove icon pack"), Body: []webcomponents.Part{
		{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage("Remove “"+name+"”?", "Its files are deleted. Missing drawings return to Linkwy's icons.").WithVariant(webcomponents.MessageWarning)},
		{Kind: webcomponents.KindForm, Component: asked},
	}}, http.StatusOK)
}

func iconPackError(err error) error {
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, services.ErrAppearanceName) || errors.Is(err, services.ErrAppearanceReadOnly) || errors.Is(err, services.ErrManifest) {
		return domain.NewNotFoundError("icon pack")
	}
	return domain.NewInternalError(err)
}
