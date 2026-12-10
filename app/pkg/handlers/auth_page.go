package handlers

import (
	"html/template"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"unicode"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/page"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// authReturn accepts only a local app destination and preserves its filters.
func authReturn(raw string) string {
	const fallback = "/library"
	u, err := url.ParseRequestURI(raw)
	if err != nil || u.IsAbs() || u.Host != "" || !strings.HasPrefix(u.Path, "/") || strings.Contains(u.Path, "\\") || strings.IndexFunc(u.Path, unicode.IsControl) >= 0 || path.Clean(u.Path) != u.Path {
		return fallback
	}
	switch strings.SplitN(u.Path[1:], "/", 2)[0] {
	case "", "sign-in", "sign-out", "setup", "api":
		return fallback
	}
	return u.RequestURI()
}

// Show renders the server password form, including its local return destination.
func (h *Auth) Show(ctx echo.Context) error {
	return h.render(ctx, authReply{stage: passwordStage, next: authReturn(ctx.QueryParam("next"))})
}

type authView struct {
	Destination, SwitchLabel, SwitchPath, RetryPath string
	Clipboard                                       *webcomponents.Clipboard
	RetrySeconds                                    int
	Form                                            *webcomponents.Form
	Message, Key, Next                              string
	App                                             template.URL
	Codes                                           []string
}

func (h *Auth) render(ctx echo.Context, r authReply) error {
	p := page.New(ctx)
	p.Name = "pages/sign-in"
	if r.status != 0 {
		p.StatusCode = r.status
	}
	view := authView{Message: r.message, Next: r.next, Codes: r.codes}
	if r.stage != codesStage {
		view.Destination = authReturn(r.next)
		switch view.Destination {
		case "/library":
			view.Destination = "All items"
		case "/settings/account":
			view.Destination = "Account"
		}
	}
	switch r.stage {
	case passwordStage:
		p.Title = "Sign in"
		if contextx.User(ctx) != nil {
			p.Title = "Sign in again"
		}
		email := webcomponents.NewField("email", "Email").WithType("email").WithAutocomplete("username").WithValue(r.email)
		email.Autofocus = true
		view.Form = webcomponents.NewForm(signInPath, p.CSRF, p.Title).WithHidden("next", r.next).
			Add(webcomponents.KindField, email).
			Add(webcomponents.KindField, webcomponents.NewField("password", "Password").WithType("password").WithAutocomplete("current-password"))
	case changeStage, "account-password":
		p.Title = "Choose a new password"
		action := continuePath
		if r.stage == "account-password" {
			action = "/settings/account/password"
		}
		view.Form = webcomponents.NewForm(action, p.CSRF, "Save password").Add(webcomponents.KindField, webcomponents.NewField("password", "New password").WithType("password").WithAutocomplete("new-password").WithHelp("Use at least 15 characters. Spaces are welcome."))
	case enrolStage, enableStage, replaceStage:
		p.Title = "Set up your authenticator"
		var groups []string
		for i := 0; i < len(r.key); i += 4 {
			groups = append(groups, r.key[i:min(i+4, len(r.key))])
		}
		view.Key = strings.Join(groups, " ")
		view.Clipboard = webcomponents.NewClipboard("Copy key", r.key)
		link := url.URL{Scheme: "otpauth", Host: "totp", Path: "/Linkwy:" + r.email, RawQuery: url.Values{"secret": {r.key}, "issuer": {"Linkwy"}, "algorithm": {"SHA1"}, "digits": {"6"}, "period": {"30"}}.Encode()}
		view.App = template.URL(link.String()) // #nosec G203 -- fixed otpauth scheme and host, encoded path and query.
		view.Form = webcomponents.NewForm(continuePath, p.CSRF, "Confirm authenticator").Add(webcomponents.KindField, webcomponents.NewField("code", "Six-digit code").WithAutocomplete("one-time-code"))
	case factorStage:
		p.Title = "Verify your sign-in"
		action, label := continuePath, "Six-digit authenticator code"
		view.SwitchPath, view.SwitchLabel = continuePath+"?method=recovery", "Use a recovery code"
		if ctx.QueryParam("method") == "recovery" {
			action, label = view.SwitchPath, "Recovery code"
			view.SwitchPath, view.SwitchLabel = continuePath, "Use an authenticator code"
		}
		view.Form = webcomponents.NewForm(action, p.CSRF, "Verify").Add(webcomponents.KindField, webcomponents.NewField("code", label).WithAutocomplete("one-time-code"))
	case codesStage:
		p.Title = "Save your recovery codes"
	}
	if view.Form != nil && r.stage != "account-password" {
		view.RetrySeconds = h.sources.retrySeconds(ctx.RealIP(), h.now())
		if view.RetrySeconds > 0 {
			ctx.Response().Header().Set("Retry-After", strconv.Itoa(view.RetrySeconds))
			view.Form.Submit.WithDisabled()
			view.RetryPath = view.Form.Action
			if r.stage == passwordStage {
				view.RetryPath = signInPath + "?next=" + url.QueryEscape(r.next)
			}
		}
	}
	p.Data = view
	ctx.Response().Header().Set("Cache-Control", "no-store")
	return h.renderer.RenderPage(ctx, p)
}

func browserSignIn(ctx echo.Context) bool {
	req := ctx.Request()
	return req.Method == http.MethodGet && req.Header.Get("HX-Request") != "true" && strings.Contains(req.Header.Get("Accept"), "text/html")
}
