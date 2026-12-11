package handlers

import (
	"crypto/rand"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/recoverycode"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/middleware"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

// pending checks the current account and the server-owned stage on every request.
func (h *Auth) pending(x *authExchange) (authReply, error) {
	id, ok := middleware.PendingOwner(x.current)
	if !ok {
		return authReply{}, errExchangeExpired
	}
	owner, err := x.client.User.Get(x.ctx, id)
	if ent.IsNotFound(err) {
		return authReply{}, errExchangeExpired
	}
	if err != nil {
		return authReply{}, err
	}
	x.owner = owner
	stage, _ := x.current.Values[stageKey].(string)
	next, _ := x.current.Values[nextKey].(string)
	reply := authReply{stage: stage, next: authReturn(next), email: owner.Email}
	if !owner.IsActive {
		return authReply{}, errExchangeExpired
	}
	switch stage {
	case changeStage:
		if !owner.MustChangePassword || owner.Password != "" {
			return authReply{}, errExchangeExpired
		}
	case factorStage:
		if owner.MustChangePassword || owner.SecondFactorConfirmedAt == nil {
			return authReply{}, errExchangeExpired
		}
	case enrolStage, enableStage, replaceStage:
		if stage != enrolStage {
			until, ok := x.current.Values[freshUntilKey].(time.Time)
			if !ok || x.now.After(until) {
				return authReply{}, errExchangeExpired
			}
		}
		if owner.MustChangePassword || (stage == replaceStage) != (owner.SecondFactorConfirmedAt != nil) {
			return authReply{}, errExchangeExpired
		}
		sealed, _ := x.current.Values[enrolKey].([]byte)
		reply.key, err = h.box.Open(sealed)
		if err != nil {
			return authReply{}, err
		}
	default:
		return authReply{}, errExchangeExpired
	}
	return reply, nil
}

// Continue renders the pending step for the cookie presented.
func (h *Auth) Continue(ctx echo.Context) error { return h.exchange(ctx, h.pending) }

// Verify consumes the next credential and issues a new session atomically.
func (h *Auth) Verify(ctx echo.Context) error {
	req := ctx.Request()
	if err := credentialBody(req); err != nil {
		return err
	}
	return h.exchange(ctx, func(x *authExchange) (authReply, error) {
		reply, err := h.pending(x)
		if err != nil {
			return authReply{}, err
		}
		refused := reply
		refused.message, refused.status, refused.event = refusal, http.StatusUnauthorized, "credential refused"
		if !h.sources.allowed(x.ip, x.now) || accountDelayed(x.owner, x.now) {
			return refused, nil
		}
		if reply.stage == changeStage {
			password := req.PostForm.Get("password")
			spent, ok := x.current.Values[spentPasswordKey].(string)
			if !ok || spent == "" {
				return authReply{}, errExchangeExpired
			}
			if services.MatchesPassword(spent, password) {
				reply.message, reply.status = "Choose a password different from your temporary password.", http.StatusUnprocessableEntity
				return reply, nil
			}
			hash, err := services.HashAccountPassword(password)
			if field, ok := errors.AsType[*services.CredentialFieldError](err); ok {
				reply.message, reply.status = field.Message, http.StatusUnprocessableEntity
				return reply, nil
			}
			if err != nil {
				return authReply{}, err
			}
			x.owner, err = x.client.User.UpdateOneID(x.owner.ID).SetPassword(hash).SetMustChangePassword(false).Save(x.ctx)
			if err != nil {
				return authReply{}, err
			}
			if err := x.revoke(); err != nil {
				return authReply{}, err
			}
			result, err := h.advance(x, nextCredential(x.owner), reply.next)
			result.event = "temporary password changed"
			return result, err
		}
		code := strings.TrimSpace(req.PostForm.Get("code"))
		if len(code) > maxCodeBytes {
			return h.failed(x, refused)
		}
		if reply.stage == factorStage {
			ok, err := h.spendFactor(x, code)
			if err != nil {
				return authReply{}, err
			}
			if !ok {
				return h.failed(x, refused)
			}
			return h.advance(x, "", reply.next)
		}
		step, ok := services.AuthenticatorStep(reply.key, code, x.now, -1)
		if !ok {
			return h.failed(x, refused)
		}
		sealed, _ := x.current.Values[enrolKey].([]byte)
		if err := x.client.User.UpdateOneID(x.owner.ID).SetMustEnrolFactor(false).SetSecondFactorSecret(sealed).SetSecondFactorConfirmedAt(x.now).SetSecondFactorLastStep(step).Exec(x.ctx); err != nil {
			return authReply{}, err
		}
		codes, err := newRecoveryCodes(x)
		if err != nil {
			return authReply{}, err
		}
		if err := x.revoke(); err != nil {
			return authReply{}, err
		}
		if reply.stage != enrolStage {
			x.store.End(x.current)
			return x.persist(authReply{stage: codesStage, codes: codes, next: signInPath + "?next=/settings/account", event: "authenticator changed"})
		}
		result, err := h.advance(x, "", reply.next)
		result.stage, result.codes, result.event = codesStage, codes, "authenticator confirmed"
		return result, err
	})
}

func (h *Auth) spendFactor(x *authExchange, code string) (bool, error) {
	if len(code) == 6 {
		key, err := h.box.Open(x.owner.SecondFactorSecret)
		if err != nil {
			return false, err
		}
		step, ok := services.AuthenticatorStep(key, code, x.now, x.owner.SecondFactorLastStep)
		if !ok {
			return false, nil
		}
		return true, x.client.User.UpdateOneID(x.owner.ID).SetSecondFactorLastStep(step).Exec(x.ctx)
	}
	used, err := x.client.RecoveryCode.Update().Where(recoverycode.UserID(x.owner.ID), recoverycode.CodeHash(services.RecoveryHash(code)), recoverycode.UsedAtIsNil()).SetUsedAt(x.now).Save(x.ctx)
	return used == 1, err
}

func newRecoveryCodes(x *authExchange) ([]string, error) {
	if _, err := x.client.RecoveryCode.Delete().Where(recoverycode.UserID(x.owner.ID)).Exec(x.ctx); err != nil {
		return nil, err
	}
	codes := make([]string, 10)
	for i := range codes {
		codes[i] = strings.ToUpper(rand.Text())
		if err := x.client.RecoveryCode.Create().SetUserID(x.owner.ID).SetCodeHash(services.RecoveryHash(codes[i])).Exec(x.ctx); err != nil {
			return nil, err
		}
	}
	return codes, nil
}

// ManageFactor permits a fresh user to enrol or replace a factor. Members can also disable theirs.
func (h *Auth) ManageFactor(ctx echo.Context) error {
	return h.exchange(ctx, func(x *authExchange) (authReply, error) {
		id, ok := middleware.SessionUserID(x.current)
		const account = "/settings/account"
		if !ok || !middleware.FreshSession(x.current, x.now) {
			return authReply{next: signInPath + "?next=" + account}, nil
		}
		owner, err := x.client.User.Get(x.ctx, id)
		if err != nil {
			return authReply{}, err
		}
		x.owner = owner
		if !owner.IsActive || owner.MustChangePassword {
			return authReply{}, errExchangeExpired
		}
		switch ctx.Param("action") {
		case "enable":
			if owner.SecondFactorConfirmedAt == nil {
				return h.advance(x, enableStage, account)
			}
		case "replace":
			if owner.SecondFactorConfirmedAt != nil {
				return h.advance(x, replaceStage, account)
			}
		case "disable":
			if owner.UserRole == domain.UserRoleAdmin {
				return authReply{}, domain.NewAuthorizationError("Administrators need an authenticator.")
			}
			if owner.SecondFactorConfirmedAt == nil {
				return authReply{}, domain.NewNotFoundError("authenticator")
			}
			if err := x.client.User.UpdateOneID(id).ClearSecondFactorSecret().ClearSecondFactorConfirmedAt().SetSecondFactorLastStep(-1).Exec(x.ctx); err != nil {
				return authReply{}, err
			}
			if _, err := x.client.RecoveryCode.Delete().Where(recoverycode.UserID(id)).Exec(x.ctx); err != nil {
				return authReply{}, err
			}
			if err := x.revoke(); err != nil {
				return authReply{}, err
			}
			x.store.End(x.current)
			return x.persist(authReply{next: signInPath + "?next=" + account, event: "authenticator disabled"})
		}
		return authReply{}, domain.NewNotFoundError("action")
	})
}

// ChangePassword revokes every session after a freshly signed-in account sets its new password.
func (h *Auth) ChangePassword(ctx echo.Context) error {
	req := ctx.Request()
	if err := credentialBody(req); err != nil {
		return err
	}
	return h.exchange(ctx, func(x *authExchange) (authReply, error) {
		id, ok := middleware.SessionUserID(x.current)
		const next = "/settings/account"
		if !ok || !middleware.FreshSession(x.current, x.now) {
			return authReply{next: signInPath + "?next=" + next}, nil
		}
		owner, err := x.client.User.Get(x.ctx, id)
		if err != nil {
			return authReply{}, err
		}
		x.owner = owner
		if !owner.IsActive || owner.MustChangePassword {
			return authReply{}, errExchangeExpired
		}
		if owner.FailedSignIns >= 100 {
			return authReply{}, domain.NewAuthorizationError("Ask your administrator to reset your password.")
		}
		hash, err := services.HashAccountPassword(req.PostForm.Get("password"))
		if field, ok := errors.AsType[*services.CredentialFieldError](err); ok {
			return authReply{stage: "account-password", next: next, status: http.StatusUnprocessableEntity, message: field.Message}, nil
		}
		if err != nil {
			return authReply{}, err
		}
		if err := x.client.User.UpdateOneID(id).SetPassword(hash).SetFailedSignIns(0).ClearLastFailedSignInAt().Exec(x.ctx); err != nil {
			return authReply{}, err
		}
		if err := x.revoke(); err != nil {
			return authReply{}, err
		}
		x.store.End(x.current)
		return x.persist(authReply{next: signInPath + "?next=" + next, event: "password changed"})
	})
}

// ChangeDeletion binds deletion or cancellation to the freshly signed-in account inside the write transaction.
func (h *Auth) ChangeDeletion(ctx echo.Context) error {
	req := ctx.Request()
	if err := credentialBody(req); err != nil {
		return err
	}
	action := ctx.Param("action")
	if action != "request" && action != "cancel" {
		return domain.NewNotFoundError("deletion action")
	}
	if action == "request" && req.PostForm.Get("confirmed") != "yes" {
		return domain.NewValidationError("Confirm the deletion request first.")
	}
	return h.exchange(ctx, func(x *authExchange) (authReply, error) {
		const account = "/settings/account"
		id, ok := middleware.SessionUserID(x.current)
		if !ok || !middleware.FreshSession(x.current, x.now) {
			return authReply{next: signInPath + "?next=" + account}, nil
		}
		owner, err := x.client.User.Get(x.ctx, id)
		if err != nil {
			return authReply{}, err
		}
		x.owner = owner
		if !owner.IsActive || owner.MustChangePassword || owner.MustEnrolFactor {
			return authReply{}, errExchangeExpired
		}
		if err := services.SetAccountDeletion(x.ctx, x.client, owner, action == "cancel", x.now); err != nil {
			return authReply{}, err
		}
		next, event := account, "account deletion requested"
		if action == "cancel" {
			next, event = account+"?saved=cancelled", "account deletion cancelled"
		}
		return authReply{next: next, event: event}, nil
	})
}
