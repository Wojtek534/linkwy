package handlers

import (
	"net/http"
	"slices"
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

const (
	fieldRemoveKey    = "remove_key"
	titleServices     = "Services"
	messageNoServices = "Those settings could not be read"
)

// servicesForm is what the Services page sets: the two outside services a user may switch on. The key is
// never sent back to the page — the page says only whether one is kept.
type servicesForm struct {
	UseIconService  bool   `form:"use_icon_service" kind:"switch" label:"Ask the icon service" help:"Where a site gives no icon of its own, ask Google's icon service for one. It learns the site's name, and nothing else."`
	SafeBrowsingKey string `form:"safe_browsing_key" kind:"password" label:"Safe Browsing key" validate:"max=200" help:"Your own Google Safe Browsing API key. With one, each address you save is first checked against Google's list of harmful sites; sites on the list of trusted sites are not sent. Leave empty to keep what is set." autocomplete:"off"`
	RemoveKey       bool   `form:"remove_key" label:"Remove the key that is kept"`
}

// Services serves the page of Settings that sets the outside services Linkwy may ask on its user's behalf.
type Services struct {
	edition  domain.Edition
	shell    *shell
	settings adapter.UserSettingRepository
	secrets  *services.SecretBox
}

func init() {
	Register(new(Services))
}

// Init takes what the handler needs from the container.
func (h *Services) Init(c *services.Container) error {
	h.edition = c.Config.Edition
	h.shell = newShell(c)
	h.settings = c.Repository.UserSettingRepository
	h.secrets = c.Secrets
	return nil
}

// Routes returns the handler's rows of the route table.
func (h *Services) Routes() []Route {
	return []Route{
		{Method: http.MethodGet, Path: "/settings/services", Name: routenames.SettingsServices, Guard: GuardUser, Handler: h.Show},
		{Method: http.MethodPost, Path: "/settings/services", Name: routenames.SettingsServicesSave, Guard: GuardUser, Handler: h.Save},
	}
}

// Show renders the page with what is set.
func (h *Services) Show(ctx echo.Context) error {
	return h.renderPage(ctx, nil, nil)
}

// Save keeps what the page sent — the switch, and a key where one was typed, sealed before it is stored — and
// leads back to the page.
func (h *Services) Save(ctx echo.Context) error {
	var sent servicesForm
	submission, err := form.Submit(ctx, &sent)
	if err != nil {
		return domain.NewValidationError(messageNoServices)
	}
	if !submission.Valid() {
		return h.renderPage(ctx, &sent, submission.Errors())
	}
	owner := contextx.User(ctx).ID
	if err := h.settings.SetIconService(ctx.Request().Context(), owner, sent.UseIconService); err != nil {
		return domain.NewDatabaseError(err)
	}
	key := strings.TrimSpace(sent.SafeBrowsingKey)
	switch {
	case sent.RemoveKey:
		if err := h.settings.SetSafeBrowsingKey(ctx.Request().Context(), owner, nil); err != nil {
			return domain.NewDatabaseError(err)
		}
	case key != "":
		sealed, err := h.secrets.Seal(key)
		if err != nil {
			return domain.NewInternalError(err)
		}
		if err := h.settings.SetSafeBrowsingKey(ctx.Request().Context(), owner, sealed); err != nil {
			return domain.NewDatabaseError(err)
		}
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsServices))
}

// renderPage prints the page: whether a key is kept, then the form — as it was sent where something in it was
// wrong, and otherwise as it is set. The key's own field is always empty.
func (h *Services) renderPage(ctx echo.Context, sent *servicesForm, failed map[string]string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	setting, err := h.settings.GetUserSetting(ctx.Request().Context(), contextx.User(ctx).ID)
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	values := servicesForm{UseIconService: setting.UseIconService}
	if sent != nil {
		values = servicesForm{UseIconService: sent.UseIconService, RemoveKey: sent.RemoveKey}
	}
	asked, err := webcomponents.NewForm(address(ctx, routenames.SettingsServicesSave), contextx.CSRFToken(ctx), "Save").From(values, failed, nil)
	if err != nil {
		return domain.NewInternalError(err)
	}
	kept := "A key is kept, sealed. It is never shown again; type a new one to replace it."
	if len(setting.SafeBrowsingKey) == 0 {
		kept = "No key is kept: addresses are saved without that check."
		// With no key kept there is none to remove: the box that removes it is left out.
		asked.Parts = slices.DeleteFunc(asked.Parts, func(part webcomponents.Part) bool {
			box, ok := part.Component.(*webcomponents.Checkbox)
			return ok && box.Name == fieldRemoveKey
		})
	}
	view := placeView{
		Heading: webcomponents.NewHeading(titleServices),
		Tabs:    settingsTabs(ctx, routenames.SettingsServices),
		Body: []webcomponents.Part{
			{Kind: webcomponents.KindKeyValue, Component: webcomponents.NewKeyValue().AtMeasure().Add("Safe Browsing", kept)},
			{Kind: webcomponents.KindForm, Component: asked},
		},
	}
	if h.edition == domain.EditionDesktop {
		login := webcomponents.NewSwitch("desktop-login", "Start at login").WithDisabled()
		updates := webcomponents.NewSwitch("desktop-updates", "Check for updates").WithHelp("Look for a new release on GitHub once a day.").WithDisabled()
		if setting.StartAtLogin {
			login.WithOn()
		}
		if setting.CheckUpdates {
			updates.WithOn()
		}
		section := webcomponents.NewSection("desktop-services", "Desktop").Add(webcomponents.KindSwitch, login).Add(webcomponents.KindSwitch, updates).Add(webcomponents.KindButton, webcomponents.NewButton("Open data folder").WithHook("desktop-data", "The data folder could not open."))
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindSection, Component: section})
	}
	return h.shell.renderStatus(ctx, lib, view, statusOf(failed))
}
