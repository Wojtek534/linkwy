package handlers

import (
	"errors"
	"io/fs"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/form"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// quickForm keeps an empty font size distinct from a number outside the allowed range.
type quickForm struct {
	AccentColor   string `form:"accent_color" label:"Accent colour" validate:"max=32" placeholder:"Theme default" help:"A hexadecimal colour, such as #3e5fdd. Leave empty to use the theme."`
	FontInterface string `form:"font_interface" label:"Interface font" validate:"max=150" placeholder:"Theme default" help:"The name of a font installed on this device."`
	FontText      string `form:"font_text" label:"Text font" validate:"max=150" placeholder:"Theme default"`
	FontMonospace string `form:"font_monospace" label:"Monospace font" validate:"max=150" placeholder:"Theme default"`
	FontSize      string `form:"font_size" label:"Font size" kind:"number" help:"12 to 24 pixels. Leave empty to use the theme."`
}

// Appearance assembles the settings page and the user and admin theme screens from existing components.
type Appearance struct {
	shell      *shell
	appearance adapter.AppearanceRepository
	store      *services.AppearanceStore
	themes     *services.Themes
	shared     *services.Themes
	edition    domain.Edition
	icons      *services.IconPacks
	// install bounds an installed archive, and installMB is its cap as the forms say it.
	install   services.ZipLimits
	installMB int
}

func init() { Register(new(Appearance)) }

// Init takes the existing appearance core from the container.
func (h *Appearance) Init(c *services.Container) error {
	h.shell = newShell(c)
	h.appearance = c.Repository.AppearanceRepository
	h.store = c.Appearance
	h.themes = services.NewThemes(c.Appearance, false)
	h.shared = services.NewThemes(c.Appearance, true)
	h.edition = c.Config.Edition
	h.icons = c.IconPacks
	h.install = services.InstallLimits(c.Config.Upload.AppearanceBytes())
	h.installMB = c.Config.Upload.AppearanceMB
	return nil
}

// Routes returns each screen and action with its guard; only archive installs take the larger body cap.
func (h *Appearance) Routes() []Route {
	routes := []Route{
		{Method: http.MethodGet, Path: "/settings/appearance", Name: routenames.SettingsAppearance, Guard: GuardUser, Handler: h.Show},
		{Method: http.MethodPost, Path: "/settings/appearance/theme", Name: routenames.SettingsAppearanceTheme, Guard: GuardUser, Handler: h.Choose},
		{Method: http.MethodPost, Path: "/settings/appearance/note", Name: routenames.SettingsAppearanceNote, Guard: GuardUser, Handler: h.Note},
		{Method: http.MethodPost, Path: "/settings/appearance/note/reset", Name: routenames.SettingsAppearanceNoteReset, Guard: GuardUser, Handler: h.ResetNote},
		{Method: http.MethodPost, Path: "/settings/appearance/quick", Name: routenames.SettingsAppearanceQuick, Guard: GuardUser, Handler: h.Quick},
		{Method: http.MethodPost, Path: "/settings/appearance/quick/reset", Name: routenames.SettingsAppearanceQuickReset, Guard: GuardUser, Handler: h.Reset},
		{Method: http.MethodGet, Path: "/settings/appearance/themes", Name: routenames.SettingsAppearanceThemes, Guard: GuardUser, Handler: h.Manage},
		{Method: http.MethodPost, Path: "/settings/appearance/themes/install", Name: routenames.SettingsAppearanceThemeInstall, Guard: GuardUser, Upload: true, Handler: h.Install},
		{Method: http.MethodPost, Path: "/settings/appearance/themes", Name: routenames.SettingsAppearanceThemeCreate, Guard: GuardUser, Handler: h.Create},
		{Method: http.MethodPost, Path: "/settings/appearance/themes/:name/remove", Name: routenames.SettingsAppearanceThemeRemove, Guard: GuardUser, Handler: h.Remove},
		{Method: http.MethodGet, Path: "/settings/appearance/themes/:name/edit", Name: routenames.SettingsAppearanceThemeEdit, Guard: GuardUser, Handler: h.Edit},
		{Method: http.MethodPost, Path: "/settings/appearance/themes/:name/save", Name: routenames.SettingsAppearanceThemeSave, Guard: GuardUser, Stylesheet: true, Handler: h.Save},
	}
	if h.edition == domain.EditionServer {
		routes = append(routes,
			Route{Method: http.MethodGet, Path: "/admin/appearance/themes", Name: routenames.AdminAppearanceThemes, Guard: GuardAdmin, Handler: h.Manage},
			Route{Method: http.MethodPost, Path: "/admin/appearance/themes/install", Name: routenames.AdminAppearanceThemeInstall, Guard: GuardAdmin, Upload: true, Handler: h.Install},
			Route{Method: http.MethodPost, Path: "/admin/appearance/themes/:name/remove", Name: routenames.AdminAppearanceThemeRemove, Guard: GuardAdmin, Handler: h.Remove},
		)
	}
	routes = append(routes, h.snippetRoutes()...)
	return append(routes, h.iconRoutes()...)
}

// Show renders the account's mode, installed themes and five quick settings.
func (h *Appearance) Show(ctx echo.Context) error { return h.renderAppearance(ctx, nil, nil) }

func (h *Appearance) renderAppearance(ctx echo.Context, sent *quickForm, failed map[string]string, sentNotes ...*noteForm) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	owner := contextx.User(ctx)
	kept, err := h.appearance.GetAppearance(ctx.Request().Context(), owner.ID)
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	themes, err := h.themes.List(ctx.Request().Context(), owner.UUID)
	if err != nil {
		return themeError(err)
	}
	selected := domain.DefaultTheme
	for _, theme := range themes {
		if theme.Name == kept.Theme {
			selected = theme.Name
		}
	}
	choice := webcomponents.NewThemeSelect("appearance-theme", "Theme", address(ctx, routenames.SettingsAppearanceTheme), "theme", contextx.CSRFToken(ctx)).WithHelp("Themes change the colours of Linkwy. Quick settings apply over them.")
	newThemes := []string{
		"C Plus Plus Themes", "GitHub Theme", "One Dark Pro",
		"Material Theme", "Ayu", "Winter is Coming", "Night Owl", "Linkwy Zed",
		"Tokyo Night", "Kanagawa Wave", "Cobalt2",
		"Flexoki Paper", "Horizon", "Vesper",
		"Bluloco Light", "Panda Theme", "Darcula", //nolint:misspell // Darcula is the theme's proper name.
	}
	for _, theme := range themes {
		choice.Options = append(choice.Options, webcomponents.ThemeOption{
			Name: theme.Name, Current: theme.Name == selected,
			New: theme.Scope.Shipped() && slices.Contains(newThemes, theme.Name),
		})
	}
	values := quickForm{AccentColor: kept.AccentColor, FontInterface: kept.FontInterface, FontText: kept.FontText, FontMonospace: kept.FontMonospace}
	if kept.FontSize != nil {
		values.FontSize = strconv.Itoa(*kept.FontSize)
	}
	if sent != nil {
		values = *sent
	}
	quick, err := webcomponents.NewForm(address(ctx, routenames.SettingsAppearanceQuick), contextx.CSRFToken(ctx), "Save quick settings").From(values, failed, nil)
	if err != nil {
		return domain.NewInternalError(err)
	}
	mode := webcomponents.NewSection("appearance-mode", "Mode").Add(webcomponents.KindModeControl, webcomponents.NewModeControl("appearance-mode-choice", string(kept.Mode)).AsThumbnails().WithSave(address(ctx, routenames.SettingsAppearanceMode), contextx.CSRFToken(ctx)))
	theme := webcomponents.NewSection("appearance-themes", "Theme").Add(webcomponents.KindThemeSelect, choice.WithManage("Manage themes", address(ctx, routenames.SettingsAppearanceThemes)))
	quickSection := webcomponents.NewSection("appearance-quick", "Quick settings").WithText("Override the theme on this account. Empty values keep the theme's defaults.").Add(webcomponents.KindForm, quick).Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.SettingsAppearanceQuickReset), contextx.CSRFToken(ctx), "Reset to default"))
	notes, err := h.noteSection(ctx, noteOf(kept), failed, sentNotes...)
	if err != nil {
		return err
	}
	snippets, err := h.snippetSection(ctx, failed)
	if err != nil {
		return err
	}
	icons, err := h.iconSection(ctx, failed)
	if err != nil {
		return err
	}
	return h.shell.renderStatus(ctx, lib, placeView{Heading: webcomponents.NewHeading("Appearance"), Tabs: settingsTabs(ctx, routenames.SettingsAppearance), Swatches: len(themes) > 1, Body: []webcomponents.Part{{Kind: webcomponents.KindSection, Component: mode}, {Kind: webcomponents.KindSection, Component: theme}, {Kind: webcomponents.KindSection, Component: quickSection}, {Kind: webcomponents.KindSection, Component: notes}, {Kind: webcomponents.KindSection, Component: snippets}, {Kind: webcomponents.KindSection, Component: icons}}}, statusOf(failed))
}

// Choose finds a theme in this account's scopes before keeping its name.
func (h *Appearance) Choose(ctx echo.Context) error {
	name := ctx.FormValue("theme")
	if name != domain.DefaultTheme {
		if _, ok := h.store.Find(contextx.User(ctx).UUID, services.AppearanceThemes, name); !ok {
			return domain.NewNotFoundError("theme")
		}
	}
	if _, _, _, err := h.themes.Source(ctx.Request().Context(), contextx.User(ctx).UUID, name); err != nil {
		if errors.Is(err, services.ErrAppearanceTooLarge) {
			return domain.NewValidationError("The theme's stylesheet is too large to use. Remove it or reduce its size in an outside editor.")
		}
		return themeError(err)
	}
	if err := h.appearance.SetTheme(ctx.Request().Context(), contextx.User(ctx).ID, name); err != nil {
		return domain.NewDatabaseError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAppearance))
}

// Quick checks each field before saving the five values together for the account.
func (h *Appearance) Quick(ctx echo.Context) error {
	var values quickForm
	submitted, err := form.Submit(ctx, &values)
	if err != nil {
		return domain.NewValidationError("The quick settings could not be read.")
	}
	failed := submitted.Errors()
	params := domain.AppearanceParams{AccentColor: values.AccentColor, FontInterface: values.FontInterface, FontText: values.FontText, FontMonospace: values.FontMonospace}
	for _, field := range []struct {
		name   string
		params domain.AppearanceParams
	}{
		{"accent_color", domain.AppearanceParams{AccentColor: values.AccentColor}},
		{"font_interface", domain.AppearanceParams{FontInterface: values.FontInterface}},
		{"font_text", domain.AppearanceParams{FontText: values.FontText}},
		{"font_monospace", domain.AppearanceParams{FontMonospace: values.FontMonospace}},
	} {
		if err := field.params.Validate(); err != nil {
			failed[field.name] = err.Error()
		}
	}
	if values.FontSize != "" {
		size, err := strconv.Atoi(values.FontSize)
		if err != nil || size < domain.FontSizeMin || size > domain.FontSizeMax {
			failed["font_size"] = domain.ErrFontSize.Error()
		} else {
			params.FontSize = size
		}
	}
	if len(failed) > 0 {
		return h.renderAppearance(ctx, &values, failed)
	}
	if err := h.appearance.SetQuick(ctx.Request().Context(), contextx.User(ctx).ID, params); err != nil {
		return domain.NewDatabaseError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAppearance))
}

// Reset clears all five quick settings in one write.
func (h *Appearance) Reset(ctx echo.Context) error {
	if err := h.appearance.SetQuick(ctx.Request().Context(), contextx.User(ctx).ID, domain.AppearanceParams{}); err != nil {
		return domain.NewDatabaseError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAppearance))
}

func themeError(err error) error {
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, services.ErrAppearanceName) {
		return domain.NewNotFoundError("theme")
	}
	return domain.NewInternalError(err)
}

// adminThemes depends only on the guarded route's pattern, never on a submitted field.
func adminThemes(ctx echo.Context) bool { return strings.HasPrefix(ctx.Path(), "/admin/") }

func (h *Appearance) themeService(ctx echo.Context) *services.Themes {
	if adminThemes(ctx) {
		return h.shared
	}
	return h.themes
}

// noteForm is the four fixed choices, kept separate from quick settings.
type noteForm struct {
	Width    domain.NoteWidth    `form:"note_width" label:"Column width" kind:"select"`
	Spacing  domain.NoteSpacing  `form:"note_spacing" label:"Line spacing" kind:"select"`
	Headings domain.NoteHeadings `form:"note_headings" label:"Headings" kind:"select"`
	Code     domain.NoteCode     `form:"note_code" label:"Code blocks" kind:"select"`
}

func (h *Appearance) noteSection(ctx echo.Context, kept domain.NoteDisplay, failed map[string]string, sent ...*noteForm) (*webcomponents.Section, error) {
	options := map[string][]webcomponents.Option{}
	for _, group := range []struct {
		name   string
		values []string
		start  string
	}{
		{"note_width", domain.Values(domain.NoteWidths), "Normal"},
		{"note_spacing", domain.Values(domain.NoteSpacings), "Normal"},
		{"note_headings", domain.Values(domain.NoteHeadingSizes), "Normal"},
		{"note_code", domain.Values(domain.NoteCodeStyles), "Framed"},
	} {
		for _, value := range group.values {
			label := group.start
			if value != "" {
				label = strings.ToUpper(value[:1]) + value[1:]
			}
			options[group.name] = append(options[group.name], webcomponents.Option{Value: value, Label: label})
		}
	}
	values := noteForm{kept.Width, kept.Spacing, kept.Headings, kept.Code}
	if len(sent) > 0 {
		values = *sent[0]
	}
	choices, err := webcomponents.NewForm(address(ctx, routenames.SettingsAppearanceNote), contextx.CSRFToken(ctx), "Save note settings").From(values, failed, options)
	if err != nil {
		return nil, domain.NewInternalError(err)
	}
	sample, err := services.RenderMarkdown("## A place for ideas\n\nKeep a thought, then give it room to grow. These choices change how your notes look.\n\n### A small example\n\n```go\nmessage := \"Hello, Linkwy\"\n```")
	if err != nil {
		return nil, domain.NewInternalError(err)
	}
	choices.Add(webcomponents.KindMarkdown, webcomponents.NewMarkdown(sample.HTML))
	return webcomponents.NewSection("appearance-notes", "Notes").WithText("Choose how notes look in reading, editing and Read. The sample previews your choices before you save.").Add(webcomponents.KindForm, choices).Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.SettingsAppearanceNoteReset), contextx.CSRFToken(ctx), "Reset to default")), nil
}

// Note validates all four choices before keeping them together for this account.
func (h *Appearance) Note(ctx echo.Context) error {
	var values noteForm
	if _, err := form.Submit(ctx, &values); err != nil {
		return domain.NewValidationError("The note settings could not be read.")
	}
	chosen := domain.NoteDisplay{Width: values.Width, Spacing: values.Spacing, Headings: values.Headings, Code: values.Code}
	failed := map[string]string{}
	for _, field := range []struct {
		name    string
		display domain.NoteDisplay
	}{
		{"note_width", domain.NoteDisplay{Width: chosen.Width}},
		{"note_spacing", domain.NoteDisplay{Spacing: chosen.Spacing}},
		{"note_headings", domain.NoteDisplay{Headings: chosen.Headings}},
		{"note_code", domain.NoteDisplay{Code: chosen.Code}},
	} {
		if err := field.display.Validate(); err != nil {
			failed[field.name] = err.Error()
		}
	}
	if len(failed) > 0 {
		return h.renderAppearance(ctx, nil, failed, &values)
	}
	if err := h.appearance.SetNote(ctx.Request().Context(), contextx.User(ctx).ID, chosen); err != nil {
		return domain.NewDatabaseError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAppearance))
}

// ResetNote restores the four starts without changing the account's other settings.
func (h *Appearance) ResetNote(ctx echo.Context) error {
	if err := h.appearance.SetNote(ctx.Request().Context(), contextx.User(ctx).ID, domain.NoteDisplay{}); err != nil {
		return domain.NewDatabaseError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAppearance))
}
