package handlers

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// Order takes a drag permutation or a keyboard move among siblings.
func (h *Catalog) Order(ctx echo.Context) error {
	parent, err := catalogParentOf(ctx.QueryParam("parent"))
	if err != nil {
		return err
	}
	children, err := h.catalogs.ListChildren(ctx.Request().Context(), contextx.User(ctx).ID, parent)
	if err != nil {
		return catalogError(err)
	}
	var ids []uuid.UUID
	if move := ctx.QueryParam("move"); move != "" {
		id, err := uuid.Parse(ctx.QueryParam("id"))
		if err != nil {
			return domain.NewNotFoundError("catalog")
		}
		for _, record := range children {
			ids = append(ids, record.UUID)
		}
		i := slices.Index(ids, id)
		if i < 0 {
			return domain.NewNotFoundError("catalog")
		}
		j := i
		switch move {
		case "up":
			j--
		case "down":
			j++
		default:
			return domain.NewValidationError("Choose Move up or Move down.")
		}
		if j >= 0 && j < len(ids) {
			ids[i], ids[j] = ids[j], ids[i]
		}
	} else {
		ids, err = catalogIDs(ctx, "order")
		if err != nil {
			return err
		}
	}
	if err := h.catalogs.OrderCatalogs(ctx.Request().Context(), contextx.User(ctx).ID, parent, ids); err != nil {
		return catalogError(err)
	}
	if parent == uuid.Nil {
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Library))
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.LibraryCatalog, parent))
}

func catalogIDs(ctx echo.Context, field string) ([]uuid.UUID, error) {
	values, err := ctx.FormParams()
	if err != nil {
		return nil, domain.NewValidationError("The selection could not be read.")
	}
	var ids []uuid.UUID
	for _, value := range values[field] {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, domain.NewNotFoundError("catalog or item")
		}
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// Delete confirms the catalog and its subtree counts before marking the whole subtree deleted.
func (h *Catalog) Delete(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	if ctx.FormValue(fieldConfirmed) == confirmedYes {
		if err := h.catalogs.MarkCatalogDeleted(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID); err != nil {
			return catalogError(err)
		}
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Library)+"?deleted="+string(domain.TrashKindCatalog)+"."+record.UUID.String())
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	ids := []int{record.ID}
	for i := 0; i < len(ids); i++ {
		for _, child := range lib.catalogs {
			if child.ParentCatalogID != nil && *child.ParentCatalogID == ids[i] {
				ids = append(ids, child.ID)
			}
		}
	}
	// Catalogs carry their own items; count distinct active documents throughout the subtree.
	count, err := h.catalogs.CountDocumentsInCatalogs(ctx.Request().Context(), contextx.User(ctx).ID, ids)
	if err != nil {
		return err
	}
	asked := webcomponents.NewForm(address(ctx, routenames.CatalogDelete, record.UUID), contextx.CSRFToken(ctx), "Delete catalog").WithHidden(fieldConfirmed, confirmedYes).AsDanger().WithCancel("Keep it", address(ctx, routenames.LibraryCatalog, record.UUID))
	view := placeView{Heading: webcomponents.NewHeading("Delete catalog"), Body: []webcomponents.Part{
		{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage("Delete “"+record.Name+"”?", fmt.Sprintf("%s and %s are under it. The items stay in your library.", nounCount(len(ids)-1, "catalog"), nounCount(count, "item"))).WithVariant(webcomponents.MessageWarning)},
		{Kind: webcomponents.KindForm, Component: asked},
	}}
	return h.shell.render(ctx, lib, view)
}

// Tags renders the picker of tags on an owned catalog.
func (h *Catalog) Tags(ctx echo.Context) error { return h.catalogTags(ctx, false) }

// SaveTags replaces the owned catalog's tags.
func (h *Catalog) SaveTags(ctx echo.Context) error { return h.catalogTags(ctx, true) }

func (h *Catalog) catalogTags(ctx echo.Context, save bool) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	if save {
		ids, err := catalogIDs(ctx, "tag")
		if err != nil {
			return err
		}
		if err := h.catalogs.SetCatalogTags(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, ids); err != nil {
			return catalogError(err)
		}
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.LibraryCatalog, record.UUID))
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	selected := record.Edges.TagLinks
	checked := map[int]bool{}
	for _, link := range selected {
		checked[link.TagID] = true
	}
	picker := webcomponents.NewPicker("catalog-tags", "Tags on "+record.Name, address(ctx, routenames.CatalogTagsSave, record.UUID), "tag", contextx.CSRFToken(ctx))
	for _, tag := range lib.tags {
		picker.Add(tag.UUID.String(), tag.Name, string(tag.Color), 0, checked[tag.ID])
	}
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading("Tags on " + record.Name), Body: []webcomponents.Part{{Kind: webcomponents.KindPicker, Component: picker}}})
}

// DocumentCatalogs renders the catalog picker after checking the document's owner.
func (h *Catalog) DocumentCatalogs(ctx echo.Context) error { return h.documentCatalogs(ctx, false) }

// SaveDocumentCatalogs saves the catalog picker for an owned document.
func (h *Catalog) SaveDocumentCatalogs(ctx echo.Context) error { return h.documentCatalogs(ctx, true) }

func (h *Catalog) documentCatalogs(ctx echo.Context, save bool) error {
	id, err := objectUUID(ctx, "item")
	if err != nil {
		return err
	}
	current, err := h.catalogs.ListCatalogsOfDocument(ctx.Request().Context(), contextx.User(ctx).ID, id)
	if err != nil {
		return catalogError(err)
	}
	if save {
		ids, err := catalogIDs(ctx, "catalog")
		if err != nil {
			return err
		}
		if err := h.catalogs.SetDocumentCatalogs(ctx.Request().Context(), contextx.User(ctx).ID, id, ids); err != nil {
			return catalogError(err)
		}
		return ctx.Redirect(http.StatusSeeOther, backOf(ctx))
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	checked := map[int]bool{}
	for _, record := range current {
		checked[record.ID] = true
	}
	picker := webcomponents.NewPicker("document-catalogs", "Add to catalog", withBack(address(ctx, routenames.DocumentCatalogsSave, id), backOf(ctx)), "catalog", contextx.CSRFToken(ctx))
	labels := catalogLabels(lib.catalogs)
	for _, record := range lib.catalogs {
		picker.Add(record.UUID.String(), labels[record.ID], string(record.Color), 0, checked[record.ID])
	}
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading("Add to catalog"), Body: []webcomponents.Part{{Kind: webcomponents.KindPicker, Component: picker}}})
}
