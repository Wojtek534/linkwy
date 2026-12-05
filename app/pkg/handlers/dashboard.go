package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// Dashboard serves pinned groups, recent items and their personalization menu.
type Dashboard struct {
	shell     *shell
	pins      adapter.PinRepository
	documents adapter.DocumentRepository
}

func init() { Register(new(Dashboard)) }

// Init takes the owned stores and page shell.
func (h *Dashboard) Init(c *services.Container) error {
	h.shell, h.pins, h.documents = newShell(c), c.Repository.PinRepository, c.Repository.DocumentRepository
	return nil
}

// Routes returns the Dashboard and its customization action.
func (h *Dashboard) Routes() []Route {
	return []Route{{Method: http.MethodGet, Path: "/dashboard", Name: routenames.Dashboard, Guard: GuardUser, Handler: h.Page}, {Method: http.MethodPost, Path: "/dashboard/customize", Name: routenames.DashboardCustomize, Guard: GuardUser, Handler: h.Customize}}
}

// Page renders up to eight documents per panel and the visible pinned place groups in the user's order.
func (h *Dashboard) Page(ctx echo.Context) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	groups := lib.dashboard
	heading := webcomponents.NewHeading("Dashboard")
	menu := webcomponents.NewMenu(contextx.CSRFToken(ctx))
	view := placeView{Heading: heading}
	for i, g := range groups {
		base := address(ctx, routenames.DashboardCustomize) + "?kind=" + string(g.Kind)
		label := "Hide "
		if !g.Visible {
			label = "Show "
		}
		visible := "0"
		if !g.Visible {
			visible = "1"
		}
		menu.AddAction(label+pinGroupLabel(g.Kind), base+"&visible="+visible, "")
		if i > 0 {
			menu.AddAction("Move "+pinGroupLabel(g.Kind)+" up", base+"&move=up", "arrowup")
		}
		if i < len(groups)-1 {
			menu.AddAction("Move "+pinGroupLabel(g.Kind)+" down", base+"&move=down", "arrowdown")
		}
		if !g.Visible {
			continue
		}

		var objects []adapter.PinnedObject
		if g.Kind == domain.PinTypeLink || g.Kind == domain.PinTypeNote {
			docs, err := h.pins.PinnedDocuments(ctx.Request().Context(), contextx.User(ctx).ID, g.Kind, 8)
			if err != nil {
				return workpodError(err)
			}
			view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindPanel, Component: dashboardPanel(ctx, "pinned-"+string(g.Kind), pinGroupLabel(g.Kind), docs)})
		} else {
			for _, object := range lib.pinned {
				if object.Kind == g.Kind {
					objects = append(objects, object)
				}
			}
			if len(objects) == 0 {
				continue
			}
			section := webcomponents.NewSection("dashboard-pinned-"+string(g.Kind), pinGroupLabel(g.Kind))
			for _, object := range objects[:min(8, len(objects))] {
				section.Add(webcomponents.KindLink, webcomponents.NewLink(named(object.Name, "Untitled "+string(object.Kind)), pinObjectAddress(ctx, g.Kind, object.UUID)).WithIcon(string(g.Kind)))
			}
			view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindSection, Component: section})
		}
	}
	heading.AddAction(webcomponents.KindDropdown, webcomponents.NewDropdown(webcomponents.NewButton("Customize").WithIconAfter("dropdown-arrow"), menu).WithAlignEnd())
	for _, recent := range []struct {
		id, title string
		sort      domain.DocumentSort
	}{{"recent-used", "Recently used", domain.DocumentSortUsed}, {"recent-added", "Recently added", domain.DocumentSortNewest}} {
		docs, err := h.documents.RecentDocuments(ctx.Request().Context(), contextx.User(ctx).ID, recent.sort, 8)
		if err != nil {
			return workpodError(err)
		}
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindPanel, Component: dashboardPanel(ctx, recent.id, recent.title, docs)})
	}
	return h.shell.render(ctx, lib, view)
}

func dashboardPanel(ctx echo.Context, id, title string, docs []*ent.Document) *webcomponents.Panel {
	list := webcomponents.NewLibrary("dashboard-"+id, title).WithMode(webcomponents.ModeList).WithEmpty(webcomponents.NewEmptyState("Nothing here yet", "Items you pin, open or save appear here."))
	for _, doc := range docs {
		list.Add(newRow(ctx, doc, contextx.CSRFToken(ctx)))
	}
	return webcomponents.NewPanel(id, title).WithCount(nounCount(len(docs), "item")).Add(webcomponents.KindLibrary, list)
}

// Customize changes one group's visibility or its position, leaving every other preference intact.
func (h *Dashboard) Customize(ctx echo.Context) error {

	kind := domain.PinType(ctx.QueryParam("kind"))
	var visible *bool
	move := 0
	switch ctx.QueryParam("visible") {
	case "0", "1":
		value := ctx.QueryParam("visible") == "1"
		visible = &value
	case "":
		switch ctx.QueryParam("move") {
		case "up":
			move = -1
		case "down":
			move = 1
		default:
			return domain.NewValidationError("Choose a visibility or order change.")
		}
	default:
		return domain.NewValidationError("Choose Show or Hide.")
	}
	if err := h.pins.UpdateDashboardGroup(ctx.Request().Context(), contextx.User(ctx).ID, kind, visible, move); err != nil {
		return workpodError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Dashboard))
}
