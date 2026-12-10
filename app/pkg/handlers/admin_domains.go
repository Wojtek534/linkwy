package handlers

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/form"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

const domainPath = "/admin/trusted-domain"
const domainTitle = "Trusted domains"
const invalidDomainMessage = "Enter a domain such as example.org."

type overrideAction struct {
	label  string
	state  domain.TrustedDomainState
	remove bool
}

var overrideActions = map[string]overrideAction{
	"add":     {"Add domain", domain.TrustedDomainStateActive, false},
	"exclude": {"Exclude domain", domain.TrustedDomainStateDeleted, false},
	"remove":  {"Remove addition", domain.TrustedDomainStateActive, true},
	"undo":    {"Undo exclusion", domain.TrustedDomainStateDeleted, true},
}

type domainForm struct {
	Domain string `form:"domain" label:"Domain" validate:"required" help:"Use a domain name. The rule also covers its subdomains." autocomplete:"off"`
}

// TrustedDomains serves the installation-wide trust settings behind the admin guard.
type TrustedDomains struct {
	shell   *shell
	sites   adapter.SiteRepository
	builtIn []string
}

func init() { Register(new(TrustedDomains)) }

// Init shares the domain list used when checking a saved or imported link.
func (h *TrustedDomains) Init(c *services.Container) error {
	h.shell, h.sites = newShell(c), c.Repository.SiteRepository
	h.builtIn = c.LinkSecurity.BuiltInDomains()
	return nil
}

// Routes registers the list and the guarded forms for each action.
func (h *TrustedDomains) Routes() []Route {
	return []Route{
		{Method: http.MethodGet, Path: domainPath, Name: routenames.AdminTrustedDomains, Guard: GuardAdmin, Handler: h.Show},
		{Method: http.MethodGet, Path: domainPath + "/:action", Name: routenames.AdminDomainForm, Guard: GuardAdmin, Handler: h.Edit},
		{Method: http.MethodPost, Path: domainPath + "/:action", Name: routenames.AdminDomainChange, Guard: GuardAdmin, Handler: h.Change},
	}
}

func domainActionLink(ctx echo.Context, action, site string) string {
	path := address(ctx, routenames.AdminDomainForm, action)
	if site != "" {
		path += "?domain=" + url.QueryEscape(site)
	}
	return path
}

// Show places the local overrides before the folded list of shipped domains.
func (h *TrustedDomains) Show(ctx echo.Context) error {
	rows, err := h.sites.DomainOverrides(ctx.Request().Context())
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	heading := webcomponents.NewHeading(domainTitle)
	for _, action := range []string{"add", "exclude"} {
		heading.AddAction(webcomponents.KindLink, webcomponents.NewLink(overrideActions[action].label, domainActionLink(ctx, action, "")).AsButton())
	}
	local := webcomponents.NewTable("Local changes").AddColumn("Domain").AddColumn("Override").AddActions("Action").
		WithEmpty(webcomponents.NewEmptyState("No changes to the trusted sites", ""))
	excluded := make(map[string]bool)
	for _, row := range rows {
		label, action := "Added", "remove"
		if row.DomainState == domain.TrustedDomainStateDeleted {
			label, action = "Excluded", "undo"
			excluded[row.Domain] = true
		}
		local.AddRow(webcomponents.TextCell(row.Domain), webcomponents.TextCell(label), webcomponents.LinkCell(overrideActions[action].label, domainActionLink(ctx, action, row.Domain)))
	}
	built := webcomponents.NewTable("Built-in domains").AddColumn("Domain").AddColumn("Source").AddActions("Action")
	for _, site := range h.builtIn {
		action := "exclude"
		if excluded[site] {
			action = "undo"
		}
		built.AddRow(webcomponents.TextCell(site), webcomponents.TextCell("Built-in"), webcomponents.LinkCell(overrideActions[action].label, domainActionLink(ctx, action, site)))
	}
	view := placeView{Heading: heading}
	if _, ok := overrideActions[ctx.QueryParam("saved")]; ok {
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage("Domain settings saved", "").WithVariant(webcomponents.MessageSuccess)})
	}
	view.Body = append(view.Body,
		webcomponents.Part{Kind: webcomponents.KindSection, Component: webcomponents.NewSection("overrides", "Local changes").Add(webcomponents.KindTable, local)},
		webcomponents.Part{Kind: webcomponents.KindFold, Component: webcomponents.NewFold("built-in", "Built-in domains").WithCount(strconv.Itoa(len(h.builtIn))).Add(webcomponents.KindTable, built)})
	return h.shell.renderAdmin(ctx, view)
}

// Edit shows the entry or confirmation page. No GET changes a rule.
func (h *TrustedDomains) Edit(ctx echo.Context) error {
	action, ok := overrideActions[ctx.Param("action")]
	if !ok {
		return domain.NewNotFoundError("domain action")
	}
	return h.renderAction(ctx, action, domainForm{Domain: ctx.QueryParam("domain")}, nil)
}

func (h *TrustedDomains) renderAction(ctx echo.Context, action overrideAction, values domainForm, failed map[string]string) error {
	edit := webcomponents.NewForm(address(ctx, routenames.AdminDomainChange, ctx.Param("action")), contextx.CSRFToken(ctx), action.label).
		WithCancel("Cancel", address(ctx, routenames.AdminTrustedDomains))
	section := webcomponents.NewSection("domain-action", action.label)
	if action.remove {
		site, err := domain.TrustDomain(values.Domain)
		if err != nil {
			return domain.NewValidationError(invalidDomainMessage)
		}
		edit.WithHidden("domain", site)
		section.WithText("Remove the local override for " + site + "?")
	} else if _, err := edit.From(values, failed, nil); err != nil {
		return domain.NewInternalError(err)
	}
	section.Add(webcomponents.KindForm, edit)
	return h.shell.renderAdmin(ctx, placeView{Heading: webcomponents.NewHeading(domainTitle), status: statusOf(failed),
		Body: []webcomponents.Part{{Kind: webcomponents.KindSection, Component: section}}})
}

// Change writes the reviewed rule and records the administrator who made the change.
func (h *TrustedDomains) Change(ctx echo.Context) error {
	action, ok := overrideActions[ctx.Param("action")]
	if !ok {
		return domain.NewNotFoundError("domain action")
	}
	var values domainForm
	sub, err := form.Submit(ctx, &values)
	if err != nil {
		return domain.NewValidationError("The domain could not be read.")
	}
	site, err := domain.TrustDomain(values.Domain)
	if err != nil {
		sub.SetError("domain", invalidDomainMessage)
	}
	if !sub.Valid() {
		return h.renderAction(ctx, action, values, sub.Errors())
	}
	if action.remove {
		err = h.sites.RemoveDomainOverride(ctx.Request().Context(), site, action.state)
	} else {
		err = h.sites.AddDomainOverride(ctx.Request().Context(), site, action.state)
	}
	if ent.IsNotFound(err) {
		return domain.NewNotFoundError("domain override")
	}
	if ent.IsConstraintError(err) {
		sub.SetError("domain", "This domain already has a local override. Remove it before adding another.")
		return h.renderAction(ctx, action, values, sub.Errors())
	}
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	logx.Ctx(ctx).Info("domain trust changed", "action", ctx.Param("action"), "domain", site, "user", contextx.User(ctx).UUID, "remote_ip", ctx.RealIP())
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.AdminTrustedDomains)+"?saved="+ctx.Param("action"))
}
