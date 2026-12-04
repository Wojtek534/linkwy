package handlers

import (
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// Settings groups the user's rules by their live catalog or tag, with a way to open each source.
func (h *Rule) Settings(ctx echo.Context) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	records, err := h.rules.ListRules(ctx.Request().Context(), contextx.User(ctx).ID)
	if err != nil {
		return tagError(err)
	}
	view := newEmptyPlace(webcomponents.NewHeading("Rules"), "No rules yet", "Add rules in a catalog's or tag's Rules view.")
	view.Tabs = settingsTabs(ctx, routenames.SettingsRules)
	if len(records) == 0 {
		return h.shell.render(ctx, lib, view)
	}
	view.Body = nil
	seen := map[domain.RuleTarget]bool{}
	for _, record := range records {
		target, err := h.rules.TargetOf(ctx.Request().Context(), contextx.User(ctx).ID, record)
		if err != nil {
			return tagError(err)
		}
		if seen[target] {
			continue
		}
		seen[target] = true
		name, err := h.targetName(ctx, target)
		if err != nil {
			return err
		}
		list, err := makeRulesList(ctx, h.rules, target, "Rules for "+name, ruleForm{}, nil)
		if err != nil {
			return err
		}
		section := webcomponents.NewSection("target-"+target.UUID.String(), name).Add(webcomponents.KindLink, webcomponents.NewLink("Open rules for "+name, ruleSource(ctx, target))).Add(webcomponents.KindTable, list.Table)
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindSection, Component: section})
	}
	view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindForm, Component: webcomponents.NewForm(address(ctx, routenames.RuleApply), contextx.CSRFToken(ctx), "Apply to every item")})
	return h.shell.render(ctx, lib, view)
}
