package handlers

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/middleware"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

const serverHost = "linkwy.example"

// probe returns a route that answers 200 and counts how often it ran.
func probe(method, path string, guard Guard, ran *int) Route {
	return Route{Method: method, Path: path, Name: "probe " + method + " " + path, Guard: guard, Handler: func(ctx echo.Context) error {
		*ran++
		return ctx.String(http.StatusOK, "ran")
	}}
}

// newRouter builds the container of the edition and the program's router on it, with the extra routes.
func newRouter(t *testing.T, edition domain.Edition, extra ...Route) (*echo.Echo, *services.Container, *bytes.Buffer) {
	t.Helper()
	c, log := tests.NewContainer(t, edition)
	router, err := NewRouter(c, extra...)
	require.NoError(t, err)
	return router, c, log
}

// enrolledAdmin is a server account with a confirmed, sealed test factor.
func enrolledAdmin(t *testing.T, c *services.Container) *ent.User {
	t.Helper()
	sealed, err := c.Secrets.Seal(rand.Text())
	require.NoError(t, err)
	return c.ORM.User.Create().SetEmail("admin@example.com").SetUserRole(domain.UserRoleAdmin).
		SetSecondFactorSecret(sealed).SetSecondFactorConfirmedAt(time.Now().UTC()).SaveX(t.Context())
}

// signIn returns the cookie of a new session of the user, made as a sign-in will make it.
func signIn(t *testing.T, c *services.Container, owner *ent.User) *http.Cookie {
	t.Helper()
	store := middleware.NewSessionStore(c.ORM, c.Config.Edition)
	request := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(t.Context())
	current, err := store.New(request, store.Name())
	require.NoError(t, err)
	store.SignIn(current, owner.ID)
	recorder := httptest.NewRecorder()
	require.NoError(t, store.Save(request, recorder, current))
	return recorder.Result().Cookies()[0]
}

// It needs the database: every answer — a page, an error, a redirect, a refusal — must carry every header.
func TestRouter_SetsEveryHeaderOnEveryAnswer(t *testing.T) {
	desktop, _, _ := newRouter(t, domain.EditionDesktop)
	tls, _, _ := newRouter(t, domain.EditionServer)

	answers := []struct {
		name       string
		response   *tests.Response
		wantStatus int
		wantHSTS   bool
	}{
		{name: "a page", response: tests.NewRequest(t, desktop, "/dashboard").Do(), wantStatus: http.StatusOK},
		{name: "an answer in plain text", response: tests.NewRequest(t, desktop, "/up").Do(), wantStatus: http.StatusOK},
		{name: "an error", response: tests.NewRequest(t, desktop, "/no-such-page").Do(), wantStatus: http.StatusNotFound},
		{name: "a redirect", response: tests.NewRequest(t, desktop, "/up/").Do(), wantStatus: http.StatusPermanentRedirect},
		{name: "the way to the library", response: tests.NewRequest(t, desktop, "/").Do(), wantStatus: http.StatusFound},
		{name: "a refusal of another host", response: tests.NewRequest(t, desktop, "/").Host("evil.example").Do(), wantStatus: http.StatusForbidden},
		{name: "a wrong method", response: tests.NewRequest(t, desktop, "/up").Post(url.Values{}).Do(), wantStatus: http.StatusNotFound},
		{name: "a server's refusal over HTTPS", response: tests.NewRequest(t, tls, "/").Host(serverHost).Header("X-Forwarded-Proto", "https").Do(), wantStatus: http.StatusUnauthorized, wantHSTS: true},
		{name: "a server's answer over plain HTTP", response: tests.NewRequest(t, tls, "/up").Host(serverHost).Do(), wantStatus: http.StatusOK},
	}
	for _, tt := range answers {
		t.Run(tt.name, func(t *testing.T) {
			header := tt.response.Header()
			assert.Equal(t, tt.wantStatus, tt.response.Code)

			policy := header.Get("Content-Security-Policy")
			for _, part := range []string{"default-src 'none'", "script-src 'nonce-", "object-src 'none'", "base-uri 'none'", "frame-ancestors 'none'", "form-action 'self'"} {
				assert.Contains(t, policy, part)
			}
			assert.NotContains(t, policy, "unsafe")
			assert.NotContains(t, policy, "*")
			assert.Equal(t, "nosniff", header.Get("X-Content-Type-Options"))
			assert.Equal(t, "no-referrer", header.Get("Referrer-Policy"))
			assert.Contains(t, header.Get("Permissions-Policy"), "camera=()")
			assert.Len(t, header.Get("X-Request-Id"), 32)
			assert.Equal(t, "no-store", header.Get("Cache-Control"), "no cache keeps an answer of the app")
			assert.Empty(t, header.Get("Server"), "no header names the software")
			assert.Empty(t, header.Get("X-Powered-By"))
			if tt.wantHSTS {
				assert.Equal(t, "max-age=63072000; includeSubDomains", header.Get("Strict-Transport-Security"))
			} else {
				assert.Empty(t, header.Get("Strict-Transport-Security"))
			}
		})
	}

	first := tests.NewRequest(t, desktop, "/").Do().Header().Get("Content-Security-Policy")
	second := tests.NewRequest(t, desktop, "/").Do().Header().Get("Content-Security-Policy")
	assert.NotEqual(t, first, second, "every answer has a nonce of its own")
}

// It needs the database: a page of the app, whole and as htmx asks for it.
func TestRouter_ServesThePage(t *testing.T) {
	router, _, _ := newRouter(t, domain.EditionDesktop)

	whole := tests.NewRequest(t, router, "/dashboard").Do()
	require.Equal(t, http.StatusOK, whole.Code)
	document := whole.Document()
	assert.Equal(t, 1, document.Find("h1").Length(), "one H1 a page")
	assert.Equal(t, "Dashboard", document.Find("h1").Text())
	assert.Equal(t, "Dashboard | Linkwy", document.Find("title").Text())
	assert.Equal(t, "en", document.Find("html").AttrOr("lang", ""))
	assert.Zero(t, document.Find("script:not([src]), script:not([nonce]), style, [style]").Length(), "nothing inline, and no script without the nonce")

	part := tests.NewRequest(t, router, "/dashboard").Header("HX-Request", "true").Do()
	require.Equal(t, http.StatusOK, part.Code)
	assert.NotContains(t, part.Body.String(), "<html")
	assert.NotContains(t, part.Body.String(), "lw-sidebar", "htmx gets the page without its frame")
	assert.Equal(t, "Dashboard", part.Document().Find("h1").Text())

	localhost := tests.NewRequest(t, router, "/dashboard").Host("localhost:8455").Do()
	assert.Equal(t, http.StatusOK, localhost.Code, "the desktop answers to both of its own names")
	otherPort := tests.NewRequest(t, router, "/dashboard").Host("127.0.0.1:9999").Do()
	assert.Equal(t, http.StatusForbidden, otherPort.Code)
}

// It needs the database: a route nobody chose a guard for must stop the router from being built.
func TestNewRouter_RefusesARouteThatIsNotWhole(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionDesktop)
	ok := func(ctx echo.Context) error { return ctx.NoContent(http.StatusNoContent) }

	cases := []struct {
		name    string
		routes  []Route
		wantErr string
	}{
		{name: "no guard", routes: []Route{{Method: http.MethodGet, Path: "/open", Name: "open", Handler: ok}}, wantErr: "the route GET /open names no guard: it is refused"},
		{name: "a guard that is none", routes: []Route{{Method: http.MethodGet, Path: "/open", Name: "open", Guard: "everyone", Handler: ok}}, wantErr: "names no guard"},
		{name: "no name", routes: []Route{{Method: http.MethodGet, Path: "/open", Guard: GuardUser, Handler: ok}}, wantErr: "is not whole"},
		{name: "no handler", routes: []Route{{Method: http.MethodGet, Path: "/open", Name: "open", Guard: GuardUser}}, wantErr: "is not whole"},
		{name: "a name that stands twice", routes: []Route{{Method: http.MethodGet, Path: "/home-again", Name: "home", Guard: GuardUser, Handler: ok}}, wantErr: `the route name "home" stands twice`},
		{name: "a file taken by a GET", routes: []Route{{Method: http.MethodGet, Path: "/install", Name: "install", Guard: GuardUser, Handler: ok, Upload: true}}, wantErr: "takes a file"},
		{name: "a file taken from anybody", routes: []Route{{Method: http.MethodPost, Path: "/install", Name: "install", Guard: GuardPublic, Handler: ok, Upload: true}}, wantErr: "takes a file"},
		{name: "a stylesheet taken by a GET", routes: []Route{{Method: http.MethodGet, Path: "/save", Name: "save", Guard: GuardUser, Handler: ok, Stylesheet: true}}, wantErr: "takes a stylesheet"},
		{name: "a stylesheet taken from anybody", routes: []Route{{Method: http.MethodPost, Path: "/save", Name: "save", Guard: GuardOpen, Handler: ok, Stylesheet: true}}, wantErr: "takes a stylesheet"},
		{name: "a route of two sizes", routes: []Route{{Method: http.MethodPost, Path: "/save", Name: "save", Guard: GuardUser, Handler: ok, Upload: true, Stylesheet: true}}, wantErr: "one size"},
		{name: "an import taken by a GET", routes: []Route{{Method: http.MethodGet, Path: "/import-probe", Name: "import probe", Guard: GuardUser, Handler: ok, Import: true}}, wantErr: "takes an import"},
		{name: "an import taken from anybody", routes: []Route{{Method: http.MethodPost, Path: "/import-probe", Name: "import probe", Guard: GuardPublic, Handler: ok, Import: true}}, wantErr: "takes an import"},
		{name: "an import that is a file too", routes: []Route{{Method: http.MethodPost, Path: "/import-probe", Name: "import probe", Guard: GuardUser, Handler: ok, Import: true, Upload: true}}, wantErr: "one size"},
		{name: "an address that stands twice", routes: []Route{{Method: http.MethodGet, Path: "/", Name: "second home", Guard: GuardPublic, Handler: ok}}, wantErr: "the route GET / stands twice"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			router, err := NewRouter(c, tt.routes...)
			require.ErrorContains(t, err, tt.wantErr)
			assert.Nil(t, router)
		})
	}
}

// It needs the database: a POST from another site must be refused before its handler runs.
func TestRouter_RefusesAForgedPost(t *testing.T) {
	ran := 0
	router, _, log := newRouter(t, domain.EditionDesktop, probe(http.MethodPost, "/probe", GuardUser, &ran))

	page := tests.NewRequest(t, router, "/dashboard").Do()
	token := page.Cookie("linkwy-csrf")
	require.NotNil(t, token)
	assert.True(t, token.HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, token.SameSite)

	cases := []struct {
		name    string
		request *tests.Request
		want    int
	}{
		{name: "from another site, by the browser's own word", request: tests.NewRequest(t, router, "/probe").Post(url.Values{}).Header("Sec-Fetch-Site", "cross-site").Header("Origin", "https://evil.example"), want: http.StatusForbidden},
		{name: "from another site, with the visitor's cookie", request: tests.NewRequest(t, router, "/probe").Post(url.Values{}).Header("Sec-Fetch-Site", "cross-site").Cookie(token), want: http.StatusForbidden},
		{name: "with no token and no word on its origin", request: tests.NewRequest(t, router, "/probe").Post(url.Values{}), want: http.StatusForbidden},
		{name: "with a token that is not the cookie's", request: tests.NewRequest(t, router, "/probe").Post(url.Values{middleware.CSRFFormField: {"guessed"}}).Cookie(token), want: http.StatusForbidden},
		{name: "from Linkwy's own page, by the browser's word", request: tests.NewRequest(t, router, "/probe").Post(url.Values{}).Header("Sec-Fetch-Site", "same-origin"), want: http.StatusOK},
		{name: "from Linkwy's own page, with the form's token", request: tests.NewRequest(t, router, "/probe").Post(url.Values{middleware.CSRFFormField: {token.Value}}).Cookie(token), want: http.StatusOK},
		{name: "from Linkwy's own page, with the token in a header", request: tests.NewRequest(t, router, "/probe").Post(url.Values{}).Header(middleware.CSRFHeader, token.Value).Cookie(token), want: http.StatusOK},
	}
	wantRuns := 0
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			response := tt.request.Do()
			assert.Equal(t, tt.want, response.Code)
			if tt.want == http.StatusOK {
				wantRuns++
			} else {
				assert.Contains(t, response.Body.String(), "did not come from Linkwy")
			}
			assert.Equal(t, wantRuns, ran, "a refused request never reaches its handler")
		})
	}
	assert.Contains(t, log.String(), "a forged request was refused")
}

// It needs the database: on a server every guard must let in whom it names and nobody else, and a signed-in
// run must leave neither the cookie nor a key in the log.
func TestRouter_GuardsOnAServer(t *testing.T) {
	ran := 0
	router, c, log := newRouter(t, domain.EditionServer,
		probe(http.MethodGet, "/admin/probe", GuardAdmin, &ran),
		Route{Method: http.MethodGet, Path: "/whoami", Name: "whoami", Guard: GuardUser, Handler: func(ctx echo.Context) error {
			return ctx.String(http.StatusOK, contextx.User(ctx).Email)
		}},
	)
	member, err := c.ORM.User.Create().SetEmail("member@example.com").Save(t.Context())
	require.NoError(t, err)
	admin := enrolledAdmin(t, c)
	memberCookie, adminCookie := signIn(t, c, member), signIn(t, c, admin)
	assert.Nil(t, c.LocalUser, "a server has no local user")

	get := func(path string, cookie *http.Cookie) *tests.Response {
		request := tests.NewRequest(t, router, path).Host(serverHost)
		if cookie != nil {
			request.Cookie(cookie)
		}
		return request.Do()
	}
	assert.Equal(t, http.StatusOK, get("/up", nil).Code, "a public route is open")
	assert.Equal(t, http.StatusUnauthorized, get("/dashboard", nil).Code)
	assert.Equal(t, http.StatusUnauthorized, get("/admin/probe", nil).Code)
	assert.Equal(t, http.StatusOK, get("/dashboard", memberCookie).Code)
	assert.Equal(t, "member@example.com", get("/whoami", memberCookie).Body.String())
	assert.Equal(t, http.StatusForbidden, get("/admin/probe", memberCookie).Code)
	assert.Zero(t, ran)
	assert.Equal(t, http.StatusOK, get("/admin/probe", adminCookie).Code)
	assert.Equal(t, 1, ran)
	assert.Equal(t, http.StatusUnauthorized, get("/dashboard", &http.Cookie{Name: memberCookie.Name, Value: "forged"}).Code)

	require.NoError(t, c.ORM.User.UpdateOne(member).SetIsActive(false).Exec(t.Context()))
	assert.Equal(t, http.StatusUnauthorized, get("/whoami", memberCookie).Code, "a deactivated user is signed out")

	// The log of that run: it holds the requests and the refusals, and none of the secrets.
	lines := log.String()
	assert.Contains(t, lines, `"msg":"request"`)
	assert.Contains(t, lines, "the admin area was refused")
	key := c.EncryptionKey
	secrets := []string{
		memberCookie.Value, adminCookie.Value, "forged",
		hex.EncodeToString(key), base64.StdEncoding.EncodeToString(key), base64.RawURLEncoding.EncodeToString(key), string(key),
	}
	for _, secret := range secrets {
		assert.NotContains(t, lines, secret)
	}
	assert.NotContains(t, strings.ToLower(lines), "set-cookie")
	assert.NotContains(t, lines, memberCookie.Name+"=")
}

// It needs the database: an API route takes a key and nothing else.
func TestRouter_APIKeyGuard(t *testing.T) {
	ran := 0
	router, c, log := newRouter(t, domain.EditionServer, probe(http.MethodPost, "/api/v1/probe", GuardAPIKey, &ran))
	owner, err := c.ORM.User.Create().SetEmail("owner@example.com").Save(t.Context())
	require.NoError(t, err)
	addKey := func(token string, change func(*ent.APIKeyCreate)) {
		sum := sha256.Sum256([]byte(token))
		create := c.ORM.APIKey.Create().SetUser(owner).SetName(token).SetTokenHash(hex.EncodeToString(sum[:])).SetTokenPrefix(token[:8]).SetScopes([]string{"notes:read"})
		change(create)
		require.NoError(t, create.Exec(t.Context()))
	}
	addKey("lwy_good_0123456789", func(*ent.APIKeyCreate) {})
	addKey("lwy_revoked_0123456", func(k *ent.APIKeyCreate) { k.SetStatus(domain.APIKeyStatusRevoked) })
	addKey("lwy_expired_0123456", func(k *ent.APIKeyCreate) { k.SetExpiresAt(time.Now().Add(-time.Minute)) })
	addKey("lwy_lasting_0123456", func(k *ent.APIKeyCreate) { k.SetExpiresAt(time.Now().Add(time.Hour)) })

	cases := []struct {
		name          string
		authorization string
		want          int
	}{
		{name: "no key", want: http.StatusUnauthorized},
		{name: "a key nobody made", authorization: "Bearer lwy_guess_012345678", want: http.StatusUnauthorized},
		{name: "a key without its scheme", authorization: "lwy_good_0123456789", want: http.StatusUnauthorized},
		{name: "a revoked key", authorization: "Bearer lwy_revoked_0123456", want: http.StatusUnauthorized},
		{name: "a key past its expiry", authorization: "Bearer lwy_expired_0123456", want: http.StatusUnauthorized},
		{name: "a good key", authorization: "Bearer lwy_good_0123456789", want: http.StatusOK},
		{name: "a key not yet expired", authorization: "Bearer lwy_lasting_0123456", want: http.StatusOK},
	}
	wantRuns := 0
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			request := tests.NewRequest(t, router, "/api/v1/probe").Host(serverHost).Post(url.Values{}).Header("Sec-Fetch-Site", "cross-site")
			if tt.authorization != "" {
				request.Header("Authorization", tt.authorization)
			}
			response := request.Do()
			require.Equal(t, tt.want, response.Code)
			if tt.want == http.StatusOK {
				wantRuns++
				assert.Empty(t, response.Result().Cookies(), "the API sets no cookie")
			} else {
				assert.Equal(t, "Bearer", response.Header().Get("WWW-Authenticate"))
				var body struct {
					Error struct {
						Code      string `json:"code"`
						Message   string `json:"message"`
						RequestID string `json:"request_id"`
					} `json:"error"`
				}
				require.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
				assert.Equal(t, "authentication", body.Error.Code)
				assert.Equal(t, response.Header().Get("X-Request-Id"), body.Error.RequestID)
			}
			assert.Equal(t, wantRuns, ran)
		})
	}

	require.NoError(t, c.ORM.User.UpdateOne(owner).SetIsActive(false).Exec(t.Context()))
	gone := tests.NewRequest(t, router, "/api/v1/probe").Host(serverHost).Post(url.Values{}).Header("Authorization", "Bearer lwy_good_0123456789").Do()
	assert.Equal(t, http.StatusUnauthorized, gone.Code, "a deactivated user's key opens nothing")
	assert.NotContains(t, log.String(), "lwy_good_0123456789")
	assert.NotContains(t, log.String(), "lwy_guess_012345678")
}

// It needs the database: a panic must be answered as an error that says nothing, logged whole, and survived.
func TestRouter_RecoversFromAPanic(t *testing.T) {
	router, _, log := newRouter(t, domain.EditionDesktop, Route{Method: http.MethodGet, Path: "/panic", Name: "panic", Guard: GuardUser, Handler: func(echo.Context) error {
		panic("the secret plan went wrong in /srv/app/handlers.go")
	}})

	response := tests.NewRequest(t, router, "/panic").Do()
	assert.Equal(t, http.StatusInternalServerError, response.Code)
	body := response.Body.String()
	assert.Contains(t, body, "Something went wrong. Please try again.")
	assert.Contains(t, body, response.Header().Get("X-Request-Id"), "the page names the request its log lines carry")
	for _, internal := range []string{"secret plan", "handlers.go", "goroutine", "panic", "echo"} {
		assert.NotContains(t, body, internal)
	}
	assert.Contains(t, log.String(), "the secret plan went wrong")
	assert.Contains(t, log.String(), "router_test.go", "the log holds the stack")

	assert.Equal(t, http.StatusOK, tests.NewRequest(t, router, "/up").Do().Code, "the program keeps running")
}

// It needs the database: a sender that asks too often must be told to wait.
func TestRouter_LimitsTheRate(t *testing.T) {
	router, _, _ := newRouter(t, domain.EditionDesktop)
	statuses := map[int]int{}
	for range 300 {
		statuses[tests.NewRequest(t, router, "/up").Do().Code]++
	}
	assert.GreaterOrEqual(t, statuses[http.StatusOK], 90, "a page and what it loads pass at once")
	assert.Positive(t, statuses[http.StatusTooManyRequests], "the rest are told to wait")
	assert.Len(t, statuses, 2)
}

// It needs the database: what a request brought along must be printed as text, never as markup.
func TestRouter_PrintsAUsersTextAsText(t *testing.T) {
	router, _, _ := newRouter(t, domain.EditionDesktop, Route{Method: http.MethodGet, Path: "/echo", Name: "echo", Guard: GuardUser, Handler: func(ctx echo.Context) error {
		return domain.NewValidationError("No link at "+ctx.QueryParam("at"), ctx.QueryParam("why"))
	}})

	response := tests.NewRequest(t, router, "/echo?at="+url.QueryEscape(`<script>alert(1)</script>`)+"&why="+url.QueryEscape(`<img src=x onerror=alert(2)>`)).Do()
	assert.Equal(t, http.StatusBadRequest, response.Code)
	body := response.Body.String()
	assert.NotContains(t, body, "<script>")
	assert.NotContains(t, body, "<img")
	assert.Contains(t, body, "&lt;script&gt;alert(1)&lt;/script&gt;")
	document := response.Document()
	assert.Zero(t, document.Find("script, img").Length())
	assert.Equal(t, "Bad Request", document.Find("h1").Text())
}

func TestRouter_OpenRoutesSetNoCookie(t *testing.T) {
	desktop, c, _ := newRouter(t, domain.EditionDesktop)
	server, _, _ := newRouter(t, domain.EditionServer)

	answers := []struct {
		name      string
		response  *tests.Response
		wantCache string
	}{
		{name: "a file of the program", response: tests.NewRequest(t, desktop, "/static/"+c.Static.Tag()+"/css/app.css").Do(), wantCache: "public, max-age=31536000, immutable"},
		{name: "whether the program runs", response: tests.NewRequest(t, desktop, "/up").Do(), wantCache: "no-store"},
		{name: "a server's word to crawlers", response: tests.NewRequest(t, server, "/robots.txt").Host(serverHost).Do(), wantCache: "no-store"},
	}
	for _, tt := range answers {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, http.StatusOK, tt.response.Code)
			assert.Empty(t, tt.response.Header().Values("Set-Cookie"), "an answer a cache may keep carries nobody's token")
			assert.Equal(t, tt.wantCache, tt.response.Header().Get("Cache-Control"))
		})
	}

	page := tests.NewRequest(t, desktop, "/dashboard").Do()
	assert.NotNil(t, page.Cookie("linkwy-csrf"), "a page still gives its forms their token")
}

func TestRouter_LimitsABodysSize(t *testing.T) {
	ran := 0
	router, _, _ := newRouter(t, domain.EditionDesktop, probe(http.MethodPost, "/probe", GuardUser, &ran))

	small := tests.NewRequest(t, router, "/probe").Post(url.Values{"title": {"a form's worth"}}).Header("Sec-Fetch-Site", "same-origin").Do()
	assert.Equal(t, http.StatusOK, small.Code)

	large := tests.NewRequest(t, router, "/probe").Post(url.Values{"title": {strings.Repeat("a", 2<<20)}}).Header("Sec-Fetch-Site", "same-origin").Do()
	assert.Equal(t, http.StatusBadRequest, large.Code, "a body past the limit is not read")
	assert.Equal(t, 1, ran, "and its handler never runs")
}

// It needs the database: only a route whose row says it takes a file takes a body of a file's size, and that
// one no more than an install may hold.
func TestRouter_LetsAFileThroughOnARouteThatTakesOne(t *testing.T) {
	ran := 0
	install := probe(http.MethodPost, "/install/:kind", GuardUser, &ran)
	install.Upload = true
	router, _, _ := newRouter(t, domain.EditionDesktop, install, probe(http.MethodPost, "/form", GuardUser, &ran))
	send := func(path string, size int) int {
		return tests.NewRequest(t, router, path).Post(url.Values{"file": {strings.Repeat("a", size)}}).Header("Sec-Fetch-Site", "same-origin").Do().Code
	}

	assert.Equal(t, http.StatusBadRequest, send("/form", 2<<20), "2 MB on a form's route")
	assert.Zero(t, ran)
	assert.Equal(t, http.StatusOK, send("/install/theme", 2<<20), "2 MB on a route that takes a file")
	assert.Equal(t, http.StatusOK, send("/install/theme", 5<<20), "an archive of 5 MB with its form around it")
	assert.Equal(t, 2, ran)
	assert.Equal(t, http.StatusBadRequest, send("/install/theme", 6<<20), "6 MB on a route that takes a file")
	assert.Equal(t, 2, ran, "and its handler never runs")
}

// It needs the database: a route whose row says it saves a stylesheet takes a body to its own cap, to the
// byte — the largest stylesheet as a browser sends it — and neither a form's size nor a file's.
func TestRouter_LetsAStylesheetThroughToItsOwnCap(t *testing.T) {
	ran := 0
	save := probe(http.MethodPost, "/save/:name", GuardUser, &ran)
	save.Stylesheet = true
	router, _, _ := newRouter(t, domain.EditionDesktop, save, probe(http.MethodPost, "/form", GuardUser, &ran))
	send := func(path string, size int) int {
		body := bytes.Repeat([]byte("a"), size)
		copy(body, "content=")
		return tests.NewRequest(t, router, path).PostBody("application/x-www-form-urlencoded", body).Header("Sec-Fetch-Site", "same-origin").Do().Code
	}

	require.Equal(t, 1032<<10, middleware.StylesheetBodyMax, "decision 3, as changed on 4 December 2026")
	require.Equal(t, 2*services.CSSMaxBytes+8<<10, middleware.StylesheetBodyMax, "every byte of the largest stylesheet sent as two, and 8 KiB of form")
	assert.Equal(t, http.StatusOK, send("/save/mine", middleware.StylesheetBodyMax), "a body of the cap, to the byte")
	assert.Equal(t, 1, ran)
	assert.Equal(t, http.StatusBadRequest, send("/save/mine", middleware.StylesheetBodyMax+1), "one byte more")
	assert.Equal(t, http.StatusBadRequest, send("/save/mine", 2<<20), "a file's size is not a stylesheet's")
	assert.Equal(t, http.StatusBadRequest, send("/form", middleware.StylesheetBodyMax), "a stylesheet's size on a form's route")
	assert.Equal(t, http.StatusOK, send("/form", 1_000_000), "a form's route keeps its megabyte")
	assert.Equal(t, http.StatusBadRequest, send("/form", 1_000_001))
	assert.Equal(t, 2, ran, "and no handler ran on a body past its route's cap")
}

// TestRouter_RestrictedAccountsCannotOpenPrivateRoutes exercises direct and fragment requests
// with an existing cookie after an operator requires new credentials.
func TestRouter_RestrictedAccountsCannotOpenPrivateRoutes(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	admin := enrolledAdmin(t, c)
	member := c.ORM.User.Create().SetEmail("member@example.com").SaveX(t.Context())
	cookies := []*http.Cookie{signIn(t, c, admin), signIn(t, c, member)}
	c.ORM.User.UpdateOne(admin).ClearSecondFactorConfirmedAt().SaveX(t.Context())
	c.ORM.User.UpdateOne(member).SetMustChangePassword(true).SaveX(t.Context())
	for _, cookie := range cookies {
		for _, path := range []string{"/library", "/settings/account", domainPath} {
			for _, fragment := range []string{"false", "true"} {
				response := tests.NewRequest(t, router, path).Host(serverHost).Cookie(cookie).Header("HX-Request", fragment).Do()
				assert.Equal(t, http.StatusUnauthorized, response.Code, path)
			}
		}
	}
}

// It needs the database: a server believes X-Forwarded-For only from a proxy its host names (decision 17).
func TestRouter_TakesTheSenderFromANamedProxyAlone(t *testing.T) {
	sender := Route{Method: http.MethodGet, Path: "/sender", Name: "sender", Guard: GuardOpen, Handler: func(ctx echo.Context) error {
		return ctx.String(http.StatusOK, ctx.RealIP())
	}}
	cases := []struct {
		name    string
		edition domain.Edition
		proxies string
		from    string
		header  string
		want    string
	}{
		{name: "no proxy named: the connection", edition: domain.EditionServer, from: "172.18.0.2:4000", header: "203.0.113.9", want: "172.18.0.2"},
		{name: "a named proxy: the address it forwards", edition: domain.EditionServer, proxies: "172.18.0.2", from: "172.18.0.2:4000", header: "203.0.113.9", want: "203.0.113.9"},
		{name: "a named proxy: the nearest address that is no proxy", edition: domain.EditionServer, proxies: "172.18.0.0/16", from: "172.18.0.2:4000", header: "198.51.100.7, 203.0.113.9, 172.18.0.3", want: "203.0.113.9"},
		{name: "a sender that is no named proxy: the connection", edition: domain.EditionServer, proxies: "172.18.0.2", from: "10.0.0.5:4000", header: "203.0.113.9", want: "10.0.0.5"},
		{name: "a neighbour on the private network is not believed", edition: domain.EditionServer, proxies: "172.18.0.2", from: "192.168.1.20:4000", header: "203.0.113.9", want: "192.168.1.20"},
		{name: "the desktop believes no header", edition: domain.EditionDesktop, proxies: "127.0.0.1", from: "127.0.0.1:4000", header: "203.0.113.9", want: "127.0.0.1"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := tests.NewContainer(t, tt.edition)
			c.Config.HTTP.TrustedProxies = tt.proxies
			router, err := NewRouter(c, sender)
			require.NoError(t, err)
			request := tests.NewRequest(t, router, "/sender").From(tt.from).Header(echo.HeaderXForwardedFor, tt.header)
			if tt.edition == domain.EditionServer {
				request.Host(serverHost)
			}
			got := request.Do()
			require.Equal(t, http.StatusOK, got.Code)
			assert.Equal(t, tt.want, got.Body.String())
		})
	}
}

func TestNewRouter_RefusesAProxyThatIsNoAddress(t *testing.T) {
	c, _ := tests.NewContainer(t, domain.EditionServer)
	c.Config.HTTP.TrustedProxies = "proxy.local"
	_, err := NewRouter(c)
	require.EqualError(t, err, `http.trusted_proxies entry "proxy.local" is no address or CIDR range`)
}

// It needs the database: Table 8 case 6 — on the desktop, where every page request is the local user's, a
// cookie never stands in for an API key.
func TestRouter_DesktopCookieIsNoAPIKey(t *testing.T) {
	ran := 0
	router, c, _ := newRouter(t, domain.EditionDesktop, probe(http.MethodGet, "/api/v1/probe", GuardAPIKey, &ran))
	session := signIn(t, c, c.LocalUser)
	for _, cookies := range [][]*http.Cookie{nil, {session}, {session, {Name: "linkwy-browser", Value: "a browser grant"}, {Name: "linkwy-native-window", Value: "a window token"}}} {
		request := tests.NewRequest(t, router, "/api/v1/probe")
		for _, cookie := range cookies {
			request.Cookie(cookie)
		}
		response := request.Do()
		assert.Equal(t, http.StatusUnauthorized, response.Code)
		assert.Equal(t, "Bearer", response.Header().Get("WWW-Authenticate"))
	}
	assert.Zero(t, ran)
}
