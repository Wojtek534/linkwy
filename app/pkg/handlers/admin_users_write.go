package handlers

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/recoverycode"
	"github.com/wojtek534/linkwy/app/ent/session"
	"github.com/wojtek534/linkwy/app/ent/user"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/middleware"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

const accountConfirmations = "admin.account.confirmations"

func removesAdmin(action string) bool { return action == "demote" || action == "deactivate" }

type accountChange struct {
	action           userAction
	target           *ent.User
	ticket, password string
	values           newAccountForm
}

// Form serves a confirmation or consumes it. Only the successful POST response contains a new credential.
func (h *AdminUsers) Form(ctx echo.Context) error {
	r := ctx.Request()
	change := accountChange{values: newAccountForm{Role: string(domain.UserRoleUser)}}
	if ctx.Path() == usersPath+"/new" {
		change.action = userAction{key: "create", label: "Make account"}
	} else {
		action, err := lookupUserAction(ctx.Param("action"))
		if err != nil {
			return err
		}
		change.action = action
	}
	if r.Method == http.MethodPost {
		if err := credentialBody(r); err != nil {
			return err
		}
		change.values = newAccountForm{Name: strings.TrimSpace(r.PostForm.Get("name")), Email: r.PostForm.Get("email"), Role: r.PostForm.Get("role")}
		change.ticket = r.PostForm.Get("confirmation")
	}
	err := h.accountTransaction(ctx, &change)
	if field, ok := errors.AsType[*services.CredentialFieldError](err); ok {
		return h.renderForm(ctx, change.target, change.action, change.ticket, change.values, map[string]string{field.Field: field.Message})
	}
	if err != nil {
		return err
	}
	if r.Method == http.MethodGet {
		return h.renderForm(ctx, change.target, change.action, change.ticket, change.values, nil)
	}
	actor := contextx.User(ctx)
	logx.Ctx(ctx).Info("administrator changed an account", "action", change.action.key, "actor", actor.UUID, "account", change.target.UUID, "remote_ip", ctx.RealIP())
	if change.password != "" {
		return h.handoff(ctx, change.target, change.password)
	}
	if actor.ID == change.target.ID {
		return ctx.Redirect(http.StatusSeeOther, signInPath)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.AdminUser, change.target.UUID)+"?saved="+change.action.key)
}

// The write lock covers the live admin session, target, last-admin count and mutation.
// Each confirmation is bound to the session, action and target, and spent in the same commit.
func (h *AdminUsers) accountTransaction(ctx echo.Context, c *accountChange) error {
	r := ctx.Request()
	dbctx := r.Context()
	tx, err := h.orm.Tx(dbctx)
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	defer func() { _ = tx.Rollback() }()
	db := tx.Client()
	store := middleware.NewSessionStore(db, domain.EditionServer)
	current, err := store.New(r, store.Name())
	if err != nil {
		return err
	}
	id, ok := middleware.SessionUserID(current)
	if !ok || id != contextx.User(ctx).ID || !middleware.FreshSession(current, time.Now().UTC()) {
		return domain.NewAuthenticationError("Sign in again to manage accounts.")
	}
	actor, err := db.User.Get(dbctx, id)
	if err != nil {
		return err
	}
	if !actor.IsActive || actor.UserRole != domain.UserRoleAdmin || actor.MustChangePassword || actor.MustEnrolFactor || actor.SecondFactorConfirmedAt == nil || len(actor.SecondFactorSecret) == 0 {
		return domain.NewAuthorizationError("An enrolled administrator is required.")
	}
	binding := c.action.key + "/"
	if c.action.key != "create" {
		c.target, err = managedUser(ctx, db)
		if err != nil {
			return err
		}
		if !actionAvailable(actor, c.target, c.action.key) {
			return domain.NewAuthorizationError("This action is unavailable for this account.")
		}
		if removesAdmin(c.action.key) {
			last, err := services.LastEnrolledAdmin(dbctx, db, c.target)
			if err != nil {
				return err
			}
			if last {
				return domain.NewAuthorizationError("Another active administrator must enrol an authenticator first.")
			}
		}
		binding += c.target.UUID.String() + "/"
	}
	tickets, _ := current.Values[accountConfirmations].([]string)
	if r.Method == http.MethodGet {
		c.ticket = rand.Text()
		current.Values[accountConfirmations] = append(tickets[max(0, len(tickets)-15):], binding+c.ticket)
	} else {
		index := slices.Index(tickets, binding+c.ticket)
		if index < 0 {
			return domain.NewValidationError("Open the account form again to confirm this action.")
		}
		current.Values[accountConfirmations] = slices.Delete(tickets, index, index+1)
	}
	if _, err := store.Persist(dbctx, current); err != nil {
		return err
	}
	if r.Method == http.MethodPost {
		if err := c.apply(dbctx, db); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (c *accountChange) apply(ctx context.Context, db *ent.Client) error {
	if c.action.key == "create" {
		return c.create(ctx, db)
	}
	u := c.target
	update := db.User.UpdateOneID(u.ID)
	now := time.Now().UTC()
	switch c.action.key {
	case "reset-password":
		c.password = rand.Text()
		hash, err := services.HashAccountPassword(c.password)
		if err != nil {
			return err
		}
		update.SetPassword(hash).SetMustChangePassword(true).SetFailedSignIns(0).ClearLastFailedSignInAt()
	case "reset-factor":
		update.ClearSecondFactorSecret().ClearSecondFactorConfirmedAt().SetSecondFactorLastStep(-1).SetMustEnrolFactor(true)
		if _, err := db.RecoveryCode.Delete().Where(recoverycode.UserID(u.ID)).Exec(ctx); err != nil {
			return err
		}
	case "promote":
		update.SetUserRole(domain.UserRoleAdmin)
	case "demote":
		update.SetUserRole(domain.UserRoleUser)
	case "deactivate":
		return services.DeactivateAccount(ctx, db, u, now)
	case "revoke":
		// Revocation changes only the sessions.
	default:
		return domain.NewNotFoundError("account action")
	}
	if c.action.key != "revoke" {
		if err := update.Exec(ctx); err != nil {
			return err
		}
	}
	_, err := db.Session.Delete().Where(session.UserID(u.ID)).Exec(ctx)
	return err
}

func (c *accountChange) create(ctx context.Context, db *ent.Client) error {
	v := c.values
	if v.Name == "" || user.NameValidator(v.Name) != nil {
		return &services.CredentialFieldError{Field: "name", Message: "Enter a name of at most 100 UTF-8 bytes."}
	}
	email, err := services.AccountEmail(v.Email)
	if err != nil {
		return err
	}
	role := domain.UserRole(v.Role)
	if !role.IsValid() {
		return &services.CredentialFieldError{Field: "role", Message: "Choose Member or Administrator."}
	}
	exists, err := db.User.Query().Where(user.EmailEqualFold(email)).Exist(ctx)
	if err != nil {
		return err
	}
	if exists {
		return &services.CredentialFieldError{Field: "email", Message: "An account already uses this email."}
	}
	c.password = rand.Text()
	hash, err := services.HashAccountPassword(c.password)
	if err != nil {
		return err
	}
	c.target, err = db.User.Create().SetName(v.Name).SetEmail(email).SetUserRole(role).SetPassword(hash).SetMustChangePassword(true).Save(ctx)
	return err
}
