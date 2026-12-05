package handlers

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// Start serves the chosen folded-group first run, which also remains reachable from Import & export.
type Start struct {
	shell     *shell
	templates *services.Templates
}

func init() { Register(new(Start)) }

// Init takes the validated template service and shell.
func (h *Start) Init(c *services.Container) error {
	h.shell, h.templates = newShell(c), c.Templates
	return nil
}

// Routes returns the authenticated creator and its staged form submission.
func (h *Start) Routes() []Route {
	return []Route{{Method: http.MethodGet, Path: "/start", Name: routenames.Start, Guard: GuardUser, Handler: h.Page}, {Method: http.MethodPost, Path: "/start", Name: routenames.StartSave, Guard: GuardUser, Handler: h.Save}}
}

func creatorStage(ctx echo.Context) (int, error) {
	raw := ctx.QueryParam("step")
	if raw == "" {
		return 0, nil
	}
	step, err := strconv.Atoi(raw)
	if err != nil || step < 0 || step > 2 {
		return 0, domain.NewValidationError("Choose a first-run step.")
	}
	return step, nil
}

func creatorAddress(ctx echo.Context, step int, catalogs []string) string {
	query := url.Values{"step": {strconv.Itoa(step)}}
	for _, id := range catalogs {
		query.Add("catalog", id)
	}
	return address(ctx, routenames.Start) + "?" + query.Encode()
}

func (h *Start) catalogChoices(ctx echo.Context) ([]string, error) {
	chosen := ctx.QueryParams()["catalog"]
	if err := h.templates.ValidateSelection(chosen); err != nil {
		return nil, err
	}
	for _, id := range chosen {
		if strings.HasPrefix(id, "tags.") {
			return nil, domain.NewValidationError("Choose catalogs in the catalog step.")
		}
	}
	return chosen, nil
}

// Page builds the welcome, catalogs or tags entirely from the existing Creator component.
func (h *Start) Page(ctx echo.Context) error {
	step, err := creatorStage(ctx)
	if err != nil {
		return err
	}
	chosen, err := h.catalogChoices(ctx)
	if err != nil {
		return err
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	creator := webcomponents.NewCreator(step, "Welcome", "Catalogs", "Tags").AsFolded().WithForm(creatorAddress(ctx, step, chosen), contextx.CSRFToken(ctx))
	if step == 1 {
		creator.WithForm(creatorAddress(ctx, step, nil), contextx.CSRFToken(ctx))
	}
	if step == 0 {
		creator.WithText("Welcome to Linkwy", "Start with catalogs and tags that fit your work, or with an empty library.").WithActions(nil, webcomponents.NewButton("Start with an empty library").AsSubmit("action", "empty"), webcomponents.NewButton("Get started").WithVariant(webcomponents.ButtonAccent).AsSubmit("action", "next"))
	} else {
		tags := step == 2
		title, noun, next := "Choose your catalogs", "catalog", "Next: tags"
		if tags {
			title, noun, next = "Choose your tags", "tag", "Create library"
		}
		creator.WithText(title, "Choose what fits. Each choice includes its site rules; leave the rest unticked.")
		selected := map[string]bool{}
		for _, id := range chosen {
			selected[id] = true
		}
		for _, group := range h.templates.Groups(tags) {
			view := webcomponents.CreatorGroup{ID: "creator-" + group.ID, Name: group.Name, Description: group.Description}
			for _, item := range group.Items {
				view.Templates = append(view.Templates, webcomponents.NewCreatorTemplate(noun, item.ID, item.Name, string(item.Color), item.Icon, len(item.Rules), selected[item.ID]))
			}
			creator.AddGroup(view, noun)
		}
		creator.WithActions(webcomponents.NewLink("Back", creatorAddress(ctx, step-1, chosen)), webcomponents.NewButton("Skip "+noun+"s").AsSubmit("action", "skip"), webcomponents.NewButton(next).WithVariant(webcomponents.ButtonAccent).AsSubmit("action", "next"))
	}
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading(creator.Title), Creator: creator})
}

// Save carries a validated selection between steps, applying it only at the final commit or welcome skip.
func (h *Start) Save(ctx echo.Context) error {
	step, err := creatorStage(ctx)
	if err != nil {
		return err
	}
	catalogs, err := h.catalogChoices(ctx)
	if err != nil {
		return err
	}
	action := ctx.FormValue("action")
	if action != "next" && action != "skip" && action != "empty" {
		return domain.NewValidationError("Choose the next step or Skip.")
	}
	if action == "empty" {
		if step != 0 {
			return domain.NewValidationError("Start empty from the welcome.")
		}
		if err := h.templates.Apply(ctx.Request().Context(), contextx.User(ctx).ID, nil); err != nil {
			return workpodError(err)
		}
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Library))
	}
	if step == 0 {
		return ctx.Redirect(http.StatusSeeOther, creatorAddress(ctx, 1, catalogs))
	}
	values, err := ctx.FormParams()
	if err != nil {
		return domain.NewValidationError("The template choices could not be read.")
	}
	if step == 1 {
		catalogs = values["catalog"]
		if action == "skip" {
			catalogs = nil
		}
		if err := h.templates.ValidateSelection(catalogs); err != nil {
			return err
		}
		for _, id := range catalogs {
			if strings.HasPrefix(id, "tags.") {
				return domain.NewValidationError("Choose catalogs in this step.")
			}
		}
		return ctx.Redirect(http.StatusSeeOther, creatorAddress(ctx, 2, catalogs))
	}
	tags := values["tag"]
	if action == "skip" {
		tags = nil
	}
	for _, id := range tags {
		if !strings.HasPrefix(id, "tags.") {
			return domain.NewValidationError("Choose tags in this step.")
		}
	}
	if err := h.templates.Apply(ctx.Request().Context(), contextx.User(ctx).ID, append(append([]string{}, catalogs...), tags...)); err != nil {
		return workpodError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Library))
}
