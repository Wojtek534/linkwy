package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent/user"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/form"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

type profileForm struct {
	Name string `form:"name" label:"Name" autocomplete:"name"`
}

// Account serves the signed-in user's profile in both editions.
type Account struct {
	shell  *shell
	users  adapter.UserRepository
	server bool
}

func init() { Register(new(Account)) }

// Init takes the profile store and the page shell from the container.
func (h *Account) Init(c *services.Container) error {
	h.server = c.Config.Edition == domain.EditionServer
	h.users, h.shell = c.Repository.UserRepository, newShell(c)
	return nil
}

// Routes returns the profile page and its scoped write.
func (h *Account) Routes() []Route {
	routes := []Route{
		{Method: http.MethodGet, Path: "/settings/account", Name: routenames.SettingsAccount, Guard: GuardUser, Handler: h.Show},
		{Method: http.MethodPost, Path: "/settings/account/name", Name: routenames.SettingsAccountName, Guard: GuardUser, Handler: h.SaveName},
	}
	if h.server {
		routes = append(routes, Route{Method: http.MethodGet, Path: "/settings/account/deletion", Name: routenames.AccountDeletion, Guard: GuardUser, Handler: h.Deletion})
	}
	return routes
}

// Show reads the persisted profile.
func (h *Account) Show(ctx echo.Context) error {
	name, err := h.users.ProfileName(ctx.Request().Context(), contextx.User(ctx).ID)
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	return h.profile(ctx, profileForm{Name: name}, nil)
}

// SaveName validates the submitted name against the schema, including its UTF-8 byte limit.
func (h *Account) SaveName(ctx echo.Context) error {
	var values profileForm
	sub, err := form.Submit(ctx, &values)
	if err != nil {
		return domain.NewValidationError("The name could not be read.")
	}
	if user.NameValidator(values.Name) != nil {
		sub.SetError("name", "Use a name of at most 100 UTF-8 bytes.")
	}
	if !sub.Valid() {
		return h.profile(ctx, values, sub.Errors())
	}
	if err := h.users.SetProfileName(ctx.Request().Context(), contextx.User(ctx).ID, values.Name); err != nil {
		return domain.NewDatabaseError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsAccount)+"?saved=name")
}

func (h *Account) profile(ctx echo.Context, values profileForm, failed map[string]string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	edit, err := webcomponents.NewForm(address(ctx, routenames.SettingsAccountName), contextx.CSRFToken(ctx), "Save name").From(values, failed, nil)
	if err != nil {
		return domain.NewInternalError(err)
	}
	view := placeView{Heading: webcomponents.NewHeading("Account"), Tabs: settingsTabs(ctx, routenames.SettingsAccount)}
	if ctx.Request().Method == http.MethodGet && ctx.QueryParam("saved") == "name" {
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage("Name saved", "").WithVariant(webcomponents.MessageSuccess)})
	}
	view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindSection, Component: webcomponents.NewSection("profile", "Profile").Add(webcomponents.KindForm, edit)})
	if logout := address(ctx, routenames.SignOut); logout != "" {
		security := webcomponents.NewSection("security", "Sign-in and security")
		owner := contextx.User(ctx)
		csrf := contextx.CSRFToken(ctx)
		security.Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.AccountPassword), csrf, "Change password").Add(webcomponents.KindField, webcomponents.NewField("password", "New password").WithType("password").WithAutocomplete("new-password").WithHelp("Use at least 15 characters. Changing your password signs you out on every device.")))
		factor := func(action, label string) {
			security.Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.AccountFactor, action), csrf, label))
		}
		if owner.SecondFactorConfirmedAt == nil {
			factor("enable", "Set up authenticator")
		} else {
			factor("replace", "Replace authenticator")
			if owner.UserRole != domain.UserRoleAdmin {
				factor("disable", "Disable authenticator")
			}
		}

		danger := webcomponents.NewSection("danger", "Danger zone")
		if due := owner.ScheduledDeletionAt; due != nil {
			danger.WithText("Deletion requested. You can cancel until " + due.UTC().Format("2 January 2006 at 15:04 UTC") + ".")
			if time.Now().Before(*due) {
				danger.Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.AccountDeletionChange, "cancel"), csrf, "Cancel deletion"))
			}
		} else {
			if ctx.QueryParam("saved") == "cancelled" {
				danger.WithText("Deletion cancelled. Your account is active.")
			}
			danger.Add(webcomponents.KindLink, webcomponents.NewLink("Delete account…", address(ctx, routenames.AccountDeletion)).AsButton())
		}
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindSection, Component: security}, webcomponents.Part{Kind: webcomponents.KindSection, Component: danger})
	}
	return h.shell.renderStatus(ctx, lib, view, statusOf(failed))
}

// Deletion shows the account, cancellation period and affected data before the user commits.
func (h *Account) Deletion(ctx echo.Context) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	section := webcomponents.NewSection("delete-account", contextx.User(ctx).Email).
		WithText("You have seven days to cancel in Account. After that, the daily job deactivates your account and revokes sessions and API keys. Thirty days after deactivation, Linkwy deletes your library, private files and server-managed backups.").
		Add(webcomponents.KindForm, webcomponents.NewForm(address(ctx, routenames.AccountDeletionChange, "request"), contextx.CSRFToken(ctx), "Request deletion").WithHidden("confirmed", "yes").AsDanger().WithCancel("Keep account", address(ctx, routenames.SettingsAccount)))
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading("Delete account?"), Body: []webcomponents.Part{{Kind: webcomponents.KindSection, Component: section}}})
}
