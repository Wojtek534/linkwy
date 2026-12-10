package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/apikey"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
)

const (
	bearerPrefix       = "Bearer "
	messageSignIn      = "Please sign in to continue."
	messageAdminOnly   = "This page is for the administrator."
	messageKeyNeeded   = "A valid API key is required."
	headerAuthenticate = "WWW-Authenticate"
)

// LoadUser records who the request comes from. On the desktop that is always the one local user. On a server it
// is the active user of the request's session, or nobody; a session that cannot be read refuses the request.
func LoadUser(edition domain.Edition, orm *ent.Client, store *SessionStore, local *ent.User) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			if edition == domain.EditionDesktop {
				contextx.SetUser(ctx, local)
				return next(ctx)
			}
			current, err := store.Get(ctx.Request(), store.Name())
			if err != nil {
				return domain.NewInternalError(err)
			}
			if id, ok := SessionUserID(current); ok {
				owner, err := orm.User.Get(ctx.Request().Context(), id)
				switch {
				case ent.IsNotFound(err):
				case err != nil:
					return domain.NewDatabaseError(err)
				case !owner.IsActive || owner.MustChangePassword || owner.MustEnrolFactor:
					// The guarded routes have no identity while a credential change is due.
				case owner.UserRole == domain.UserRoleAdmin && (owner.SecondFactorConfirmedAt == nil || len(owner.SecondFactorSecret) == 0):
					// A server admin must finish authenticator enrolment before entering the app.
				default:
					contextx.SetUser(ctx, owner)
				}
			}
			return next(ctx)
		}
	}
}

// RequireUser lets a request through only when somebody is signed in.
func RequireUser() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			if contextx.User(ctx) == nil {
				return domain.NewAuthenticationError(messageSignIn)
			}
			return next(ctx)
		}
	}
}

// RequireAdmin lets a request through only when its user is an administrator, and logs every refusal.
func RequireAdmin() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			owner := contextx.User(ctx)
			if owner == nil {
				return domain.NewAuthenticationError(messageSignIn)
			}
			if owner.UserRole != domain.UserRoleAdmin {
				logx.Ctx(ctx).Warn("the admin area was refused", "user", owner.UUID, "remote_ip", ctx.RealIP())
				return domain.NewAuthorizationError(messageAdminOnly)
			}
			return next(ctx)
		}
	}
}

// RequireAPIKey lets a request through only when it carries an API key that is active, not past its expiry and
// owned by an active user, and records both. No cookie counts here, so the route needs no forgery token.
func RequireAPIKey(orm *ent.Client) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			token, found := strings.CutPrefix(ctx.Request().Header.Get(echo.HeaderAuthorization), bearerPrefix)
			if !found || token == "" {
				ctx.Response().Header().Set(headerAuthenticate, "Bearer")
				return domain.NewAuthenticationError(messageKeyNeeded)
			}
			sum := sha256.Sum256([]byte(token))
			key, err := orm.APIKey.Query().
				Where(apikey.TokenHash(hex.EncodeToString(sum[:])), apikey.StatusEQ(domain.APIKeyStatusActive)).
				WithUser().
				Only(ctx.Request().Context())
			if err != nil && !ent.IsNotFound(err) {
				return domain.NewDatabaseError(err)
			}
			expired := key != nil && key.ExpiresAt != nil && !key.ExpiresAt.After(time.Now())
			if key == nil || expired || key.Edges.User == nil || !key.Edges.User.IsActive {
				logx.Ctx(ctx).Warn("an API key was refused", "remote_ip", ctx.RealIP())
				ctx.Response().Header().Set(headerAuthenticate, "Bearer")
				return domain.NewAuthenticationError(messageKeyNeeded)
			}
			contextx.SetAPIKey(ctx, key)
			contextx.SetUser(ctx, key.Edges.User)
			return next(ctx)
		}
	}
}
