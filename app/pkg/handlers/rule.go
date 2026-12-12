package handlers

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/form"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// Rule serves rule forms and actions on the user's own targets.
type Rule struct {
	shell     *shell
	rules     adapter.RuleRepository
	catalogs  adapter.CatalogRepository
	tags      adapter.TagRepository
	documents adapter.DocumentRepository
	service   *services.Rules
}

func init() { Register(new(Rule)) }

// Init takes rule dependencies from the container.
func (h *Rule) Init(c *services.Container) error {
	h.shell = newShell(c)
	h.rules = c.Repository.RuleRepository
	h.catalogs = c.Repository.CatalogRepository
	h.tags = c.Repository.TagRepository
	h.documents = c.Repository.DocumentRepository
	h.service = c.Rules
	return nil
}

// Routes returns the rules routes, all requiring a user.
func (h *Rule) Routes() []Route {
	one := "/rule/:" + paramUUID
	return []Route{
		{Method: http.MethodPost, Path: "/rule", Name: routenames.RuleCreate, Guard: GuardUser, Handler: h.Create},
		{Method: http.MethodGet, Path: one + "/edit", Name: routenames.RuleEdit, Guard: GuardUser, Handler: h.Edit},
		{Method: http.MethodPost, Path: one, Name: routenames.RuleUpdate, Guard: GuardUser, Handler: h.Update},
		{Method: http.MethodPost, Path: one + "/toggle", Name: routenames.RuleToggle, Guard: GuardUser, Handler: h.Toggle},
		{Method: http.MethodGet, Path: one + "/delete", Name: routenames.RuleDelete + ".view", Guard: GuardUser, Handler: h.Delete},
		{Method: http.MethodPost, Path: one + "/delete", Name: routenames.RuleDelete, Guard: GuardUser, Handler: h.Delete},
		{Method: http.MethodPost, Path: "/library/catalog/:" + paramUUID + "/rules/from-sites", Name: routenames.RulesFromSites, Guard: GuardUser, Handler: h.FromSites},
		{Method: http.MethodPost, Path: "/rule/apply", Name: routenames.RuleApply, Guard: GuardUser, Handler: h.Apply},
		{Method: http.MethodGet, Path: "/settings/rules", Name: routenames.SettingsRules, Guard: GuardUser, Handler: h.Settings},
	}
}

type ruleForm struct {
	Pattern string `form:"pattern" label:"Pattern" validate:"required,max=500" help:"A site, such as github.com or amazon.*, or an address, such as github.com/*/issues/*. A star stays within one path segment; ** includes several."`
}

func ruleTargetOf(ctx echo.Context) (domain.RuleTarget, error) {
	kind := domain.RuleType(ctx.FormValue("kind"))
	if !kind.IsValid() {
		return domain.RuleTarget{}, domain.NewValidationError("Choose a catalog or tag.")
	}
	id, err := uuid.Parse(ctx.FormValue("target"))
	if err != nil {
		return domain.RuleTarget{}, domain.NewNotFoundError("rule target")
	}
	return domain.RuleTarget{Kind: kind, UUID: id}, nil
}

func ruleSource(ctx echo.Context, target domain.RuleTarget) string {
	route := routenames.LibraryCatalog
	if target.Kind == domain.RuleTypeTag {
		route = routenames.LibraryTag
	}
	return address(ctx, route, target.UUID) + "?tab=rules"
}

func (h *Rule) targetName(ctx echo.Context, target domain.RuleTarget) (string, error) {
	if target.Kind == domain.RuleTypeCatalog {
		record, err := h.catalogs.GetCatalogByUUID(ctx.Request().Context(), contextx.User(ctx).ID, target.UUID)
		if err != nil {
			return "", tagError(err)
		}
		return record.Name, nil
	}
	record, err := h.tags.GetTagByUUID(ctx.Request().Context(), contextx.User(ctx).ID, target.UUID)
	if err != nil {
		return "", tagError(err)
	}
	return record.Name, nil
}

// Create adds a pattern to a validated target; invalid patterns and duplicates return field errors.
func (h *Rule) Create(ctx echo.Context) error {
	target, err := ruleTargetOf(ctx)
	if err != nil {
		return err
	}
	name, err := h.targetName(ctx, target)
	if err != nil {
		return err
	}
	values, failed, err := readRuleForm(ctx)
	if err != nil {
		return err
	}
	if len(failed) == 0 {
		created, err := h.rules.CreateRule(ctx.Request().Context(), contextx.User(ctx).ID, domain.RuleParams{Target: target, Pattern: values.Pattern})
		if err == nil {
			return showResult(ctx, param(ruleSource(ctx, target), "highlight", created.UUID.String()), "Created rule “"+created.MatchPattern+"”")
		}
		if ent.IsNotFound(err) {
			return tagError(err)
		}
		if errors.Is(err, domain.ErrRuleExists) {
			failed["pattern"] = "This target already has this pattern."
		} else if failure, ok := errors.AsType[*domain.AppError](err); ok && failure.Code == domain.ErrorCodeValidation {
			failed["pattern"] = failure.Message
		} else {
			return tagError(err)
		}
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	list, err := makeRulesList(ctx, h.rules, target, "Rules for "+name, values, failed)
	if err != nil {
		return err
	}
	heading := webcomponents.NewHeading("Rules for " + name).WithTrail(webcomponents.NewTrail().Add(name, ruleSource(ctx, target)).Add("Rules for "+name, ctx.Request().URL.Path))
	return h.shell.renderStatus(ctx, lib, placeView{Heading: heading, Body: []webcomponents.Part{{Kind: webcomponents.KindRulesList, Component: list}}}, http.StatusUnprocessableEntity)
}

func readRuleForm(ctx echo.Context) (ruleForm, map[string]string, error) {
	var values ruleForm
	submitted, err := form.Submit(ctx, &values)
	if err != nil {
		return values, nil, domain.NewValidationError("The pattern could not be read.")
	}
	if len(values.Pattern) > 500 && submitted.Errors()["pattern"] == "" {
		submitted.SetError("pattern", "Pattern is too long. Use fewer characters.")
	}
	return values, submitted.Errors(), nil
}

func makeRulesList(ctx echo.Context, repo adapter.RuleRepository, target domain.RuleTarget, title string, values ruleForm, failed map[string]string) (*webcomponents.RulesList, error) {
	records, err := repo.ListRulesOf(ctx.Request().Context(), contextx.User(ctx).ID, target)
	if err != nil {
		return nil, tagError(err)
	}
	list := webcomponents.NewRulesList("rules-"+target.UUID.String(), title, "Matching links are filed here when saved. Paused rules leave them alone.", address(ctx, routenames.RuleCreate), contextx.CSRFToken(ctx))
	field, ok := list.Add.Parts[0].Component.(*webcomponents.Field)
	if !ok {
		return nil, domain.NewInternalError(nil)
	}
	field.WithValue(values.Pattern).WithError(failed["pattern"]).WithHelp("A site such as github.com or amazon.*, or an address such as github.com/*/issues/*. A star stays in one path segment; ** includes several.")
	list.Add = webcomponents.NewForm(address(ctx, routenames.RuleCreate), contextx.CSRFToken(ctx), "Add rule").WithHidden("kind", string(target.Kind)).WithHidden("target", target.UUID.String()).Add(webcomponents.KindField, field)
	for _, record := range records {
		match := "Site"
		if record.MatchType == domain.RuleMatchTypeURL {
			match = "Address"
		}
		list.AddRule(webcomponents.Rule{ID: record.UUID.String(), Pattern: record.MatchPattern, Match: match, Active: record.IsActive, Created: record.CreatedAt.Format(dateLayout), Edit: withBack(address(ctx, routenames.RuleEdit, record.UUID), cleanPlace(ctx)), Toggle: address(ctx, routenames.RuleToggle, record.UUID), Delete: withBack(address(ctx, routenames.RuleDelete, record.UUID), cleanPlace(ctx))})
	}
	return list, nil
}

func (h *Rule) find(ctx echo.Context) (*ent.Rule, domain.RuleTarget, error) {
	id, err := objectUUID(ctx, "rule")
	if err != nil {
		return nil, domain.RuleTarget{}, err
	}
	record, err := h.rules.GetRuleByUUID(ctx.Request().Context(), contextx.User(ctx).ID, id)
	if err != nil {
		return nil, domain.RuleTarget{}, tagError(err)
	}
	target, err := h.rules.TargetOf(ctx.Request().Context(), contextx.User(ctx).ID, record)
	if err != nil {
		return nil, target, tagError(err)
	}
	return record, target, nil
}

// Toggle pauses or resumes a rule, changing no memberships already made.
func (h *Rule) Toggle(ctx echo.Context) error {
	record, target, err := h.find(ctx)
	if err != nil {
		return err
	}
	if err := h.rules.SetRuleActive(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, !record.IsActive); err != nil {
		return tagError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, ruleSource(ctx, target))
}

// Delete confirms the named rule before permanently removing it.
func (h *Rule) Delete(ctx echo.Context) error {
	record, target, err := h.find(ctx)
	if err != nil {
		return err
	}
	if confirmed(ctx) {
		if err := h.rules.DeleteRule(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID); err != nil {
			return tagError(err)
		}
		return showResult(ctx, returnTo(ctx, ruleSource(ctx, target)), "Deleted rule “"+record.MatchPattern+"”")
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	asked := webcomponents.NewForm(carry(ctx, address(ctx, routenames.RuleDelete, record.UUID)), contextx.CSRFToken(ctx), "Delete rule").WithHidden(fieldConfirmed, confirmedYes).AsDanger().WithCancel("Keep it", returnTo(ctx, ruleSource(ctx, target)))
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading("Delete rule"), Body: []webcomponents.Part{
		{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage("Delete “"+record.MatchPattern+"”?", "Items already filed by this rule stay where they are.").WithVariant(webcomponents.MessageWarning)},
		{Kind: webcomponents.KindForm, Component: asked},
	}})
}

// Edit renders a pattern form, which the existing Rules list's Edit menu opens.
func (h *Rule) Edit(ctx echo.Context) error {
	record, target, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.renderEdit(ctx, record, target, ruleForm{Pattern: record.MatchPattern}, nil)
}

// Update saves a changed pattern without changing its target or memberships.
func (h *Rule) Update(ctx echo.Context) error {
	record, target, err := h.find(ctx)
	if err != nil {
		return err
	}
	values, failed, err := readRuleForm(ctx)
	if err != nil {
		return err
	}
	if len(failed) == 0 {
		_, err = h.rules.UpdateRule(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, values.Pattern)
		if err == nil {
			return showResult(ctx, returnTo(ctx, ruleSource(ctx, target)), "Saved rule “"+record.MatchPattern+"”")
		}
		if errors.Is(err, domain.ErrRuleExists) {
			failed["pattern"] = "This target already has this pattern."
		} else if failure, ok := errors.AsType[*domain.AppError](err); ok && failure.Code == domain.ErrorCodeValidation {
			failed["pattern"] = failure.Message
		} else {
			return tagError(err)
		}
	}
	return h.renderEdit(ctx, record, target, values, failed)
}

func (h *Rule) renderEdit(ctx echo.Context, record *ent.Rule, target domain.RuleTarget, values ruleForm, failed map[string]string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	asked, err := webcomponents.NewForm(carry(ctx, address(ctx, routenames.RuleUpdate, record.UUID)), contextx.CSRFToken(ctx), "Save rule").WithCancel("Cancel", returnTo(ctx, ruleSource(ctx, target))).From(values, failed, nil)
	if err != nil {
		return domain.NewInternalError(err)
	}
	return h.shell.renderStatus(ctx, lib, placeView{Heading: webcomponents.NewHeading("Edit rule"), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: asked}}}, statusOf(failed))
}

// FromSites adds one missing site rule for each distinct site in an owned catalog's active links.
func (h *Rule) FromSites(ctx echo.Context) error {
	id, err := objectUUID(ctx, "catalog")
	if err != nil {
		return err
	}
	catalog, err := h.catalogs.GetCatalogByUUID(ctx.Request().Context(), contextx.User(ctx).ID, id)
	if err != nil {
		return tagError(err)
	}
	target := domain.RuleTarget{Kind: domain.RuleTypeCatalog, UUID: id}
	seen := map[string]bool{}
	for page := 1; ; page++ {
		links, err := h.documents.GetDocuments(ctx.Request().Context(), contextx.User(ctx).ID, domain.DocumentFilter{CatalogID: catalog.ID, Type: domain.DocumentTypeLink, Page: page})
		if err != nil {
			return tagError(err)
		}
		for _, link := range links {
			if link.Domain == "" || seen[link.Domain] {
				continue
			}
			seen[link.Domain] = true
			if _, err := h.rules.CreateRule(ctx.Request().Context(), contextx.User(ctx).ID, domain.RuleParams{Target: target, Pattern: link.Domain}); err != nil && !errors.Is(err, domain.ErrRuleExists) {
				return tagError(err)
			}
		}
		if len(links) < domain.DocumentPageSize {
			break
		}
	}
	return ctx.Redirect(http.StatusSeeOther, ruleSource(ctx, target))
}

// Apply queues rules for the current user; optional target fields are verified before a source redirect.
func (h *Rule) Apply(ctx echo.Context) error {
	back := address(ctx, routenames.SettingsRules)
	if ctx.FormValue("target") != "" {
		target, err := ruleTargetOf(ctx)
		if err != nil {
			return err
		}
		if _, err := h.targetName(ctx, target); err != nil {
			return err
		}
		back = ruleSource(ctx, target)
	}
	if err := h.service.Enqueue(ctx.Request().Context(), contextx.User(ctx).ID); err != nil {
		return tagError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, back)
}
