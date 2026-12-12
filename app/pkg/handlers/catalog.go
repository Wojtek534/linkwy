package handlers

import (
	"errors"
	"net/http"
	"strings"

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

// Catalog serves catalog forms and the actions on the user's catalog tree.
type Catalog struct {
	shell    *shell
	catalogs adapter.CatalogRepository
}

func init() { Register(new(Catalog)) }

// Init takes the catalog store and page shell from the container.
func (h *Catalog) Init(c *services.Container) error {
	h.shell, h.catalogs = newShell(c), c.Repository.CatalogRepository
	return nil
}

// Routes returns the catalog routes, all requiring a user.
func (h *Catalog) Routes() []Route {
	one := "/catalog/:" + paramUUID
	return []Route{
		{Method: http.MethodGet, Path: "/catalog/new", Name: routenames.CatalogNew, Guard: GuardUser, Handler: h.New},
		{Method: http.MethodPost, Path: "/catalog", Name: routenames.CatalogCreate, Guard: GuardUser, Handler: h.Create},
		{Method: http.MethodGet, Path: one + "/edit", Name: routenames.CatalogEdit, Guard: GuardUser, Handler: h.Edit},
		{Method: http.MethodPost, Path: one, Name: routenames.CatalogUpdate, Guard: GuardUser, Handler: h.Update},
		{Method: http.MethodPost, Path: one + "/move", Name: routenames.CatalogMove, Guard: GuardUser, Handler: h.Move},
		{Method: http.MethodPost, Path: "/catalog/order", Name: routenames.CatalogOrder, Guard: GuardUser, Handler: h.Order},
		{Method: http.MethodPost, Path: one + "/delete", Name: routenames.CatalogDelete, Guard: GuardUser, Handler: h.Delete},
		{Method: http.MethodGet, Path: one + "/tags", Name: routenames.CatalogTags, Guard: GuardUser, Handler: h.Tags},
		{Method: http.MethodPost, Path: one + "/tags", Name: routenames.CatalogTagsSave, Guard: GuardUser, Handler: h.SaveTags},
		{Method: http.MethodGet, Path: "/document/:" + paramUUID + "/catalogs", Name: routenames.DocumentCatalogs, Guard: GuardUser, Handler: h.DocumentCatalogs},
		{Method: http.MethodPost, Path: "/document/:" + paramUUID + "/catalogs", Name: routenames.DocumentCatalogsSave, Guard: GuardUser, Handler: h.SaveDocumentCatalogs},
	}
}

// catalogForm is what the catalog form asks: a name, colour and drawing or emoji.
type catalogForm struct {
	Icon  string `form:"icon"`
	Emoji string `form:"icon_emoji"`
	Name  string `form:"name" label:"Name" validate:"required,max=100"`
	Color string `form:"color" label:"Colour" validate:"required,oneof=gray lightgray darkgray black red green teal blue yellow orange purple pink brown"`
}

type catalogParentForm struct {
	Parent string `form:"parent" label:"Parent catalog" kind:"select" validate:"omitempty,uuid"`
}

func catalogError(err error) error {
	if ent.IsNotFound(err) {
		return domain.NewNotFoundError("catalog or item")
	}
	if _, ok := errors.AsType[*domain.AppError](err); ok {
		return err
	}
	return domain.NewDatabaseError(err)
}

func (h *Catalog) find(ctx echo.Context) (*ent.Catalog, error) {
	id, err := objectUUID(ctx, "catalog")
	if err != nil {
		return nil, err
	}
	record, err := h.catalogs.GetCatalogByUUID(ctx.Request().Context(), contextx.User(ctx).ID, id)
	if err != nil {
		return nil, catalogError(err)
	}
	return record, nil
}

// New renders the catalog form, with a parent carried from the source catalog.
func (h *Catalog) New(ctx echo.Context) error {
	parent := ctx.QueryParam("parent")
	var failed map[string]string
	if parent != "" {
		id, err := uuid.Parse(parent)
		if err != nil {
			return domain.NewNotFoundError("catalog")
		}
		record, err := h.catalogs.GetCatalogByUUID(ctx.Request().Context(), contextx.User(ctx).ID, id)
		if err != nil {
			return catalogError(err)
		}
		if !domain.CatalogMoveFits(record.Level+1, 0) {
			failed = map[string]string{"parent": "A catalog tree has at most five levels."}
		}
	}
	return h.renderForm(ctx, nil, catalogForm{Color: string(domain.ColorGray)}, catalogParentForm{Parent: parent}, failed)
}

// Create creates a catalog and opens its list, or returns field errors on its form.
func (h *Catalog) Create(ctx echo.Context) error {
	return h.save(ctx, nil)
}

// Edit renders the form for an existing catalog and its move control.
func (h *Catalog) Edit(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.renderForm(ctx, record, catalogForm{Name: record.Name, Color: string(record.Color), Icon: record.Icon}, catalogParentForm{}, nil)
}

// Update saves the catalog's name, colour and icon.
func (h *Catalog) Update(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.save(ctx, record)
}

func (h *Catalog) save(ctx echo.Context, record *ent.Catalog) error {
	var values catalogForm
	submitted, err := form.Submit(ctx, &values)
	if err != nil {
		return domain.NewValidationError("The catalog form could not be read.")
	}
	// Ent's existing MaxLen counts UTF-8 bytes; return that limit beside the name, before saving.
	if len(values.Name) > 100 && submitted.Valid() {
		submitted.SetError("name", "Name is too long. Use fewer characters.")
	}
	var parent catalogParentForm
	if record == nil {
		p, err := form.Submit(ctx, &parent)
		if err != nil {
			return domain.NewValidationError("The parent could not be read.")
		}
		for key, message := range p.Errors() {
			submitted.SetError(key, message)
		}
	}
	chosen, iconErr := services.IconChoice(values.Icon, values.Emoji)
	if iconErr == nil {
		iconErr = (domain.IconParams{Icon: chosen}).Validate()
	}
	if iconErr != nil {
		submitted.SetError("icon", "Choose a drawing or one emoji.")
	}
	if !submitted.Valid() {
		return h.renderForm(ctx, record, values, parent, submitted.Errors())
	}
	params := domain.CatalogParams{Icon: chosen, Name: values.Name, Color: domain.Color(values.Color)}
	if parent.Parent != "" {
		params.Parent, err = uuid.Parse(parent.Parent)
		if err != nil {
			return domain.NewValidationError("Choose a parent catalog.")
		}
	}
	if record == nil {
		record, err = h.catalogs.CreateCatalog(ctx.Request().Context(), contextx.User(ctx).ID, params)
	} else {
		record, err = h.catalogs.UpdateCatalog(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, params)
	}
	if err != nil {
		if ent.IsNotFound(err) {
			return catalogError(err)
		}
		var failure *domain.AppError
		if errors.As(err, &failure) && failure.Code == domain.ErrorCodeValidation {
			submitted.SetError("parent", "A catalog tree has at most five levels.")
			return h.renderForm(ctx, nil, values, parent, submitted.Errors())
		}
		return catalogError(err)
	}
	return afterSave(ctx, address(ctx, routenames.LibraryCatalog, record.UUID), "Saved catalog “"+record.Name+"”")
}

// addColorPicker keeps a rejected colour linked to its radio group in the form's error summary.
func addColorPicker(asked *webcomponents.Form, value, message string) {
	picker := webcomponents.NewColorPicker("field-color", "color", "Colour", value)
	asked.Add(webcomponents.KindColorPicker, picker)
	if message != "" {
		asked.Errors = append(asked.Errors, webcomponents.FormError{ID: picker.Options[0].ID, Message: message})
	}
}

func parentOptions(lib *places, moving *ent.Catalog) []webcomponents.Option {
	options := []webcomponents.Option{{Value: "", Label: "No parent"}}
	labels := catalogLabels(lib.catalogs)
	excluded := make(map[int]bool)
	height := 0
	if moving != nil {
		excluded[moving.ID] = true
		// ListCatalogs orders parents before children, so one pass finds the entire subtree.
		for _, record := range lib.catalogs {
			if record.ParentCatalogID != nil && excluded[*record.ParentCatalogID] {
				excluded[record.ID] = true
				height = max(height, record.Level-moving.Level)
			}
		}
	}
	for _, record := range lib.catalogs {
		if excluded[record.ID] || !domain.CatalogMoveFits(record.Level+1, height) {
			continue
		}
		options = append(options, webcomponents.Option{Value: record.UUID.String(), Label: labels[record.ID]})
	}
	return options
}

func (h *Catalog) renderForm(ctx echo.Context, record *ent.Catalog, values catalogForm, parent catalogParentForm, failed map[string]string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	if record != nil && record.ParentCatalogID != nil {
		for _, catalog := range lib.catalogs {
			if catalog.ID == *record.ParentCatalogID {
				parent.Parent = catalog.UUID.String()
				break
			}
		}
	}
	title, action := "New catalog", address(ctx, routenames.CatalogCreate)
	if record != nil {
		title, action = "Edit catalog", address(ctx, routenames.CatalogUpdate, record.UUID)
	}
	asked := webcomponents.NewForm(carry(ctx, action), contextx.CSRFToken(ctx), "Save catalog").WithCancel("Cancel", returnTo(ctx, address(ctx, routenames.LibraryCatalogs)))
	asked.Add(webcomponents.KindField, webcomponents.NewField("name", "Name").WithValue(values.Name).WithError(failed["name"]))
	addColorPicker(asked, values.Color, failed["color"])
	addIconPicker(ctx, h.shell.icons, asked, values.Icon, values.Emoji, values.Name, values.Color, iconCatalog, failed["icon"])

	if record == nil {
		if _, err := asked.From(parent, failed, map[string][]webcomponents.Option{"parent": parentOptions(lib, nil)}); err != nil {
			return domain.NewInternalError(err)
		}
	}
	view := placeView{Heading: webcomponents.NewHeading(title), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: asked}}}
	if record != nil {
		move, err := webcomponents.NewForm(address(ctx, routenames.CatalogMove, record.UUID), contextx.CSRFToken(ctx), "Move catalog").From(parent, failed, map[string][]webcomponents.Option{"parent": parentOptions(lib, record)})
		if err != nil {
			return domain.NewInternalError(err)
		}
		move.Submit.WithVariant(webcomponents.ButtonNeutral)
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindSection, Component: webcomponents.NewSection("catalog-move", "Move catalog").Add(webcomponents.KindForm, move)})
		parentID := uuid.Nil
		for _, catalog := range lib.catalogs {
			if record.ParentCatalogID != nil && catalog.ID == *record.ParentCatalogID {
				parentID = catalog.UUID
				break
			}
		}
		siblings, err := h.catalogs.ListChildren(ctx.Request().Context(), contextx.User(ctx).ID, parentID)
		if err != nil {
			return catalogError(err)
		}
		orderAction := address(ctx, routenames.CatalogOrder)
		if parentID != uuid.Nil {
			orderAction += "?parent=" + parentID.String()
		}
		order := webcomponents.NewSortable("sibling-order", "Catalog order", orderAction, contextx.CSRFToken(ctx))
		for _, sibling := range siblings {
			order.Add(webcomponents.SortableItem{ID: sibling.UUID.String(), Label: sibling.Name, Icon: h.shell.icons.Object(ctx, sibling.Icon, iconCatalog), Color: string(sibling.Color)})
		}
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindFold, Component: webcomponents.NewFold("sibling-order-fold", "Change catalog order").Add(webcomponents.KindSortable, order)})
	}
	if ctx.Request().Header.Get("X-Linkwy-Dialog") == "1" {
		dialog := webcomponents.NewTaskPane(title, asked, nil)
		if record != nil {
			dialog.Tabs = webcomponents.NewTabs("Catalog settings").Add("Details", "#details").Add("Move and order", "#placement").WithCurrent("#details")
			dialog.Additional = view.Body[1:]
		}
		return h.shell.renderer.RenderPart(ctx, "dialog", dialog)
	}
	return h.shell.renderStatus(ctx, lib, view, statusOf(failed))
}

// Move changes the catalog's parent, preserving all descendants' relative levels.
func (h *Catalog) Move(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	parent, err := catalogParentOf(ctx.FormValue("parent"))
	if err != nil {
		return err
	}
	if err := h.catalogs.MoveCatalog(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, parent); err != nil {
		if failure, ok := errors.AsType[*domain.AppError](err); ok && failure.Code == domain.ErrorCodeValidation {
			return h.renderForm(ctx, record, catalogForm{Name: record.Name, Color: string(record.Color), Icon: record.Icon}, catalogParentForm{}, map[string]string{"parent": failure.Message})
		}
		return catalogError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.LibraryCatalog, record.UUID))
}

func catalogParentOf(value string) (uuid.UUID, error) {
	if value == "" {
		return uuid.Nil, nil
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, domain.NewNotFoundError("catalog")
	}
	return id, nil
}

// catalogLabels identifies every choice by its ancestor path, independently of the list's ordering.
func catalogLabels(catalogs []*ent.Catalog) map[int]string {
	byID := make(map[int]*ent.Catalog, len(catalogs))
	labels := make(map[int]string, len(catalogs))
	for _, item := range catalogs {
		byID[item.ID] = item
	}
	for _, record := range catalogs {
		names := []string{record.Name}
		for parent := record.ParentCatalogID; parent != nil; {
			ancestor := byID[*parent]
			if ancestor == nil || len(names) > len(catalogs) {
				break
			}
			names = append([]string{ancestor.Name}, names...)
			parent = ancestor.ParentCatalogID
		}
		labels[record.ID] = strings.Join(names, " › ")
	}
	return labels
}
