package handlers

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent/session"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func TestAccount_ProfileStaysWithTheOwnerAndInstallation(t *testing.T) {
	desktop, local, _ := newRouter(t, domain.EditionDesktop)
	router, c, _ := newRouter(t, domain.EditionServer)
	ctx := t.Context()
	owner := c.ORM.User.Create().SetEmail("owner@example.org").SaveX(ctx)
	other := c.ORM.User.Create().SetEmail("other@example.org").SetName("Another reader").SaveX(ctx)
	cookie := signIn(t, c, owner)
	save := func(handler http.Handler, host string, cookie *http.Cookie, name string) *tests.Response {
		req := tests.NewRequest(t, handler, "/settings/account/name").Host(host).Header("Sec-Fetch-Site", sameOrigin)
		if cookie != nil {
			req.Cookie(cookie)
		}
		return req.Post(url.Values{"name": {name}, "user_id": {"2"}}).Do()
	}
	require.Equal(t, http.StatusUnauthorized, save(router, serverHost, nil, "Guest").Code)
	require.Equal(t, http.StatusSeeOther, save(router, serverHost, cookie, " Renée ").Code)
	require.Equal(t, http.StatusSeeOther, save(desktop, tests.DesktopHost, nil, "Local reader").Code)
	get := tests.NewRequest(t, desktop, "/settings/account").Do()
	assert.Equal(t, "Local reader", get.Document().Find("main input[name=name]").AttrOr("value", ""))
	assert.Equal(t, "Local reader", local.ORM.User.GetX(ctx, local.LocalUser.ID).Name)
	assert.Equal(t, "Renée", c.ORM.User.GetX(ctx, owner.ID).Name)
	assert.Equal(t, "Another reader", c.ORM.User.GetX(ctx, other.ID).Name)
	invalid := save(router, serverHost, cookie, strings.Repeat("é", 51))
	require.Equal(t, http.StatusUnprocessableEntity, invalid.Code)
	assert.Equal(t, "Renée", c.ORM.User.GetX(ctx, owner.ID).Name)
}

func TestAccount_DeletionBelongsToFreshMember(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	ctx := t.Context()
	member := c.ORM.User.Create().SetEmail("request@example.org").SaveX(ctx)
	other := c.ORM.User.Create().SetEmail("unaffected@example.org").SaveX(ctx)
	cookie := signIn(t, c, member)
	const path = "/settings/account/deletion"
	get := func(path string) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	post := func(action string, values url.Values) *tests.Response {
		return tests.NewRequest(t, router, path+"/"+action).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	assert.Contains(t, get(path).Body.String(), "server-managed backups")
	require.Equal(t, http.StatusBadRequest, post("request", url.Values{}).Code)
	require.Equal(t, http.StatusForbidden, tests.NewRequest(t, router, path+"/request").Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", "cross-site").Post(url.Values{"confirmed": {"yes"}}).Do().Code)
	fields := url.Values{"confirmed": {"yes"}, "user_id": {strconv.Itoa(other.ID)}}
	require.Equal(t, http.StatusSeeOther, post("request", fields).Code)
	due := c.ORM.User.GetX(ctx, member.ID).ScheduledDeletionAt
	require.NotNil(t, due)
	require.Nil(t, c.ORM.User.GetX(ctx, other.ID).ScheduledDeletionAt)
	assert.Contains(t, get("/settings/account").Body.String(), due.UTC().Format("2 January 2006"))
	require.Equal(t, http.StatusSeeOther, post("cancel", url.Values{}).Code)
	require.Nil(t, c.ORM.User.GetX(ctx, member.ID).ScheduledDeletionAt)
	c.ORM.Session.Update().Where(session.UserID(member.ID)).SetLastSignInAt(time.Now().Add(-16 * time.Minute)).ExecX(ctx)
	require.Contains(t, post("request", fields).Header().Get("Location"), signInPath)
	require.Nil(t, c.ORM.User.GetX(ctx, member.ID).ScheduledDeletionAt)
	desktop, _, _ := newRouter(t, domain.EditionDesktop)
	assert.Equal(t, 404, tests.NewRequest(t, desktop, path).Do().Code)
	assert.Equal(t, 404, tests.NewRequest(t, desktop, path+"/request").Post(fields).Do().Code)
}

// The profile flow is scoped to the signed-in account, confirms once and preserves its library.
func TestAccount_ProfileExportPreviewApplyAndCancel(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	ctx := t.Context()
	owner := c.ORM.User.Create().SetEmail("look-owner@example.org").SaveX(ctx)
	other := c.ORM.User.Create().SetEmail("look-target@example.org").SaveX(ctx)
	require.NoError(t, c.Repository.AppearanceRepository.SetNote(ctx, owner.ID, domain.NoteDisplay{Width: domain.NoteWidthWide, Code: domain.NoteCodePlain}))
	newLink(t, c, other, "Keep this link", "https://example.org/kept")
	sourceCookie, targetCookie := signIn(t, c, owner), signIn(t, c, other)
	get := func(path string, cookie *http.Cookie) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Do()
	}
	post := func(path string, values url.Values, cookie *http.Cookie) *tests.Response {
		return tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("Sec-Fetch-Site", sameOrigin).Post(values).Do()
	}
	upload := func(raw []byte) *tests.Response {
		return tests.NewRequest(t, router, "/settings/account/profile").Host(serverHost).Cookie(targetCookie).Header("Sec-Fetch-Site", sameOrigin).PostFile("file", "profile.zip", raw).Do()
	}
	account := get("/settings/account", sourceCookie)
	assert.Equal(t, 1, account.Document().Find(`a[href="/settings/account/profile.zip"]`).Length())
	download := get("/settings/account/profile.zip", sourceCookie)
	require.Equal(t, http.StatusOK, download.Code, download.Body.String())
	assert.Regexp(t, `^attachment; filename=linkwy-profile-\d{4}-\d{2}-\d{2}\.zip$`, download.Header().Get("Content-Disposition"))
	assert.Equal(t, "application/zip", download.Header().Get("Content-Type"))
	assert.Equal(t, "private, no-store", download.Header().Get("Cache-Control"))
	assert.Equal(t, "nosniff", download.Header().Get("X-Content-Type-Options"))
	sent := upload(download.Body.Bytes())
	require.Equal(t, http.StatusSeeOther, sent.Code, sent.Body.String())
	location := sent.Header().Get("Location")
	preview := get(location, targetCookie)
	require.Equal(t, http.StatusOK, preview.Code, preview.Body.String())
	assert.Equal(t, 13, preview.Document().Find("tbody tr").Length())
	token := preview.Document().Find(`input[name="token"]`).First().AttrOr("value", "")
	stamp := preview.Document().Find(`input[name="stamp"]`).AttrOr("value", "")
	require.NotEmpty(t, token)
	require.NotEmpty(t, stamp)
	fields := url.Values{"token": {token}, "stamp": {stamp}, "user_id": {strconv.Itoa(owner.ID)}}
	stolen := get(location, sourceCookie)
	assert.Equal(t, http.StatusUnprocessableEntity, stolen.Code)
	assert.Equal(t, http.StatusUnprocessableEntity, post("/settings/account/profile/apply", fields, sourceCookie).Code)
	row, err := c.Repository.AppearanceRepository.GetAppearance(ctx, other.ID)
	require.NoError(t, err)
	assert.Empty(t, row.NoteWidth, "preview changes nothing")
	assert.Equal(t, http.StatusForbidden, tests.NewRequest(t, router, "/settings/account/profile/apply").Host(serverHost).Cookie(targetCookie).Header("Sec-Fetch-Site", "cross-site").Post(fields).Do().Code)
	require.Equal(t, http.StatusSeeOther, post("/settings/account/profile/apply", fields, targetCookie).Code)
	row, err = c.Repository.AppearanceRepository.GetAppearance(ctx, other.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.NoteWidthWide, row.NoteWidth)
	assert.Equal(t, 1, documentsOf(t, c, other))
	assert.Contains(t, get("/settings/account?saved=profile", targetCookie).Body.String(), "Profile applied")
	assert.Equal(t, http.StatusUnprocessableEntity, post("/settings/account/profile/apply", fields, targetCookie).Code, "replay cannot apply twice")
	// A stale preview remains waiting and offers updated choices rather than changing the account.
	sent = upload(download.Body.Bytes())
	preview = get(sent.Header().Get("Location"), targetCookie)
	staleToken := preview.Document().Find(`input[name="token"]`).First().AttrOr("value", "")
	staleStamp := preview.Document().Find(`input[name="stamp"]`).AttrOr("value", "")
	require.NoError(t, c.Repository.AppearanceRepository.SetNote(ctx, other.ID, domain.NoteDisplay{}))
	stale := post("/settings/account/profile/apply", url.Values{"token": {staleToken}, "stamp": {staleStamp}}, targetCookie)
	assert.Equal(t, http.StatusConflict, stale.Code)
	assert.Contains(t, stale.Body.String(), "Check the updated choices")
	assert.Equal(t, http.StatusOK, get(sent.Header().Get("Location"), targetCookie).Code)
	// Cancellation consumes no settings, and another account cannot cancel the owner's token.
	sent = upload(download.Body.Bytes())
	preview = get(sent.Header().Get("Location"), targetCookie)
	token = preview.Document().Find(`input[name="token"]`).First().AttrOr("value", "")
	require.Equal(t, http.StatusSeeOther, post("/settings/account/profile/cancel", url.Values{"token": {token}}, sourceCookie).Code)
	require.Equal(t, http.StatusOK, get(sent.Header().Get("Location"), targetCookie).Code)
	require.Equal(t, http.StatusSeeOther, post("/settings/account/profile/cancel", url.Values{"token": {token}}, targetCookie).Code)
	assert.Equal(t, http.StatusUnprocessableEntity, get(sent.Header().Get("Location"), targetCookie).Code)
	assert.Equal(t, http.StatusUnprocessableEntity, upload([]byte("not a zip")).Code)
	assert.Equal(t, http.StatusUnauthorized, tests.NewRequest(t, router, "/settings/account/profile.zip").Host(serverHost).Do().Code)
	// A failed database write rolls back and never prints its internal cause into the page.
	sent = upload(download.Body.Bytes())
	preview = get(sent.Header().Get("Location"), targetCookie)
	failedToken := preview.Document().Find(`input[name="token"]`).First().AttrOr("value", "")
	failedStamp := preview.Document().Find(`input[name="stamp"]`).AttrOr("value", "")
	_, err = c.Database.DB.ExecContext(ctx, `CREATE TRIGGER refuse_profile BEFORE UPDATE ON user_appearances BEGIN SELECT RAISE(ABORT, 'private database cause'); END;`)
	require.NoError(t, err)
	failed := post("/settings/account/profile/apply", url.Values{"token": {failedToken}, "stamp": {failedStamp}}, targetCookie)
	assert.Equal(t, http.StatusInternalServerError, failed.Code)
	assert.NotContains(t, failed.Body.String(), "private database cause")
	row, err = c.Repository.AppearanceRepository.GetAppearance(ctx, other.ID)
	require.NoError(t, err)
	assert.Empty(t, row.NoteWidth)
	// The same controls work in the desktop edition without a server session.
	desktop, _, _ := newRouter(t, domain.EditionDesktop)
	assert.Equal(t, http.StatusOK, tests.NewRequest(t, desktop, "/settings/account/profile.zip").Do().Code)
}
