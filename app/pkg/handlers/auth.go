package handlers

import (
	"context"
	"errors"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/session"
	"github.com/wojtek534/linkwy/app/ent/user"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/middleware"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

const (
	spentPasswordKey = "auth.spent_password_hash" // #nosec G101 -- session map field name; its value is the spent temporary credential’s Argon2id hash.
	enableStage      = "enable"
	freshUntilKey    = "auth.fresh_until"
	signInPath       = "/sign-in"
	continuePath     = "/sign-in/continue"
	passwordStage    = "password"
	changeStage      = "change"
	enrolStage       = "enrol"
	replaceStage     = "replace"
	codesStage       = "codes"
	factorStage      = "factor"
	stageKey         = "auth.stage"
	nextKey          = "auth.next"
	enrolKey         = "auth.enrol"
	refusal          = "We couldn’t verify those details. Check them and try again in a moment."
	// The longest address an account can hold (the user schema's 254) and the longest code: a recovery code
	// is 26 characters, an authenticator's six; anything longer is refused before it is read further (SY22).
	maxEmailBytes = 254
	maxCodeBytes  = 26
)

// Auth serves the server's credential exchange. Pending sessions are owned and revocable,
// but the library only sees the identity of a completed exchange.
type Auth struct {
	orm      *ent.Client
	box      *services.SecretBox
	renderer *services.Renderer
	server   bool
	work     chan struct{}
	sources  sourceFailures
	now      func() time.Time
}

func init() { Register(new(Auth)) }

// Init binds the credential flow to this installation.
func (h *Auth) Init(c *services.Container) error {
	h.orm, h.box, h.renderer = c.ORM, c.Secrets, c.Renderer
	h.server = c.Config.Edition == domain.EditionServer
	h.work = make(chan struct{}, 4)
	h.now = func() time.Time { return time.Now().UTC() }
	h.sources.byIP = make(map[string]failureWindow)
	return nil
}

// Routes registers the password, additional credential and sign-out routes only on a server.
func (h *Auth) Routes() []Route {
	if !h.server {
		return nil
	}
	return []Route{
		{Method: http.MethodGet, Path: signInPath, Name: routenames.SignIn, Guard: GuardPublic, Handler: h.Show},
		{Method: http.MethodPost, Path: signInPath, Name: "auth.password", Guard: GuardPublic, Handler: h.Password},
		{Method: http.MethodGet, Path: continuePath, Name: "auth.continue", Guard: GuardPublic, Handler: h.Continue},
		{Method: http.MethodPost, Path: continuePath, Name: "auth.verify", Guard: GuardPublic, Handler: h.Verify},
		{Method: http.MethodPost, Path: "/sign-out", Name: routenames.SignOut, Guard: GuardPublic, Handler: h.SignOut},
		{Method: http.MethodPost, Path: "/settings/account/deletion/:action", Name: routenames.AccountDeletionChange, Guard: GuardUser, Handler: h.ChangeDeletion},
		{Method: http.MethodPost, Path: "/settings/account/password", Name: routenames.AccountPassword, Guard: GuardUser, Handler: h.ChangePassword},
		{Method: http.MethodPost, Path: "/settings/account/factor/:action", Name: routenames.AccountFactor, Guard: GuardUser, Handler: h.ManageFactor},
	}
}

func credentialBody(req *http.Request) error {
	media, _, err := mime.ParseMediaType(req.Header.Get(echo.HeaderContentType))
	if err != nil || media != echo.MIMEApplicationForm || req.ParseForm() != nil {
		return domain.NewValidationError("Submit the sign-in form again.")
	}
	return nil
}

type authReply struct {
	stage, message, next, email, key string
	codes                            []string
	cookie                           *http.Cookie
	status                           int
	event                            string
}

type authExchange struct {
	ctx     context.Context
	client  *ent.Client
	store   *middleware.SessionStore
	current *sessions.Session
	owner   *ent.User
	now     time.Time
	ip      string
}

// exchange reads the presented cookie again under the database write lock, then
// commits credential consumption and the replacement session before publishing its cookie.
func (h *Auth) exchange(ctx echo.Context, action func(*authExchange) (authReply, error)) error {
	req := ctx.Request()
	tx, err := h.orm.Tx(req.Context())
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	defer func() { _ = tx.Rollback() }()
	store := middleware.NewSessionStore(tx.Client(), domain.EditionServer)
	current, err := store.New(req, store.Name())
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	x := &authExchange{ctx: req.Context(), client: tx.Client(), store: store, current: current, now: h.now(), ip: ctx.RealIP()}
	reply, err := action(x)
	if errors.Is(err, errExchangeExpired) {
		return ctx.Redirect(http.StatusSeeOther, signInPath)
	}
	if err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return domain.NewDatabaseError(err)
	}
	if reply.cookie != nil {
		http.SetCookie(ctx.Response().Writer, reply.cookie)
	}
	if reply.event != "" {
		actor := "unknown"
		if x.owner != nil {
			actor = x.owner.UUID.String()
		}
		logx.Ctx(ctx).Info("authentication", "event", reply.event, "actor", actor, "remote_ip", x.ip)
	}
	if reply.stage == "" {
		return ctx.Redirect(http.StatusSeeOther, reply.next)
	}
	return h.render(ctx, reply)
}

func (x *authExchange) rotate(stage, next string) (authReply, error) {
	if err := x.store.Renew(x.ctx, x.current); err != nil {
		return authReply{}, err
	}
	clear(x.current.Values)
	reply := authReply{next: next, event: "sign-in completed"}
	if stage == "" {
		x.store.SignIn(x.current, x.owner.ID)
		if err := x.client.User.UpdateOneID(x.owner.ID).SetLastLogin(x.now).SetFailedSignIns(0).ClearLastFailedSignInAt().Exec(x.ctx); err != nil {
			return authReply{}, err
		}
	} else {
		x.store.Restrict(x.current, x.owner.ID)
		x.current.Values[stageKey], x.current.Values[nextKey] = stage, next
		reply.next, reply.event = continuePath, "additional credential required"
	}
	return reply, nil
}

func (x *authExchange) persist(reply authReply) (authReply, error) {
	var err error
	reply.cookie, err = x.store.Persist(x.ctx, x.current)
	return reply, err
}

func (h *Auth) advance(x *authExchange, stage, next string) (authReply, error) {
	var until time.Time
	if stage == enableStage || stage == replaceStage {
		until = middleware.FreshUntil(x.current)
	}
	reply, err := x.rotate(stage, next)
	if err != nil {
		return authReply{}, err
	}
	if stage == changeStage {
		x.current.Values[spentPasswordKey] = x.owner.Password
	}
	if !until.IsZero() {
		x.current.Values[freshUntilKey] = until
	}
	if stage == enrolStage || stage == enableStage || stage == replaceStage {
		sealed, err := h.box.Seal(services.AuthenticatorKey())
		if err != nil {
			return authReply{}, err
		}
		x.current.Values[enrolKey] = sealed
	}
	return x.persist(reply)
}

func nextCredential(owner *ent.User) string {
	if owner.MustChangePassword {
		return changeStage
	}
	if owner.SecondFactorConfirmedAt != nil {
		return factorStage
	}
	if owner.UserRole == domain.UserRoleAdmin || owner.MustEnrolFactor {
		return enrolStage
	}
	return ""
}

// Password verifies the hash outside the write transaction, then rechecks the exact
// credential under lock so a concurrent reset cannot create a session with the old password.
func (h *Auth) Password(ctx echo.Context) error {
	req := ctx.Request()
	if err := credentialBody(req); err != nil {
		return err
	}
	email := strings.ToLower(strings.TrimSpace(req.PostForm.Get("email")))
	next := authReturn(req.PostForm.Get("next"))
	refused := authReply{stage: passwordStage, email: email, next: next, message: refusal, status: http.StatusUnauthorized, event: "sign-in refused"}
	if len(email) > maxEmailBytes {
		// No account has such an address; it counts as a failure and is answered as one, unrepeated.
		h.sources.fail(ctx.RealIP(), h.now())
		refused.email = ""
		return h.refused(ctx, refused)
	}
	if !h.sources.allowed(ctx.RealIP(), h.now()) {
		return h.refused(ctx, refused)
	}
	select {
	case h.work <- struct{}{}:
		defer func() { <-h.work }()
	default:
		return h.refused(ctx, refused)
	}
	snapshot, err := h.orm.User.Query().Where(user.EmailEqualFold(email)).Only(req.Context())
	if err != nil && !ent.IsNotFound(err) && !ent.IsNotSingular(err) {
		return domain.NewDatabaseError(err)
	}
	var encoded string
	if snapshot != nil {
		encoded = snapshot.Password
	}
	match := services.MatchesPassword(encoded, req.PostForm.Get("password"))
	return h.exchange(ctx, func(x *authExchange) (authReply, error) {
		if snapshot != nil {
			account, err := x.client.User.Get(x.ctx, snapshot.ID)
			if err != nil && !ent.IsNotFound(err) {
				return authReply{}, err
			}
			x.owner = account
		}
		if !h.sources.allowed(x.ip, x.now) {
			return refused, nil
		}
		if x.owner == nil || !x.owner.IsActive || x.owner.Email == domain.LocalUserEmail || accountDelayed(x.owner, x.now) || !match || x.owner.Password != encoded {
			return h.failed(x, refused)
		}
		stage := nextCredential(x.owner)
		if stage == changeStage {
			if err := x.client.User.UpdateOneID(x.owner.ID).ClearPassword().Exec(x.ctx); err != nil {
				return authReply{}, err
			}
			if err := x.revoke(); err != nil {
				return authReply{}, err
			}
		}
		return h.advance(x, stage, next)
	})
}

func (x *authExchange) revoke() error {
	_, err := x.client.Session.Delete().Where(session.UserID(x.owner.ID)).Exec(x.ctx)
	return err
}

func (h *Auth) refused(ctx echo.Context, reply authReply) error {
	logx.Ctx(ctx).Info("authentication", "event", reply.event, "actor", "unknown", "remote_ip", ctx.RealIP())
	return h.render(ctx, reply)
}

// SignOut ends either a completed sign-in or an unfinished exchange.
func (h *Auth) SignOut(ctx echo.Context) error {
	return h.exchange(ctx, func(x *authExchange) (authReply, error) {
		id, ok := middleware.SessionUserID(x.current)
		if !ok {
			id, ok = middleware.PendingOwner(x.current)
		}
		if ok {
			var err error
			x.owner, err = x.client.User.Get(x.ctx, id)
			if err != nil && !ent.IsNotFound(err) {
				return authReply{}, err
			}
		}
		x.store.End(x.current)
		return x.persist(authReply{next: signInPath, event: "sign-out"})
	})
}

var errExchangeExpired = errors.New("sign-in exchange ended")
