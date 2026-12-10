package middleware

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/gob"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/session"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

const (
	sessionCookie    = "linkwy-session"
	sessionTokenSize = 32 // bytes of the cookie's identifier: 256 bits from the system's random source

	// A session's limits, kept on the server: an admin's is short, since it opens the admin area.
	sessionAdminIdle  = 30 * time.Minute
	sessionAdminLife  = 12 * time.Hour
	sessionMemberIdle = 14 * 24 * time.Hour
	sessionMemberLife = 30 * 24 * time.Hour
	// sessionTouchEvery is how stale a session's last use may grow before a request writes it again: a read then
	// costs no write, and the idle limits are far coarser than this.
	sessionTouchEvery = time.Minute

	// The values a session's user and last sign-in stand under while a request holds it. They are kept in the
	// row's own columns, never in its encoded values, so the server can end every session of one user.
	sessionValueUserID     = "linkwy.user_id"
	sessionValueSignedInAt = "linkwy.signed_in_at"
)

// ErrSessionEnded reports a session that was ended on the server while a request still held it.
var ErrSessionEnded = errors.New("the session has ended")

// SessionStore keeps a server's sessions in the database. The cookie carries a random identifier and nothing
// else; the row holds the identifier's hash, so a copy of the database opens no session.
type SessionStore struct {
	orm     *ent.Client
	edition domain.Edition
	now     func() time.Time
}

// NewSessionStore returns the store on the program's database.
func NewSessionStore(orm *ent.Client, edition domain.Edition) *SessionStore {
	gob.Register(time.Time{})
	gob.Register([]string{})
	return &SessionStore{orm: orm, edition: edition, now: func() time.Time { return time.Now().UTC() }}
}

// Name returns the name of the session's cookie.
func (s *SessionStore) Name() string {
	return cookieName(s.edition, sessionCookie)
}

// Get returns the request's session, read once however often it is asked for.
func (s *SessionStore) Get(r *http.Request, name string) (*sessions.Session, error) {
	return sessions.GetRegistry(r).Get(s, name)
}

// New returns the session the request's cookie names, or a new, empty one where the cookie is missing, unknown
// or past its limits. It fails only where the database does, and then the caller must refuse the request.
func (s *SessionStore) New(r *http.Request, name string) (*sessions.Session, error) {
	current := sessions.NewSession(s, name)
	current.Options = s.options()
	current.IsNew = true
	cookie, err := r.Cookie(name)
	if err != nil || cookie.Value == "" {
		return current, nil
	}
	row, err := s.load(r.Context(), cookie.Value)
	if err != nil {
		return current, err
	}
	if row == nil {
		return current, nil
	}
	if len(row.Data) > 0 {
		values := map[string]any{}
		if err := gob.NewDecoder(bytes.NewReader(row.Data)).Decode(&values); err != nil {
			return current, fmt.Errorf("reading the session's values: %w", err)
		}
		for key, value := range values {
			current.Values[key] = value
		}
	}
	if row.UserID != nil {
		current.Values[sessionValueUserID] = *row.UserID
	}
	if row.LastSignInAt != nil {
		current.Values[sessionValueSignedInAt] = *row.LastSignInAt
	}
	current.ID = cookie.Value
	current.IsNew = false
	return current, nil
}

// Save writes the session and sends its cookie. A session with a negative MaxAge is ended: its row is deleted
// and its cookie cleared. A new session is given its identifier here.
func (s *SessionStore) Save(r *http.Request, w http.ResponseWriter, current *sessions.Session) error {
	cookie, err := s.Persist(r.Context(), current)
	if err == nil {
		http.SetCookie(w, cookie)
	}
	return err
}

// Persist returns the cookie separately so a credential transaction can commit before sending it.
func (s *SessionStore) Persist(ctx context.Context, current *sessions.Session) (*http.Cookie, error) {
	if current.Options.MaxAge < 0 {
		if err := s.delete(ctx, current.ID); err != nil {
			return nil, err
		}
		return sessions.NewCookie(current.Name(), "", current.Options), nil
	}
	data, err := encodeSessionValues(current.Values)
	if err != nil {
		return nil, err
	}
	userID, signedInAt := sessionUser(current)
	now := s.now()
	if current.ID == "" {
		token, err := newSessionToken()
		if err != nil {
			return nil, err
		}
		create := s.orm.Session.Create().
			SetTokenHash(hashSessionToken(token)).
			SetData(data).
			SetCreatedAt(now).
			SetLastUsedAt(now).
			SetNillableUserID(userID).
			SetNillableLastSignInAt(signedInAt)
		if _, err := create.Save(ctx); err != nil {
			return nil, fmt.Errorf("saving the session: %w", err)
		}
		current.ID = token
	} else {
		update := s.orm.Session.Update().
			Where(session.TokenHash(hashSessionToken(current.ID))).
			SetData(data).
			SetLastUsedAt(now)
		if userID != nil {
			update.SetUserID(*userID)
		}
		if signedInAt != nil {
			update.SetLastSignInAt(*signedInAt)
		}
		changed, err := update.Save(ctx)
		if err != nil {
			return nil, fmt.Errorf("saving the session: %w", err)
		}
		if changed == 0 {
			return nil, ErrSessionEnded
		}
	}
	return sessions.NewCookie(current.Name(), current.ID, current.Options), nil
}

// Renew gives the session a new identifier at its next save and ends the old one now: a sign-in and any change
// of what its user may do call it, so an identifier planted before never opens the session after.
func (s *SessionStore) Renew(ctx context.Context, current *sessions.Session) error {
	if err := s.delete(ctx, current.ID); err != nil {
		return err
	}
	current.ID = ""
	return nil
}

// SignIn records the user in the session, with the time the password was given.
func (s *SessionStore) SignIn(current *sessions.Session, userID int) {
	current.Values[sessionValueUserID] = userID
	current.Values[sessionValueSignedInAt] = s.now()
}

// End marks the session to be ended at its next save.
func (s *SessionStore) End(current *sessions.Session) {
	current.Options.MaxAge = -1
}

// SessionUserID returns the number of the user the session belongs to, and false where nobody has signed in.
func SessionUserID(current *sessions.Session) (int, bool) {
	id, ok := current.Values[sessionValueUserID].(int)
	_, full := current.Values[sessionValueSignedInAt].(time.Time)
	return id, ok && full
}

// options returns the attributes of the session's cookie. Its own age is the longest a session may live; the
// limits that count are checked on the server at every request.
func (s *SessionStore) options() *sessions.Options {
	return &sessions.Options{
		Path:     "/",
		MaxAge:   int(sessionMemberLife.Seconds()),
		Secure:   s.edition == domain.EditionServer,
		HttpOnly: true,
		SameSite: cookieSameSite,
	}
}

// load returns the row of the session the token names, or nil where there is none any more: an unknown token, a
// session past its idle or absolute limit, or one whose user is no longer active. A session past its limits is
// deleted as it is found.
func (s *SessionStore) load(ctx context.Context, token string) (*ent.Session, error) {
	row, err := s.orm.Session.Query().
		Where(session.TokenHash(hashSessionToken(token))).
		WithUser().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading the session: %w", err)
	}
	idle, life := sessionMemberIdle, sessionMemberLife
	owner := row.Edges.User
	if owner != nil && owner.UserRole == domain.UserRoleAdmin {
		idle, life = sessionAdminIdle, sessionAdminLife
	}
	now := s.now()
	pendingExpired := row.UserID != nil && row.LastSignInAt == nil && now.Sub(row.CreatedAt) > 10*time.Minute
	ended := pendingExpired || now.Sub(row.LastUsedAt) > idle || now.Sub(row.CreatedAt) > life || (owner != nil && !owner.IsActive)
	if ended {
		return nil, s.delete(ctx, token)
	}
	if now.Sub(row.LastUsedAt) > sessionTouchEvery {
		if err := s.orm.Session.UpdateOneID(row.ID).SetLastUsedAt(now).Exec(ctx); err != nil {
			return nil, fmt.Errorf("marking the session as used: %w", err)
		}
	}
	return row, nil
}

// delete ends the session the token names; one that is already gone is no error.
func (s *SessionStore) delete(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	if _, err := s.orm.Session.Delete().Where(session.TokenHash(hashSessionToken(token))).Exec(ctx); err != nil {
		return fmt.Errorf("ending the session: %w", err)
	}
	return nil
}

// sessionUser returns the user and the last sign-in the session carries, each nil where it has none.
func sessionUser(current *sessions.Session) (*int, *time.Time) {
	var userID *int
	if id, ok := current.Values[sessionValueUserID].(int); ok {
		userID = &id
	}
	var signedInAt *time.Time
	if at, ok := current.Values[sessionValueSignedInAt].(time.Time); ok {
		signedInAt = &at
	}
	return userID, signedInAt
}

// encodeSessionValues returns the session's values as the row keeps them: all but the user and the sign-in,
// which have columns of their own. A key that is no string cannot be kept.
func encodeSessionValues(values map[any]any) ([]byte, error) {
	kept := map[string]any{}
	for key, value := range values {
		name, ok := key.(string)
		if !ok {
			return nil, fmt.Errorf("saving the session: the key %v is not a string", key)
		}
		if name != sessionValueUserID && name != sessionValueSignedInAt {
			kept[name] = value
		}
	}
	if len(kept) == 0 {
		return nil, nil
	}
	var out bytes.Buffer
	if err := gob.NewEncoder(&out).Encode(kept); err != nil {
		return nil, fmt.Errorf("saving the session's values: %w", err)
	}
	return out.Bytes(), nil
}

// newSessionToken returns a new random identifier for a session's cookie.
func newSessionToken() (string, error) {
	token := make([]byte, sessionTokenSize)
	if _, err := rand.Read(token); err != nil {
		return "", fmt.Errorf("making the session's identifier: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(token), nil
}

// hashSessionToken returns the form a session's identifier is stored in.
func hashSessionToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// RequireFresh checks the server-side sign-in time before each protected page or action.
// The desktop's single local user does not sign in.
func (s *SessionStore) RequireFresh() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			if s.edition == domain.EditionServer {
				current, err := s.Get(ctx.Request(), s.Name())
				if err != nil {
					return domain.NewInternalError(err)
				}
				if !FreshSession(current, s.now()) {
					return domain.NewAuthenticationError("Sign in again to continue.")
				}
			}
			return next(ctx)
		}
	}
}

// Restrict associates a pending session with its owner for revocation without granting access to library routes.
func (s *SessionStore) Restrict(current *sessions.Session, id int) {
	current.Values[sessionValueUserID] = id
	delete(current.Values, sessionValueSignedInAt)
}

// PendingOwner returns the owner only while another credential step is due.
func PendingOwner(current *sessions.Session) (int, bool) {
	id, at := sessionUser(current)
	if id == nil || at != nil {
		return 0, false
	}
	return *id, true
}

// FreshUntil gives the deadline shared by a signed-in request and any pending factor change it starts.
func FreshUntil(current *sessions.Session) time.Time {
	id, at := sessionUser(current)
	if id == nil || at == nil {
		return time.Time{}
	}
	return at.Add(15 * time.Minute)
}

// FreshSession reports whether this fully signed-in session can change credentials.
func FreshSession(current *sessions.Session, now time.Time) bool {
	until := FreshUntil(current)
	return !until.IsZero() && !now.Before(until.Add(-15*time.Minute)) && !now.After(until)
}
