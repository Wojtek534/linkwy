package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/user"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

const usersPath = "/admin/user"

// AdminUsers manages the accounts of a server installation.
type AdminUsers struct {
	orm    *ent.Client
	shell  *shell
	server bool
}

func init() { Register(new(AdminUsers)) }

// Init binds the account directory to the current installation.
func (h *AdminUsers) Init(c *services.Container) error {
	h.orm, h.shell, h.server = c.ORM, newShell(c), c.Config.Edition == domain.EditionServer
	return nil
}

// Routes registers only server routes. Each requires a fresh administrator session.
func (h *AdminUsers) Routes() []Route {
	if !h.server {
		return nil
	}
	account := usersPath + "/:" + paramUUID
	return []Route{
		{Method: http.MethodGet, Path: usersPath, Name: routenames.AdminUsers, Guard: GuardAdmin, Handler: h.List},
		{Method: http.MethodGet, Path: usersPath + "/new", Name: routenames.AdminUserNew, Guard: GuardAdmin, Handler: h.Form},
		{Method: http.MethodPost, Path: usersPath + "/new", Name: routenames.AdminUserCreate, Guard: GuardAdmin, Handler: h.Form},
		{Method: http.MethodGet, Path: account, Name: routenames.AdminUser, Guard: GuardAdmin, Handler: h.Detail},
		{Method: http.MethodGet, Path: account + "/:action", Name: routenames.AdminUserForm, Guard: GuardAdmin, Handler: h.Form},
		{Method: http.MethodPost, Path: account + "/:action", Name: routenames.AdminUserChange, Guard: GuardAdmin, Handler: h.Form},
	}
}

func accountStatus(u *ent.User) string {
	switch {
	case !u.IsActive:
		return "Deactivated"
	case u.FailedSignIns >= 100:
		return "Password locked"
	case u.MustChangePassword:
		return "Temporary password"
	case u.MustEnrolFactor || (u.UserRole == domain.UserRoleAdmin && u.SecondFactorConfirmedAt == nil):
		return "Authenticator setup required"
	default:
		return "Active"
	}
}

func accountRole(u *ent.User) string {
	if u.UserRole == domain.UserRoleAdmin {
		return "Administrator"
	}
	return "Member"
}

func accountHeading(ctx echo.Context, title string) *webcomponents.Heading {
	return webcomponents.NewHeading(title).WithTrail(webcomponents.NewTrail().Add("Users", address(ctx, routenames.AdminUsers)).Add(title, ""))
}

// List shows the server directory with one management link for each account.
func (h *AdminUsers) List(ctx echo.Context) error {
	rows, err := h.orm.User.Query().Where(user.EmailNEQ(domain.LocalUserEmail)).Order(ent.Asc(user.FieldName, user.FieldEmail)).Select(user.FieldUUID, user.FieldName, user.FieldEmail, user.FieldUserRole, user.FieldIsActive, user.FieldFailedSignIns, user.FieldMustChangePassword, user.FieldMustEnrolFactor, user.FieldSecondFactorConfirmedAt).All(ctx.Request().Context())
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	heading := webcomponents.NewHeading("Users").AddAction(webcomponents.KindLink, webcomponents.NewLink("Make account", address(ctx, routenames.AdminUserNew)).AsButton())
	if len(rows) == 1 && rows[0].ID == contextx.User(ctx).ID {
		section := webcomponents.NewSection("accounts", "Accounts").WithText("No other accounts yet. Make a member account to give someone a library of their own.").Add(webcomponents.KindLink, webcomponents.NewLink("Manage "+named(rows[0].Name, rows[0].Email), address(ctx, routenames.AdminUser, rows[0].UUID)))
		return h.shell.renderAdmin(ctx, placeView{Heading: heading, Body: []webcomponents.Part{{Kind: webcomponents.KindSection, Component: section}}})
	}
	table := webcomponents.NewTable("Accounts").AddColumn("Name").AddColumn("Email").AddColumn("Role").AddColumn("Status")
	for _, u := range rows {
		table.AddRow(webcomponents.LinkCell(named(u.Name, u.Email), address(ctx, routenames.AdminUser, u.UUID)), webcomponents.TextCell(u.Email), webcomponents.TextCell(accountRole(u)), webcomponents.TextCell(accountStatus(u)))
	}
	return h.shell.renderAdmin(ctx, placeView{Heading: heading, Body: []webcomponents.Part{{Kind: webcomponents.KindTable, Component: table}}})
}

type userAction struct{ key, label, explanation, result string }

var userActions = []userAction{
	{"reset-password", "Reset password", "Issue a new temporary password and sign this account out on every device. Its authenticator stays enrolled.", "Temporary password issued"},
	{"reset-factor", "Reset authenticator", "Remove the authenticator and recovery codes and sign this account out on every device. Its next sign-in requires a new authenticator.", "Authenticator reset"},
	{"revoke", "Revoke sessions", "Sign this account out on every device, including any sign-in still in progress.", "Sessions revoked"},
	{"promote", "Make administrator", "Give this member administrator access. Their next sign-in requires an authenticator.", "Administrator access granted"},
	{"demote", "Make member", "Remove administrator access and sign this account out on every device.", "Account changed to member"},
	{"deactivate", "Deactivate account", "End all sessions and revoke API keys immediately. The 30-day data retention period begins on deactivation.", "Account deactivated"},
}

func lookupUserAction(key string) (userAction, error) {
	for _, action := range userActions {
		if action.key == key {
			return action, nil
		}
	}
	return userAction{}, domain.NewNotFoundError("account action")
}

func actionAvailable(actor, target *ent.User, action string) bool {
	if !target.IsActive {
		return false
	}
	switch action {
	case "reset-password", "reset-factor":
		return actor.ID != target.ID
	case "promote":
		return target.UserRole == domain.UserRoleUser
	case "demote":
		return target.UserRole == domain.UserRoleAdmin
	default:
		return true
	}
}

func managedUser(ctx echo.Context, db *ent.Client) (*ent.User, error) {
	id, err := objectUUID(ctx, "account")
	if err != nil {
		return nil, err
	}
	u, err := db.User.Query().Where(user.UUID(id), user.EmailNEQ(domain.LocalUserEmail)).Only(ctx.Request().Context())
	if ent.IsNotFound(err) {
		return nil, domain.NewNotFoundError("account")
	}
	return u, err
}

// Detail keeps the account name and email beside each management action.
func (h *AdminUsers) Detail(ctx echo.Context) error {
	u, err := managedUser(ctx, h.orm)
	if err != nil {
		return err
	}
	section := webcomponents.NewSection("account", "Account").WithText(u.Email + " · " + accountRole(u) + " · " + accountStatus(u))
	view := placeView{Heading: accountHeading(ctx, named(u.Name, u.Email)), Body: []webcomponents.Part{{Kind: webcomponents.KindSection, Component: section}}}
	if action, err := lookupUserAction(ctx.QueryParam("saved")); err == nil {
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage(action.result, u.Email).WithVariant(webcomponents.MessageSuccess)})
	}
	last, err := services.LastEnrolledAdmin(ctx.Request().Context(), h.orm, u)
	if err != nil {
		return err
	}
	if last {
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage("Last active administrator", "Another active administrator must enrol an authenticator before this account can become a member or be deactivated.")})
	}
	for _, action := range userActions {
		if !actionAvailable(contextx.User(ctx), u, action.key) || (last && removesAdmin(action.key)) {
			continue
		}
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindLink, Component: webcomponents.NewLink(action.label, address(ctx, routenames.AdminUserForm, u.UUID, action.key)).AsButton()})
	}
	return h.shell.renderAdmin(ctx, view)
}

type newAccountForm struct {
	Name  string `form:"name" label:"Name" validate:"required" autocomplete:"off"`
	Email string `form:"email" label:"Email" kind:"email" validate:"required" autocomplete:"off"`
	Role  string `form:"role" label:"Role" kind:"select" validate:"required"`
}

func (h *AdminUsers) renderForm(ctx echo.Context, u *ent.User, action userAction, ticket string, values newAccountForm, failed map[string]string) error {
	title := action.label
	path := address(ctx, routenames.AdminUserCreate)
	if u != nil {
		path = address(ctx, routenames.AdminUserChange, u.UUID, action.key)
	}
	edit := webcomponents.NewForm(path, contextx.CSRFToken(ctx), title).WithHidden("confirmation", ticket)
	section := webcomponents.NewSection("confirmation", title)
	if u == nil {
		edit.WithCancel("Cancel", address(ctx, routenames.AdminUsers))
		options := map[string][]webcomponents.Option{"role": {{Value: string(domain.UserRoleUser), Label: "Member"}, {Value: string(domain.UserRoleAdmin), Label: "Administrator"}}}
		if _, err := edit.From(values, failed, options); err != nil {
			return err
		}
	} else {
		title = action.label + " · " + named(u.Name, u.Email)
		section.WithText(u.Email + ". " + action.explanation)
		edit.WithCancel("Cancel", address(ctx, routenames.AdminUser, u.UUID))
		if action.key == "deactivate" {
			edit.AsDanger()
		}
	}
	section.Add(webcomponents.KindForm, edit)
	return h.shell.renderAdmin(ctx, placeView{Heading: accountHeading(ctx, title), status: statusOf(failed), Body: []webcomponents.Part{{Kind: webcomponents.KindSection, Component: section}}})
}

func (h *AdminUsers) handoff(ctx echo.Context, u *ent.User, password string) error {
	ctx.Response().Header().Set("Cache-Control", "private, no-store")
	section := webcomponents.NewSection("handoff", named(u.Name, u.Email)).WithText("Give this temporary password privately to "+u.Email+". It is shown once and must be replaced at sign-in.").
		Add(webcomponents.KindClipboard, webcomponents.NewClipboard("Copy password", password).WithValueShown()).
		Add(webcomponents.KindLink, webcomponents.NewLink("Done", address(ctx, routenames.AdminUser, u.UUID)).AsButton())
	return h.shell.renderAdmin(ctx, placeView{Heading: accountHeading(ctx, "Temporary password"), Body: []webcomponents.Part{{Kind: webcomponents.KindSection, Component: section}}})
}
