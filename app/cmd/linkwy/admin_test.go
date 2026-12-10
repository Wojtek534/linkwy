package main

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent/recoverycode"
	"github.com/wojtek534/linkwy/app/ent/session"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/handlers"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func answers(values ...string) operatorPrompt {
	return func(string) (string, error) {
		if len(values) == 0 {
			return "", io.EOF
		}
		answer := values[0]
		values = values[1:]
		return answer, nil
	}
}

// A CLI started on an empty installation cannot turn into a recovery after a competing web submission.
func TestAdmin_RacesWebSetupAndStaysClosedOnRestart(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionServer)
	t.Setenv("LW_HTTP_HOST", "127.0.0.1")
	c.Config.HTTP.Host = "127.0.0.1"
	router, err := handlers.NewRouter(c)
	require.NoError(t, err)
	ctx := t.Context()
	ready, start := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	const password = " a fresh fixture phrase "
	next := answers("Terminal admin", "cli@example.org", password, password)
	go func() {
		done <- runAdmin(ctx, func(label string) (string, error) {
			if label == "Confirm password" {
				close(ready)
				<-start
			}
			return next(label)
		}, io.Discard)
	}()
	select {
	case <-ready:
	case err := <-done:
		t.Fatalf("operator command ended before confirmation: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("operator command did not reach confirmation")
	}
	close(start)
	result := tests.NewRequest(t, router, "/setup").Host("localhost:8080").From("127.0.0.1:10241").
		Header("Sec-Fetch-Site", "same-origin").Post(url.Values{"name": {"Web admin"}, "email": {"web@example.org"}, "password": {password}}).Do()
	err = <-done
	account := c.ORM.User.Query().OnlyX(ctx)
	switch result.Code {
	case http.StatusCreated:
		require.ErrorIs(t, err, services.ErrSetupClosed)
		assert.Equal(t, "web@example.org", account.Email)
	case http.StatusNotFound:
		require.NoError(t, err)
		assert.Equal(t, "cli@example.org", account.Email)
	default:
		t.Fatalf("unexpected setup status %d, CLI error %v", result.Code, err)
	}
	require.Equal(t, domain.UserRoleAdmin, account.UserRole)
	// A new application instance on the same files reads setup's durable state.
	again, err := services.NewContainer(ctx, "test")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, again.Shutdown(ctx)) })
	restarted, err := handlers.NewRouter(again)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, tests.NewRequest(t, restarted, "/setup").Host("localhost:8080").From("127.0.0.1:10242").Do().Code)
	assert.Equal(t, 1, again.ORM.User.Query().CountX(ctx))
}

func TestAdmin_RecoveryScopesRevocationAndRollsBackOnFailure(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionServer)
	ctx := t.Context()
	var output bytes.Buffer
	runWith := func(input ...string) error { return runAdmin(ctx, answers(input...), &output) }
	const original = "a long original test phrase"
	const changed = "a different long test phrase"
	require.NoError(t, runWith("Operator", "admin@example.org", original, original))
	admin := c.ORM.User.Query().OnlyX(ctx)
	member := c.ORM.User.Create().SetEmail("member@example.org").SaveX(ctx)
	factor, err := c.Secrets.Seal("fixture authenticator")
	require.NoError(t, err)
	c.ORM.User.UpdateOne(admin).SetFailedSignIns(100).SetLastFailedSignInAt(time.Now()).SetMustChangePassword(true).
		SetSecondFactorSecret(factor).SetSecondFactorConfirmedAt(time.Now()).SaveX(ctx)
	for _, id := range []int{admin.ID, member.ID} {
		c.ORM.RecoveryCode.Create().SetUserID(id).SetCodeHash(strings.Repeat("x", id)).SaveX(ctx)
		c.ORM.Session.Create().SetUserID(id).SetTokenHash(strings.Repeat("s", id)).SaveX(ctx)
	}
	require.Error(t, runWith("password", admin.Email, changed, "different confirmation"))
	require.Error(t, runWith("factor", admin.Email, "cancel"))
	require.ErrorIs(t, runWith("password", member.Email, changed, changed), services.ErrOperatorAccount)
	// A storage failure after changing the password must leave the old credential and sessions together.
	_, err = c.Database.DB.ExecContext(ctx, `CREATE TRIGGER stop_revoke BEFORE DELETE ON sessions BEGIN SELECT RAISE(ABORT,'test interruption'); END`)
	require.NoError(t, err)
	require.Error(t, runWith("password", admin.Email, changed, changed))
	require.Equal(t, admin.Password, c.ORM.User.GetX(ctx, admin.ID).Password)
	require.Equal(t, 2, c.ORM.Session.Query().CountX(ctx))
	_, err = c.Database.DB.ExecContext(ctx, `DROP TRIGGER stop_revoke`)
	require.NoError(t, err)
	require.NoError(t, runWith("password", admin.Email, changed, changed))
	updated := c.ORM.User.GetX(ctx, admin.ID)
	assert.NotEqual(t, admin.Password, updated.Password)
	assert.Zero(t, updated.FailedSignIns)
	assert.Nil(t, updated.LastFailedSignInAt)
	assert.False(t, updated.MustChangePassword)
	assert.Equal(t, factor, updated.SecondFactorSecret)
	assert.Equal(t, 2, c.ORM.RecoveryCode.Query().CountX(ctx))
	assert.Zero(t, c.ORM.Session.Query().Where(session.UserID(admin.ID)).CountX(ctx))
	c.ORM.Session.Create().SetUserID(admin.ID).SetTokenHash("new-fixture-session").SaveX(ctx)
	require.NoError(t, runWith("factor", admin.Email, "RESET"))
	after := c.ORM.User.GetX(ctx, admin.ID)
	assert.Equal(t, updated.Password, after.Password)
	assert.Empty(t, after.SecondFactorSecret)
	assert.Nil(t, after.SecondFactorConfirmedAt)
	assert.Zero(t, c.ORM.RecoveryCode.Query().Where(recoverycode.UserID(admin.ID)).CountX(ctx))
	assert.Equal(t, member.ID, c.ORM.RecoveryCode.Query().OnlyX(ctx).UserID)
	assert.Equal(t, member.ID, *c.ORM.Session.Query().OnlyX(ctx).UserID)
	for _, secret := range []string{original, changed, after.Password, "fixture authenticator"} {
		assert.NotContains(t, output.String(), secret)
	}
	c.ORM.User.UpdateOne(admin).SetIsActive(false).SaveX(ctx)
	require.ErrorIs(t, runWith("factor", admin.Email, "RESET"), services.ErrOperatorAccount)
	t.Setenv("LW_EDITION", "desktop")
	require.Error(t, runAdmin(ctx, func(string) (string, error) {
		t.Fatal("desktop recovery prompted")
		return "", errors.New("unexpected prompt")
	}, io.Discard))
}
