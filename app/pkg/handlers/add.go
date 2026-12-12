package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// addPages lists the routes served by the individual creation handlers.
var addPages = []struct{ name, label, icon string }{
	{routenames.LinkNew, "New link", iconLink},
	{routenames.NoteNew, "New note", iconNote},
	{routenames.CatalogNew, "New catalog", iconCatalog},
	{routenames.WorkpodNew, "New workpod", iconWorkpod},
	{routenames.WorkspaceNew, "New workspace", iconWorkspace},
	{routenames.TagNew, "New tag", iconTag},
}

func addMenu(ctx echo.Context, trigger *webcomponents.Button) *webcomponents.Dropdown {
	menu := webcomponents.NewMenu(contextx.CSRFToken(ctx))
	for _, p := range addPages {
		path := address(ctx, p.name)
		switch ctx.Path() {
		case "/library/catalog/:uuid":
			switch p.name {
			case routenames.CatalogNew:
				path = param(path, "parent", ctx.Param(paramUUID))
			case routenames.LinkNew, routenames.NoteNew:
				path = param(path, "catalog", ctx.Param(paramUUID))
			}
		case "/library/tag/:uuid":
			if p.name == routenames.LinkNew || p.name == routenames.NoteNew {
				path = param(path, "tag", ctx.Param(paramUUID))
			}
		}
		menu.AddLink(p.label, addAddress(ctx, path), p.icon)
	}
	menu.AddSeparator().AddLink("Import", address(ctx, routenames.Import), "import")
	return webcomponents.NewDropdown(trigger, menu)
}

func addAddress(ctx echo.Context, path string) string {
	return param(withBack(path, cleanPlace(ctx)), "add", "1")
}

func cleanPlace(ctx echo.Context) string {
	return param(param(ctx.Request().URL.RequestURI(), "result", ""), "highlight", "")
}

func filingOf(ctx echo.Context) domain.Filing {
	return domain.Filing{Catalog: ctx.FormValue("catalog"), Tag: ctx.FormValue("tag")}
}

func filingFields(ctx echo.Context, lib *places, asked *webcomponents.Form) {
	values := filingOf(ctx)
	labels := catalogLabels(lib.catalogs)
	catalogs := []webcomponents.Option{{Label: "No catalog"}}
	for _, c := range lib.catalogs {
		catalogs = append(catalogs, webcomponents.Option{Value: c.UUID.String(), Label: labels[c.ID]})
	}
	tags := []webcomponents.Option{{Label: "No tag"}}
	for _, t := range lib.tags {
		tags = append(tags, webcomponents.Option{Value: t.UUID.String(), Label: t.Name, Color: string(t.Color)})
	}
	asked.Add(webcomponents.KindSelect, webcomponents.NewSelect(webcomponents.NewField("catalog", "Catalog").WithValue(values.Catalog), catalogs...))
	asked.Add(webcomponents.KindSelect, webcomponents.NewSelect(webcomponents.NewField("tag", "Tag").WithValue(values.Tag), tags...))
}

// carry keeps the origin through validation failures and a final submit.
func carry(ctx echo.Context, action string) string {
	if back := returnTo(ctx, ""); back != "" {
		action = withBack(action, back)
		if ctx.QueryParam("add") == "1" {
			action = param(action, "add", "1")
		}
	}
	return action
}

func afterSave(ctx echo.Context, fallback, message string) error {
	if back := returnTo(ctx, ""); back != "" {
		return showResult(ctx, back, message)
	}
	return ctx.Redirect(http.StatusSeeOther, fallback)
}
