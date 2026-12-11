package handlers

import (
	"crypto/hmac"
	"crypto/sha1" // #nosec G505 -- independent RFC 6238 test client.
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/session"
	"github.com/wojtek534/linkwy/app/ent/user"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

type loginBrowser struct {
	client *http.Client
	base   string
}

func newLoginBrowser(t *testing.T, server *httptest.Server) loginBrowser {
	t.Helper()
	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	return loginBrowser{&http.Client{Transport: server.Client().Transport, Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, server.URL}
}

type loginPage struct {
	status         int
	location, body string
}

func (b loginBrowser) visit(t *testing.T, path string, fields url.Values) loginPage {
	t.Helper()
	method := http.MethodGet
	if fields != nil {
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(t.Context(), method, b.base+path, strings.NewReader(fields.Encode()))
	require.NoError(t, err)
	req.Header.Set("Accept", "text/html")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	if fields != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := b.client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return loginPage{resp.StatusCode, resp.Header.Get("Location"), string(body)}
}

// post sends a form from a goroutine of its own and returns the status, or 0 where the request failed.
func (b loginBrowser) post(path string, fields url.Values) int {
	req, err := http.NewRequest(http.MethodPost, b.base+path, strings.NewReader(fields.Encode()))
	if err != nil {
		return 0
	}
	req.Header.Set("Accept", "text/html")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := b.client.Do(req)
	if err != nil {
		return 0
	}
	_ = resp.Body.Close()
	return resp.StatusCode
}

func (p loginPage) doc(t *testing.T) *goquery.Document {
	t.Helper()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(p.body))
	require.NoError(t, err)
	return doc
}
func clientCode(t *testing.T, key string) string {
	t.Helper()
	k, err := base32.StdEncoding.DecodeString(key)
	require.NoError(t, err)
	mac := hmac.New(sha1.New, k)
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(time.Now().Unix()/30))
	mac.Write(buf[:])
	d := mac.Sum(nil)
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(d[d[len(d)-1]&15:])&0x7fffffff)%1000000)
}

func TestAuth_TwoAccountsThroughServerRoutes(t *testing.T) {
	router, c, log := newRouter(t, domain.EditionServer)
	c.Config.Backup.Dir = t.TempDir()
	server := httptest.NewTLSServer(router)
	t.Cleanup(server.Close)
	ctx := t.Context()
	admin, member := newLoginBrowser(t, server), newLoginBrowser(t, server)
	const adminEmail = "pat@example.org"
	const pass = "a test fixture with spaces"
	operator := services.NewOperatorAccounts(c.Database.DB)
	adminID, err := operator.CreateFirst(ctx, "Pat", adminEmail, pass)
	require.NoError(t, err)
	const memberEmail = "lin@example.org"

	password := func(b loginBrowser, email, password string) loginPage {
		return b.visit(t, signInPath, url.Values{"email": {email}, "password": {password}, "next": {"/library?type=link"}})
	}
	verify := func(b loginBrowser, code string) loginPage {
		return b.visit(t, continuePath, url.Values{"code": {code}})
	}
	require.Equal(t, "/sign-in?next=%2Flibrary%3Ftype%3Dlink", admin.visit(t, "/library?type=link", nil).location)
	require.Equal(t, continuePath, password(admin, adminEmail, pass).location)
	require.Equal(t, 302, admin.visit(t, "/library", nil).status)
	page := admin.visit(t, continuePath, nil)
	require.Equal(t, 200, page.status)
	link := page.doc(t).Find("a[href^='otpauth://']").AttrOr("href", "")
	uri, err := url.Parse(link)
	require.NoError(t, err)
	key := uri.Query().Get("secret")
	require.Len(t, key, 32)
	assert.Equal(t, 401, verify(admin, "invalid").status)
	code := clientCode(t, key)
	codes := verify(admin, code)
	require.Equal(t, 200, codes.status)
	list := codes.doc(t).Find("li code").Map(func(_ int, s *goquery.Selection) string { return s.Text() })
	require.Len(t, list, 10)
	assert.NotContains(t, admin.visit(t, continuePath, nil).body, list[0])
	require.Equal(t, "/start", admin.visit(t, "/library", nil).location)
	require.Equal(t, "/library", admin.visit(t, "/start", url.Values{"action": {"empty"}}).location)
	require.Equal(t, 200, admin.visit(t, "/library", nil).status)
	require.Equal(t, 200, admin.visit(t, "/admin/user", nil).status)
	owner := c.ORM.User.Query().Where(user.UUID(adminID)).OnlyX(ctx)
	assert.NotContains(t, string(owner.SecondFactorSecret), key)
	for _, row := range c.ORM.RecoveryCode.Query().AllX(ctx) {
		assert.NotContains(t, list, row.CodeHash)
	}
	create := usersPath + "/new"
	fields := url.Values{"name": {"Lin"}, "email": {memberEmail}, "role": {"user"}, "confirmation": {accountTicket(t, admin.visit(t, create, nil))}}
	handoff := admin.visit(t, create, fields)
	require.Equal(t, http.StatusOK, handoff.status)
	temporary := handoff.doc(t).Find("[data-clipboard-value]").AttrOr("data-clipboard-value", "")
	require.NotEmpty(t, temporary)
	require.Equal(t, http.StatusBadRequest, admin.visit(t, create, fields).status)
	reader := c.ORM.User.Query().Where(user.Email(memberEmail)).OnlyX(ctx)
	require.NotContains(t, log.String(), temporary)
	competitor := newLoginBrowser(t, server)
	type attempt struct {
		browser  loginBrowser
		response loginPage
	}
	attempts := make(chan attempt, 2)
	for _, browser := range []loginBrowser{member, competitor} {
		go func() {
			a := attempt{browser: browser}
			defer func() { attempts <- a }()
			a.response = password(browser, memberEmail, temporary)
		}()
	}
	a, b := <-attempts, <-attempts
	require.ElementsMatch(t, []int{303, 401}, []int{a.response.status, b.response.status})
	if b.response.status == 303 {
		a = b
	}
	member = a.browser
	require.Equal(t, continuePath, a.response.location)
	assert.Equal(t, 302, member.visit(t, "/library", nil).status)
	require.Equal(t, 422, member.visit(t, continuePath, url.Values{"password": {temporary}}).status)
	require.Equal(t, 422, member.visit(t, continuePath, url.Values{"password": {"short"}}).status)
	const permanent = "the new member credential"
	require.Equal(t, "/library?type=link", member.visit(t, continuePath, url.Values{"password": {permanent}}).location)
	require.Equal(t, 403, member.visit(t, "/admin/user", nil).status)
	adminLink := newLink(t, c, owner, "Pat's library fixture", "https://example.org/pat")
	memberLink := newLink(t, c, reader, "Lin's library fixture", "https://example.org/lin")
	for _, pair := range []struct {
		b          loginBrowser
		own, other *ent.Document
	}{{admin, adminLink, memberLink}, {member, memberLink, adminLink}} {
		assert.Equal(t, 200, pair.b.visit(t, "/link/"+pair.own.UUID.String(), nil).status)
		path := "/link/" + pair.other.UUID.String()
		assert.Equal(t, 404, pair.b.visit(t, path, nil).status)
		assert.Equal(t, 404, pair.b.visit(t, path+"/delete", url.Values{}).status)
	}
	require.Equal(t, 303, admin.visit(t, backupsPath+"/now", url.Values{}).status)
	files, err := c.Backups.List(ctx, owner.ID)
	require.NoError(t, err)
	require.Len(t, files, 1)
	backup := backupsPath + "/" + files[0].Name
	assert.Equal(t, 200, admin.visit(t, backup, nil).status)
	assert.Equal(t, 404, member.visit(t, backup, nil).status)
	assert.Equal(t, 404, member.visit(t, backup+"/restore", url.Values{fieldConfirmed: {confirmedYes}}).status)
	first, second := newLoginBrowser(t, server), newLoginBrowser(t, server)
	require.Equal(t, continuePath, password(first, adminEmail, pass).location)
	require.Equal(t, continuePath, password(second, adminEmail, pass).location)
	assert.Equal(t, 401, verify(first, code).status)
	out := make(chan int, 2)
	for _, b := range []loginBrowser{first, second} {
		go func() {
			status := 0
			defer func() { out <- status }()
			status = verify(b, list[0]).status
		}()
	}
	assert.ElementsMatch(t, []int{303, 401}, []int{<-out, <-out})
	require.Equal(t, 303, admin.visit(t, "/sign-out", url.Values{}).status)
	assert.Equal(t, 302, admin.visit(t, "/library", nil).status)
	require.Equal(t, continuePath, password(admin, adminEmail, pass).location)
	_, err = operator.ResetFactor(ctx, adminEmail)
	require.NoError(t, err)
	assert.Equal(t, signInPath, verify(admin, list[1]).location)
	require.Equal(t, continuePath, password(admin, adminEmail, pass).location)
	assert.Contains(t, admin.visit(t, continuePath, nil).body, "Set up your authenticator")
	// The same account can sign in elsewhere; changing its password ends both sessions.
	spare := newLoginBrowser(t, server)
	require.Equal(t, 303, password(spare, memberEmail, permanent).status)
	now := time.Now().UTC()
	c.ORM.Session.Update().Where(session.UserID(reader.ID)).SetLastSignInAt(now.Add(-16 * time.Minute)).ExecX(ctx)
	assert.Contains(t, member.visit(t, "/settings/account/factor/enable", url.Values{}).location, signInPath)
	require.Equal(t, 303, password(member, memberEmail, permanent).status)
	const changed = "another new private member phrase"
	require.Equal(t, 303, member.visit(t, "/settings/account/password", url.Values{"password": {changed}}).status)
	assert.Equal(t, 302, spare.visit(t, "/library", nil).status)
	assert.Equal(t, 302, member.visit(t, "/library", nil).status)
	require.Equal(t, 303, password(member, memberEmail, changed).status)
	require.Equal(t, continuePath, member.visit(t, "/settings/account/factor/enable", url.Values{}).location)
	enrol := member.visit(t, continuePath, nil).doc(t)
	href := enrol.Find("a[href^='otpauth://']").AttrOr("href", "")
	app, err := url.Parse(href)
	require.NoError(t, err)
	memberCodes := verify(member, clientCode(t, app.Query().Get("secret"))).doc(t)
	recovery := memberCodes.Find("li code").First().Text()
	require.NotEmpty(t, recovery)
	assert.Equal(t, 302, member.visit(t, "/library", nil).status)
	require.Equal(t, continuePath, password(member, memberEmail, changed).location)
	require.Equal(t, 303, verify(member, recovery).status)
	u, err := url.Parse(server.URL)
	require.NoError(t, err)
	for _, cookie := range member.client.Jar.Cookies(u) {
		assert.NotContains(t, log.String(), cookie.Value)
	}
	require.Equal(t, 303, member.visit(t, "/settings/account/factor/disable", url.Values{}).status)
	assert.Equal(t, 302, member.visit(t, "/library", nil).status)
	require.Equal(t, 303, password(member, memberEmail, changed).status)
	for _, secret := range []string{pass, permanent, changed, key, list[0], list[1], recovery} {
		assert.NotContains(t, log.String(), secret)
	}
}

func TestAuth_LocalReturnAndThrottleBoundaries(t *testing.T) {
	for _, v := range []string{"", "/", "//external.example", "https://external.example", "/%2fexternal.example", "/a/..//external.example", "/a%5cexample", "/sign-in", "/setup", "/api/test", "/%0d%0aexample"} {
		assert.Equal(t, "/library", authReturn(v), v)
	}
	assert.Equal(t, "/library?type=link", authReturn("/library?type=link"))
	now := time.Now().UTC()
	s := sourceFailures{byIP: make(map[string]failureWindow)}
	for i := 1; i <= 100; i++ {
		require.True(t, s.allowed("one", now))
		s.fail("one", now)
		assert.Equal(t, i < 5, s.allowed("one", now))
		assert.True(t, s.allowed("two", now))
		now = now.Add(6 * time.Minute)
	}
	assert.False(t, s.allowed("one", now))
	assert.True(t, s.allowed("one", now.Add(16*time.Minute)))
	for _, count := range []int{4, 5, 99, 100} {
		owner := ent.User{FailedSignIns: count, LastFailedSignInAt: &now}
		assert.Equal(t, count >= 5, accountDelayed(&owner, now))
		assert.Equal(t, count == 100, accountDelayed(&owner, now.Add(time.Hour)))
	}
}

func TestAuth_NeutralRefusalAndForgery(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	hash, err := services.HashAccountPassword("a unique fixture credential")
	require.NoError(t, err)
	c.ORM.User.Create().SetEmail("known@example.org").SetPassword(hash).SaveX(t.Context())
	for _, email := range []string{"known@example.org", "unknown@example.org"} {
		fields := url.Values{"email": {email}, "password": {"incorrect fixture"}}
		req := func(site string) *tests.Response {
			return tests.NewRequest(t, router, signInPath).Host(serverHost).Post(fields).Header("Sec-Fetch-Site", site).Do()
		}
		assert.Equal(t, 403, req("cross-site").Code)
		r := req(sameOrigin)
		assert.Equal(t, 401, r.Code)
		assert.Equal(t, refusal, r.Document().Find("[role=alert]").Text())
		assert.NotContains(t, r.Body.String(), fields.Get("password"))
	}
}

func TestAuth_AccountLockNeedsOperatorReset(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	operator := services.NewOperatorAccounts(c.Database.DB)
	const email = "lock@example.org"
	const pass = "lock boundary fixture password"
	_, err := operator.CreateFirst(t.Context(), "Locked", email, pass)
	require.NoError(t, err)
	owner := c.ORM.User.Query().OnlyX(t.Context())
	prior := time.Now().UTC().Add(-time.Hour)
	c.ORM.User.UpdateOne(owner).SetFailedSignIns(99).SetLastFailedSignInAt(prior).ExecX(t.Context())
	try := func(ip, password string) *tests.Response {
		return tests.NewRequest(t, router, signInPath).Host(serverHost).From(ip).Header("Sec-Fetch-Site", sameOrigin).Post(url.Values{"email": {email}, "password": {password}}).Do()
	}
	assert.Equal(t, 401, try("192.0.2.1:1234", "incorrect").Code)
	require.Equal(t, 100, c.ORM.User.GetX(t.Context(), owner.ID).FailedSignIns)
	assert.Equal(t, 401, try("192.0.2.2:1234", pass).Code)
	const replacement = "recovered lock fixture password"
	_, err = operator.ResetPassword(t.Context(), email, replacement)
	require.NoError(t, err)
	assert.Equal(t, continuePath, try("192.0.2.2:1234", replacement).Header().Get("Location"))
}

// Table 8 case 2: an unknown address and a wrong password get the same answer, cost the same derivation and
// count the same against the sender.
func TestAuth_UnknownAccountGetsEqualWork(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	hash, err := services.HashAccountPassword("a unique fixture credential")
	require.NoError(t, err)
	c.ORM.User.Create().SetEmail("known@example.org").SetPassword(hash).SaveX(t.Context())
	nonce := regexp.MustCompile(`nonce="[^"]*"`)
	try := func(ip, email string) (*tests.Response, time.Duration) {
		start := time.Now()
		r := tests.NewRequest(t, router, signInPath).Host(serverHost).From(ip).Header("Sec-Fetch-Site", sameOrigin).
			Post(url.Values{"email": {email}, "password": {"incorrect fixture"}}).Do()
		return r, time.Since(start)
	}
	// The two senders take turns, so that neither series alone pays the first requests' warming. A known
	// account's first failures also write its failure count, which costs a disk write of varying length; the
	// fastest of each sender's four tries is the derivation's own cost, since noise only ever adds time.
	var knownPage, unknownPage string
	var knownTook, unknownTook []time.Duration
	for range 4 {
		for _, sender := range []struct {
			ip, email string
			page      *string
			took      *[]time.Duration
		}{
			{"192.0.2.10:1", "known@example.org", &knownPage, &knownTook},
			{"192.0.2.11:1", "unknown@example.org", &unknownPage, &unknownTook},
		} {
			r, d := try(sender.ip, sender.email)
			require.Equal(t, http.StatusUnauthorized, r.Code)
			*sender.page = nonce.ReplaceAllString(strings.ReplaceAll(r.Body.String(), sender.email, "{email}"), "")
			*sender.took = append(*sender.took, d)
		}
	}
	known, unknown := slices.Min(knownTook), slices.Min(unknownTook)
	assert.Equal(t, knownPage, unknownPage, "the page says nothing of whether the account exists")
	// Both run one Argon2id derivation; a missing account must not answer in a fraction of the time.
	assert.Greater(t, unknown, known/2, "an unknown account answers as slowly as a known one")
	assert.Greater(t, known, unknown/2, "a known account answers as quickly as an unknown one")
	// The fifth failure from either sender delays the next attempt alike.
	r, _ := try("192.0.2.10:1", "known@example.org")
	s, _ := try("192.0.2.11:1", "unknown@example.org")
	assert.Equal(t, r.Code, s.Code)
	assert.Equal(t, nonce.ReplaceAllString(strings.ReplaceAll(r.Body.String(), "known@example.org", ""), ""), nonce.ReplaceAllString(strings.ReplaceAll(s.Body.String(), "unknown@example.org", ""), ""))
}

// Decision 17 and SY22: a sign-in that succeeds clears none of the sender's failures, and an address or a code
// longer than any account can hold is refused as a failure.
func TestAuth_SuccessKeepsTheSendersFailuresAndFieldsAreCapped(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	operator := services.NewOperatorAccounts(c.Database.DB)
	const email = "own@example.org"
	const pass = "an account of the sender's own"
	_, err := operator.CreateFirst(t.Context(), "Own", email, pass)
	require.NoError(t, err)
	const ip = "192.0.2.20:1"
	try := func(email, password string) *tests.Response {
		return tests.NewRequest(t, router, signInPath).Host(serverHost).From(ip).Header("Sec-Fetch-Site", sameOrigin).
			Post(url.Values{"email": {email}, "password": {password}}).Do()
	}
	for range 3 {
		require.Equal(t, http.StatusUnauthorized, try("victim@example.org", "a guessed password").Code)
	}
	require.Equal(t, continuePath, try(email, pass).Header().Get("Location"), "the sender's own account still signs in")
	long := strings.Repeat("a", maxEmailBytes) + "@example.org"
	r := try(long, "a guessed password")
	assert.Equal(t, http.StatusUnauthorized, r.Code)
	assert.NotContains(t, r.Body.String(), long, "the address is not repeated")
	// Three failures, the success, then the long address: the fifth failure delays the next attempt.
	require.Equal(t, http.StatusUnauthorized, try("victim@example.org", "a guessed password").Code)
	assert.Equal(t, http.StatusUnauthorized, try(email, pass).Code, "the success did not clear the four failures before it")

	// A code longer than a recovery code is refused before it is looked up.
	fresh, freshC, _ := newRouter(t, domain.EditionServer)
	_, err = services.NewOperatorAccounts(freshC.Database.DB).CreateFirst(t.Context(), "Own", email, pass)
	require.NoError(t, err)
	server := httptest.NewTLSServer(fresh)
	t.Cleanup(server.Close)
	b := newLoginBrowser(t, server)
	require.Equal(t, continuePath, b.visit(t, signInPath, url.Values{"email": {email}, "password": {pass}}).location)
	assert.Equal(t, http.StatusUnauthorized, b.visit(t, continuePath, url.Values{"code": {strings.Repeat("A", maxCodeBytes+1)}}).status)
	owner := freshC.ORM.User.Query().OnlyX(t.Context())
	assert.Equal(t, 1, owner.FailedSignIns, "the long code counts against the account")
}

// Table 8 case 3: two exchanges that present the same authenticator code at once open one session, never two.
func TestAuth_ConcurrentAuthenticatorCodeSucceedsOnce(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	server := httptest.NewTLSServer(router)
	t.Cleanup(server.Close)
	const email = "twice@example.org"
	const pass = "a code presented twice fixture"
	_, err := services.NewOperatorAccounts(c.Database.DB).CreateFirst(t.Context(), "Twice", email, pass)
	require.NoError(t, err)
	enrol := newLoginBrowser(t, server)
	require.Equal(t, continuePath, enrol.visit(t, signInPath, url.Values{"email": {email}, "password": {pass}}).location)
	link := enrol.visit(t, continuePath, nil).doc(t).Find("a[href^='otpauth://']").AttrOr("href", "")
	uri, err := url.Parse(link)
	require.NoError(t, err)
	key := uri.Query().Get("secret")
	require.Equal(t, http.StatusOK, enrol.visit(t, continuePath, url.Values{"code": {clientCode(t, key)}}).status)
	// Enrolment spent the current step; take it back so the same code is new to both exchanges below.
	c.ORM.User.Update().Where(user.Email(email)).SetSecondFactorLastStep(0).ExecX(t.Context())

	for round := range 3 {
		first, second := newLoginBrowser(t, server), newLoginBrowser(t, server)
		for _, b := range []loginBrowser{first, second} {
			require.Equal(t, continuePath, b.visit(t, signInPath, url.Values{"email": {email}, "password": {pass}}).location)
		}
		code := clientCode(t, key)
		start := make(chan struct{})
		out := make(chan int, 2)
		for _, b := range []loginBrowser{first, second} {
			go func() {
				<-start
				out <- b.post(continuePath, url.Values{"code": {code}})
			}()
		}
		close(start)
		assert.ElementsMatch(t, []int{http.StatusSeeOther, http.StatusUnauthorized}, []int{<-out, <-out}, "round %d", round)
		c.ORM.User.Update().Where(user.Email(email)).SetSecondFactorLastStep(0).SetFailedSignIns(0).ClearLastFailedSignInAt().ExecX(t.Context())
	}
}
