package handlers

import (
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

const (
	queryAction = "action"
	fieldItem   = "item"
	fieldBack   = "back"
	// bulkMax is how many rows one action takes: no page lists more than a page of them.
	bulkMax = domain.DocumentPageSize

	messageNoBulk = "That action on the selected rows could not be read"
)

// backOf returns where an action on a list leads back to: the address sent, where it is a path of this app —
// one slash, then no second slash or backslash, so that it names no other site — and All items otherwise.
func backOf(ctx echo.Context) string {
	back := ctx.FormValue(fieldBack)
	if !strings.HasPrefix(back, "/") || strings.HasPrefix(back, "//") || strings.ContainsAny(back, "\\\t\r\n") {
		return address(ctx, routenames.Library)
	}
	return back
}

// itemsOf reads the rows an action names: 400 for one that is no id, or for more than a page of them.
func itemsOf(ctx echo.Context) ([]uuid.UUID, error) {
	values, err := ctx.FormParams()
	if err != nil {
		return nil, domain.NewValidationError(messageNoBulk)
	}
	sent := values[fieldItem]
	if len(sent) > bulkMax {
		return nil, domain.NewValidationError(messageNoBulk)
	}
	ids := make([]uuid.UUID, 0, len(sent))
	for _, value := range sent {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, domain.NewValidationError(messageNoBulk)
		}
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// Bulk takes an action on the rows ticked in a list — fetch their pages again, or delete them — and leads back
// to the list. A delete first asks, naming how many; the rows of another user are left as they are, since each
// is looked for among the request's user's own.
func (h *Library) Bulk(ctx echo.Context) error {
	ids, err := itemsOf(ctx)
	if err != nil {
		return err
	}
	back := backOf(ctx)
	if len(ids) == 0 {
		return ctx.Redirect(http.StatusSeeOther, back)
	}
	owner := contextx.User(ctx).ID
	switch ctx.QueryParam(queryAction) {
	case bulkAddWorkpod:
		return h.bulkWorkpod(ctx, ids, back)
	case bulkAddTag, bulkRemoveTag:
		return h.bulkTag(ctx, ids, back)
	case bulkAddCatalog, bulkRemoveCatalog:
		return h.bulkCatalog(ctx, ids, back)
	case bulkRefetch:
		if _, err := h.links.Refetch(ctx.Request().Context(), owner, ids); err != nil {
			return domain.NewDatabaseError(err)
		}
	case bulkDelete:
		if ctx.FormValue(fieldConfirmed) != confirmedYes {
			return h.confirmBulkDelete(ctx, ids, back)
		}
		if _, err := h.documents.MarkDeleted(ctx.Request().Context(), owner, ids); err != nil {
			return domain.NewDatabaseError(err)
		}
	default:
		return domain.NewValidationError(messageNoBulk)
	}
	return ctx.Redirect(http.StatusSeeOther, back)
}

// confirmBulkDelete prints the page that asks whether the ticked rows are to be deleted.
func (h *Library) confirmBulkDelete(ctx echo.Context, ids []uuid.UUID, back string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	sent := make([]string, 0, len(ids))
	for _, id := range ids {
		sent = append(sent, id.String())
	}
	count := nounCount(len(ids), "item")
	asked := webcomponents.NewForm(address(ctx, routenames.LibraryBulk)+"?"+queryAction+"="+bulkDelete, contextx.CSRFToken(ctx), "Delete "+count).
		WithHidden(fieldItem, sent...).WithHidden(fieldBack, back).WithHidden(fieldConfirmed, confirmedYes).
		AsDanger().WithCancel("Keep them", back)
	view := placeView{Heading: webcomponents.NewHeading("Delete " + count), Body: []webcomponents.Part{
		{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage("Delete the "+count+" you selected?",
			"They leave every list, catalog and tag they stand in.").WithVariant(webcomponents.MessageWarning)},
		{Kind: webcomponents.KindForm, Component: asked},
	}}
	return h.shell.render(ctx, lib, view)
}

// bulkCatalog asks for a catalog once, carrying the selected rows through the form.
func (h *Library) bulkCatalog(ctx echo.Context, ids []uuid.UUID, back string) error {
	owner := contextx.User(ctx).ID
	for _, id := range ids {
		if _, err := h.catalogs.ListCatalogsOfDocument(ctx.Request().Context(), owner, id); err != nil {
			return catalogError(err)
		}
	}
	if ctx.FormValue("catalog") != "" {
		id, err := uuid.Parse(ctx.FormValue("catalog"))
		if err != nil {
			return domain.NewNotFoundError("catalog")
		}
		if ctx.QueryParam(queryAction) == bulkAddCatalog {
			err = h.catalogs.AddDocuments(ctx.Request().Context(), owner, id, ids)
		} else {
			err = h.catalogs.RemoveDocuments(ctx.Request().Context(), owner, id, ids)
		}
		if err != nil {
			return catalogError(err)
		}
		return ctx.Redirect(http.StatusSeeOther, back)
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	count := nounCount(len(ids), "item")
	heading := "Add " + count + " to a catalog"
	title := "Add to catalog"
	if ctx.QueryParam(queryAction) == bulkRemoveCatalog {
		title = "Remove from catalog"
		heading = "Remove " + count + " from a catalog"
	}
	options := []webcomponents.Option{{Value: "", Label: "Choose a catalog"}}
	labels := catalogLabels(lib.catalogs)
	for _, record := range lib.catalogs {
		options = append(options, webcomponents.Option{Value: record.UUID.String(), Label: labels[record.ID]})
	}
	asked := webcomponents.NewForm(address(ctx, routenames.LibraryBulk)+"?action="+ctx.QueryParam(queryAction), contextx.CSRFToken(ctx), title).WithHidden(fieldBack, back).WithCancel("Cancel", back)
	for _, id := range ids {
		asked.WithHidden(fieldItem, id.String())
	}
	asked.Add(webcomponents.KindSelect, webcomponents.NewSelect(webcomponents.NewField("catalog", "Catalog"), options...))
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading(heading), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: asked}}})
}

// bulkTag carries the selection to a tag choice, then changes all memberships atomically.
func (h *Library) bulkTag(ctx echo.Context, ids []uuid.UUID, back string) error {
	owner := contextx.User(ctx).ID
	for _, id := range ids {
		if _, err := h.tags.ListTagsOfDocument(ctx.Request().Context(), owner, id); err != nil {
			return tagError(err)
		}
	}
	if value := ctx.FormValue("tag"); value != "" {
		id, err := uuid.Parse(value)
		if err != nil {
			return domain.NewNotFoundError("tag")
		}
		if err := h.tags.ChangeDocumentTags(ctx.Request().Context(), owner, ids, id, ctx.QueryParam(queryAction) == bulkAddTag); err != nil {
			return tagError(err)
		}
		return ctx.Redirect(http.StatusSeeOther, back)
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	count := nounCount(len(ids), "item")
	heading := "Add a tag to " + count
	title := "Add tag"
	if ctx.QueryParam(queryAction) == bulkRemoveTag {
		title = "Remove tag"
		heading = "Remove a tag from " + count
	}
	options := []webcomponents.Option{{Value: "", Label: "Choose a tag"}}
	for _, record := range lib.tags {
		options = append(options, webcomponents.Option{Value: record.UUID.String(), Label: record.Name})
	}
	asked := webcomponents.NewForm(address(ctx, routenames.LibraryBulk)+"?action="+ctx.QueryParam(queryAction), contextx.CSRFToken(ctx), title).WithHidden(fieldBack, back).WithCancel("Cancel", back)
	for _, id := range ids {
		asked.WithHidden(fieldItem, id.String())
	}
	asked.Add(webcomponents.KindSelect, webcomponents.NewSelect(webcomponents.NewField("tag", "Tag"), options...))
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading(heading), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: asked}}})
}
