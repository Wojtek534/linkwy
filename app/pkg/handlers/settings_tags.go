package handlers

import (
	"fmt"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// Settings renders the user's tags as the existing sortable Tag row table.
func (h *Tag) Settings(ctx echo.Context) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	heading := webcomponents.NewHeading("Tags").AddAction(webcomponents.KindLink, webcomponents.NewLink("New tag", address(ctx, routenames.TagNew)).AsButton())
	view := newEmptyPlace(heading, "No tags yet", "Tags label links, notes and catalogs. Create a tag to start.")
	view.Tabs = settingsTabs(ctx, routenames.SettingsTags)
	if len(lib.tags) > 0 {
		rows := make([]webcomponents.TagRow, 0, len(lib.tags))
		countsByTag, err := h.tags.CountsByTag(ctx.Request().Context(), contextx.User(ctx).ID)
		if err != nil {
			return tagError(err)
		}
		for _, record := range lib.tags {
			counts := countsByTag[record.UUID]
			usedBy := fmt.Sprintf("%s · %s · %s · %s", nounCount(counts.Links, "link"), nounCount(counts.Notes, "note"), nounCount(counts.Catalogs, "catalog"), nounCount(counts.Workpods, "workpod"))
			rows = append(rows, webcomponents.TagRow{ID: record.UUID.String(), Name: record.Name, Description: record.Description, Color: string(record.Color), Href: address(ctx, routenames.LibraryTag, record.UUID), UsedBy: usedBy, Rules: counts.Rules, Created: record.CreatedAt.Format(dateLayout)})
		}
		table := webcomponents.NewTagTable("tags", "Tags in their order", rows, address(ctx, routenames.TagOrder), contextx.CSRFToken(ctx),
			func(row webcomponents.TagRow) string { return address(ctx, routenames.TagEdit, row.ID) },
			func(row webcomponents.TagRow) string { return address(ctx, routenames.TagDelete, row.ID) })
		view.Body = []webcomponents.Part{{Kind: webcomponents.KindTable, Component: table}}
	}
	return h.shell.render(ctx, lib, view)
}
