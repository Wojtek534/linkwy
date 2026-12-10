package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/session"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

// sessionFixture is a server's store with a member and an admin to sign in.
type sessionFixture struct {
	orm    *ent.Client
	store  *SessionStore
	clock  time.Time
	member *ent.User
	admin  *ent.User
}

func newSessionFixture(t *testing.T) *sessionFixture {
	t.Helper()
	c, _ := tests.NewContainer(t, domain.EditionServer)
	f := &sessionFixture{orm: c.ORM, store: NewSessionStore(c.ORM, domain.EditionServer), clock: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)}
	f.store.now = func() time.Time { return f.clock }
	var err error
	f.member, err = c.ORM.User.Create().SetEmail("member@example.com").Save(t.Context())
	require.NoError(t, err)
	f.admin, err = c.ORM.User.Create().SetEmail("admin@example.com").SetUserRole(domain.UserRoleAdmin).Save(t.Context())
	require.NoError(t, err)
	return f
}

// open returns the session of a request that carries the cookie, or a new one where cookie is nil.
func (f *sessionFixture) open(t *testing.T, cookie *http.Cookie) (*sessions.Session, *http.Request) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(t.Context())
	if cookie != nil {
		request.AddCookie(cookie)
	}
	current, err := f.store.New(request, f.store.Name())
	require.NoError(t, err)
	return current, request
}

// save saves the session and returns the cookie the answer sets.
func (f *sessionFixture) save(t *testing.T, current *sessions.Session, request *http.Request) *http.Cookie {
	t.Helper()
	recorder := httptest.NewRecorder()
	require.NoError(t, f.store.Save(request, recorder, current))
	cookies := recorder.Result().Cookies()
	require.Len(t, cookies, 1)
	return cookies[0]
}

// signIn returns the cookie of a new session of the user.
func (f *sessionFixture) signIn(t *testing.T, owner *ent.User) *http.Cookie {
	t.Helper()
	current, request := f.open(t, nil)
	f.store.SignIn(current, owner.ID)
	return f.save(t, current, request)
}

// It needs the database: a session is a row on the server, and its cookie carries every protective attribute.
func TestSessionStore_KeepsTheSessionOnTheServer(t *testing.T) {
	f := newSessionFixture(t)
	current, request := f.open(t, nil)
	assert.True(t, current.IsNew)
	current.Values["notice"] = "Saved"
	f.store.SignIn(current, f.member.ID)
	cookie := f.save(t, current, request)

	assert.Equal(t, "__Host-linkwy-session", cookie.Name)
	assert.True(t, cookie.Secure)
	assert.True(t, cookie.HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
	assert.Equal(t, "/", cookie.Path)
	assert.Empty(t, cookie.Domain)
	assert.GreaterOrEqual(t, len(cookie.Value), 43, "256 bits, as base64")

	row, err := f.orm.Session.Query().Only(t.Context())
	require.NoError(t, err)
	assert.NotEqual(t, cookie.Value, row.TokenHash, "the row holds the identifier's hash, never the identifier")
	assert.Len(t, row.TokenHash, 64)
	assert.NotContains(t, string(row.Data), cookie.Value)
	require.NotNil(t, row.UserID)
	assert.Equal(t, f.member.ID, *row.UserID)
	require.NotNil(t, row.LastSignInAt)

	again, _ := f.open(t, cookie)
	assert.False(t, again.IsNew)
	id, ok := SessionUserID(again)
	assert.True(t, ok)
	assert.Equal(t, f.member.ID, id)
	assert.Equal(t, "Saved", again.Values["notice"])

	unknown, _ := f.open(t, &http.Cookie{Name: f.store.Name(), Value: "not-a-session"})
	assert.True(t, unknown.IsNew)
	_, ok = SessionUserID(unknown)
	assert.False(t, ok)

	desktop := NewSessionStore(f.orm, domain.EditionDesktop)
	assert.Equal(t, "linkwy-session", desktop.Name(), "plain loopback takes no __Host- cookie")
	assert.False(t, desktop.options().Secure)
}

// It needs the database: the limits are the server's, whatever the cookie says.
func TestSessionStore_EndsASessionPastItsLimits(t *testing.T) {
	tests := []struct {
		name     string
		admin    bool
		idle     time.Duration // since the session was last used
		age      time.Duration // since it began
		inactive bool
		wantUser bool
	}{
		{name: "a member back after a week", idle: 7 * 24 * time.Hour, age: 7 * 24 * time.Hour, wantUser: true},
		{name: "a member idle for fifteen days", idle: 15 * 24 * time.Hour, age: 15 * 24 * time.Hour},
		{name: "a member's session a month old", idle: time.Hour, age: 31 * 24 * time.Hour},
		{name: "an admin back after twenty minutes", admin: true, idle: 20 * time.Minute, age: time.Hour, wantUser: true},
		{name: "an admin idle for forty minutes", admin: true, idle: 40 * time.Minute, age: time.Hour},
		{name: "an admin's session thirteen hours old", admin: true, idle: time.Minute, age: 13 * time.Hour},
		{name: "a user deactivated since", idle: time.Minute, age: time.Hour, inactive: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newSessionFixture(t)
			owner := f.member
			if tt.admin {
				owner = f.admin
			}
			now := f.clock
			f.clock = now.Add(-tt.age) // the session began then
			cookie := f.signIn(t, owner)
			f.clock = now
			require.NoError(t, f.orm.Session.Update().SetLastUsedAt(now.Add(-tt.idle)).Exec(t.Context()))
			if tt.inactive {
				require.NoError(t, f.orm.User.UpdateOne(owner).SetIsActive(false).Exec(t.Context()))
			}

			current, _ := f.open(t, cookie)
			_, ok := SessionUserID(current)
			assert.Equal(t, tt.wantUser, ok)
			rows, err := f.orm.Session.Query().Count(t.Context())
			require.NoError(t, err)
			if tt.wantUser {
				assert.Equal(t, 1, rows)
				row, err := f.orm.Session.Query().Only(t.Context())
				require.NoError(t, err)
				assert.Equal(t, f.clock, row.LastUsedAt.UTC(), "a session in use is marked as used")
			} else {
				assert.Zero(t, rows, "a session past its limits is deleted as it is found")
			}
		})
	}
}

// It needs the database: sign-in renews the identifier, sign-out and a revoke end the session on the server.
func TestSessionStore_RenewsAndEnds(t *testing.T) {
	f := newSessionFixture(t)

	// A visitor's session, as it stands before sign-in.
	current, request := f.open(t, nil)
	before := f.save(t, current, request)

	// Signing in renews it: the identifier planted before opens nothing after.
	current, request = f.open(t, before)
	require.NoError(t, f.store.Renew(t.Context(), current))
	f.store.SignIn(current, f.member.ID)
	after := f.save(t, current, request)
	assert.NotEqual(t, before.Value, after.Value)
	planted, _ := f.open(t, before)
	assert.True(t, planted.IsNew)

	// The server revokes it — an admin's action, a changed password — while a request still holds it.
	held, heldRequest := f.open(t, after)
	_, err := f.orm.Session.Delete().Where(session.UserID(f.member.ID)).Exec(t.Context())
	require.NoError(t, err)
	require.ErrorIs(t, f.store.Save(heldRequest, httptest.NewRecorder(), held), ErrSessionEnded)
	revoked, _ := f.open(t, after)
	_, ok := SessionUserID(revoked)
	assert.False(t, ok, "a copied cookie opens nothing once the row is gone")

	// Signing out ends the session and clears its cookie.
	cookie := f.signIn(t, f.member)
	current, request = f.open(t, cookie)
	f.store.End(current)
	cleared := f.save(t, current, request)
	assert.Empty(t, cleared.Value)
	assert.Negative(t, cleared.MaxAge)
	rows, err := f.orm.Session.Query().Count(t.Context())
	require.NoError(t, err)
	assert.Zero(t, rows)
}

// TestSessionStore_RequiresFreshSignIn checks the inclusive fifteen-minute boundary against a fixed clock.
func TestSessionStore_RequiresFreshSignIn(t *testing.T) {
	f := newSessionFixture(t)
	start := f.clock
	cookie := f.signIn(t, f.admin)
	guard := f.store.RequireFresh()(func(ctx echo.Context) error { return ctx.NoContent(http.StatusOK) })
	for _, tc := range []struct {
		age     time.Duration
		allowed bool
	}{
		{-time.Second, false},
		{15 * time.Minute, true},
		{15*time.Minute + time.Nanosecond, false},
	} {
		f.clock = start.Add(tc.age)
		request := httptest.NewRequest(http.MethodGet, "/admin", nil).WithContext(t.Context())
		request.AddCookie(cookie)
		err := guard(echo.New().NewContext(request, httptest.NewRecorder()))
		assert.Equal(t, tc.allowed, err == nil, "age %s", tc.age)
	}
}
