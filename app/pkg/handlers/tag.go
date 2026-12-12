package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"slices"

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

// Tag serves tag forms, ordering, deletion and the document tag picker.
type Tag struct {
	shell *shell
	tags  adapter.TagRepository
}

func init() { Register(new(Tag)) }

// Init takes the tag store and shell from the container.
func (h *Tag) Init(c *services.Container) error {
	h.shell, h.tags = newShell(c), c.Repository.TagRepository
	return nil
}

// Routes returns the tag routes, all requiring a user.
func (h *Tag) Routes() []Route {
	one := "/tag/:" + paramUUID
	return []Route{
		{Method: http.MethodGet, Path: "/settings/tags", Name: routenames.SettingsTags, Guard: GuardUser, Handler: h.Settings},
		{Method: http.MethodGet, Path: "/tag/new", Name: routenames.TagNew, Guard: GuardUser, Handler: h.New},
		{Method: http.MethodPost, Path: "/tag", Name: routenames.TagCreate, Guard: GuardUser, Handler: h.Create},
		{Method: http.MethodGet, Path: one + "/edit", Name: routenames.TagEdit, Guard: GuardUser, Handler: h.Edit},
		{Method: http.MethodPost, Path: one, Name: routenames.TagUpdate, Guard: GuardUser, Handler: h.Update},
		{Method: http.MethodPost, Path: "/tag/order", Name: routenames.TagOrder, Guard: GuardUser, Handler: h.Order},
		{Method: http.MethodGet, Path: one + "/delete", Name: routenames.TagDelete + ".view", Guard: GuardUser, Handler: h.Delete},
		{Method: http.MethodPost, Path: one + "/delete", Name: routenames.TagDelete, Guard: GuardUser, Handler: h.Delete},
		{Method: http.MethodGet, Path: "/document/:" + paramUUID + "/tags", Name: routenames.DocumentTags, Guard: GuardUser, Handler: h.DocumentTags},
		{Method: http.MethodPost, Path: "/document/:" + paramUUID + "/tags", Name: routenames.DocumentTagsSave, Guard: GuardUser, Handler: h.SaveDocumentTags},
	}
}

type tagForm struct {
	Icon        string `form:"icon"`
	Emoji       string `form:"icon_emoji"`
	Name        string `form:"name" label:"Name" validate:"required,max=25"`
	Description string `form:"description" label:"Description" kind:"textarea" validate:"max=150"`
	Color       string `form:"color" label:"Colour" validate:"required,oneof=gray lightgray darkgray black red green teal blue yellow orange purple pink brown"`
}

func tagError(err error) error {
	if ent.IsNotFound(err) {
		return domain.NewNotFoundError("tag or item")
	}
	if _, ok := errors.AsType[*domain.AppError](err); ok {
		return err
	}
	return domain.NewDatabaseError(err)
}

func (h *Tag) find(ctx echo.Context) (*ent.Tag, error) {
	id, err := objectUUID(ctx, "tag")
	if err != nil {
		return nil, err
	}
	record, err := h.tags.GetTagByUUID(ctx.Request().Context(), contextx.User(ctx).ID, id)
	if err != nil {
		return nil, tagError(err)
	}
	return record, nil
}

// New renders the form for a new tag.
func (h *Tag) New(ctx echo.Context) error {
	return h.renderForm(ctx, nil, tagForm{Color: string(domain.ColorGray)}, nil)
}

// Create saves a new tag, returning duplicate-name and validation errors beside their fields.
func (h *Tag) Create(ctx echo.Context) error { return h.save(ctx, nil) }

// Edit renders the form for the user's tag.
func (h *Tag) Edit(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.renderForm(ctx, record, tagForm{Name: record.Name, Description: record.Description, Color: string(record.Color), Icon: record.Icon}, nil)
}

// Update saves the user's tag's words, colour and icon.
func (h *Tag) Update(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.save(ctx, record)
}

func (h *Tag) save(ctx echo.Context, record *ent.Tag) error {
	var values tagForm
	submitted, err := form.Submit(ctx, &values)
	if err != nil {
		return domain.NewValidationError("The tag form could not be read.")
	}
	// Ent's existing limits count UTF-8 bytes; keep that error at its field too.
	if len(values.Name) > 25 && submitted.Errors()["name"] == "" {
		submitted.SetError("name", "Name is too long. Use fewer characters.")
	}
	if len(values.Description) > 150 && submitted.Errors()["description"] == "" {
		submitted.SetError("description", "Description is too long. Use fewer characters.")
	}
	chosen, iconErr := services.IconChoice(values.Icon, values.Emoji)
	if iconErr == nil {
		iconErr = (domain.IconParams{Icon: chosen}).Validate()
	}
	if iconErr != nil {
		submitted.SetError("icon", "Choose a drawing or one emoji.")
	}
	if !submitted.Valid() {
		return h.renderForm(ctx, record, values, submitted.Errors())
	}
	params := domain.TagParams{Icon: chosen, Name: values.Name, Description: values.Description, Color: domain.Color(values.Color)}
	verb := "Saved"
	if record == nil {
		verb = "Created"
		record, err = h.tags.CreateTag(ctx.Request().Context(), contextx.User(ctx).ID, params)
	} else {
		_, err = h.tags.UpdateTag(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, params)
	}
	if errors.Is(err, domain.ErrTagExists) {
		submitted.SetError("name", "A tag of this name already exists.")
		return h.renderForm(ctx, record, values, submitted.Errors())
	}
	if err != nil {
		return tagError(err)
	}
	return showResult(ctx, param(returnTo(ctx, address(ctx, routenames.SettingsTags)), "highlight", record.UUID.String()), verb+" tag “"+values.Name+"”")
}

func (h *Tag) renderForm(ctx echo.Context, record *ent.Tag, values tagForm, failed map[string]string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	title, action := "New tag", address(ctx, routenames.TagCreate)
	if record != nil {
		title, action = "Edit tag", address(ctx, routenames.TagUpdate, record.UUID)
	}
	asked := webcomponents.NewForm(carry(ctx, action), contextx.CSRFToken(ctx), "Save tag").WithCancel("Cancel", returnTo(ctx, address(ctx, routenames.SettingsTags)))
	asked.Add(webcomponents.KindField, webcomponents.NewField("name", "Name").WithValue(values.Name).WithError(failed["name"]))
	description := webcomponents.NewField("description", "Description").AsOptional().WithValue(values.Description).WithError(failed["description"])
	asked.Add(webcomponents.KindTextArea, webcomponents.NewTextArea(description))
	addColorPicker(asked, values.Color, failed["color"])
	addIconPicker(ctx, h.shell.icons, asked, values.Icon, values.Emoji, values.Name, values.Color, iconTag, failed["icon"])
	trail := webcomponents.NewTrail().Add("Tags", address(ctx, routenames.SettingsTags)).Add(title, ctx.Request().URL.Path)
	return h.shell.renderStatus(ctx, lib, placeView{Heading: webcomponents.NewHeading(title).WithTrail(trail), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: asked}}}, statusOf(failed))
}

// Order takes a drag permutation or Move up or Move down, then returns to Settings.
func (h *Tag) Order(ctx echo.Context) error {
	var ids []uuid.UUID
	if move := ctx.QueryParam("move"); move != "" {
		records, err := h.tags.ListTags(ctx.Request().Context(), contextx.User(ctx).ID)
		if err != nil {
			return tagError(err)
		}
		for _, record := range records {
			ids = append(ids, record.UUID)
		}
		id, err := uuid.Parse(ctx.QueryParam("id"))
		if err != nil {
			return domain.NewNotFoundError("tag")
		}
		i := slices.Index(ids, id)
		if i < 0 {
			return domain.NewNotFoundError("tag")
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
		var err error
		ids, err = catalogIDs(ctx, "order")
		if err != nil {
			return err
		}
	}
	if err := h.tags.OrderTags(ctx.Request().Context(), contextx.User(ctx).ID, ids); err != nil {
		return tagError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.SettingsTags))
}

// Delete confirms the count before permanently deleting the tag and all its memberships.
func (h *Tag) Delete(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	if confirmed(ctx) {
		if err := h.tags.DeleteTag(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID); err != nil {
			return tagError(err)
		}
		return showResult(ctx, address(ctx, routenames.SettingsTags), "Deleted tag “"+record.Name+"”")
	}
	counts, err := h.tags.CountByTag(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID)
	if err != nil {
		return tagError(err)
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	asked := webcomponents.NewForm(carry(ctx, address(ctx, routenames.TagDelete, record.UUID)), contextx.CSRFToken(ctx), "Delete tag").WithHidden(fieldConfirmed, confirmedYes).AsDanger().WithCancel("Keep it", returnTo(ctx, address(ctx, routenames.SettingsTags)))
	message := fmt.Sprintf("%s, %s, %s and %s carry this tag. Deleting it also removes %s. Your items stay.",
		nounCount(counts.Links, "link"), nounCount(counts.Notes, "note"), nounCount(counts.Catalogs, "catalog"), nounCount(counts.Workpods, "workpod"), nounCount(counts.Rules, "rule"))
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading("Delete tag"), Body: []webcomponents.Part{
		{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage("Delete “"+record.Name+"”?", message).WithVariant(webcomponents.MessageWarning)},
		{Kind: webcomponents.KindForm, Component: asked},
	}})
}

// DocumentTags opens the tag picker for an owned link or note.
func (h *Tag) DocumentTags(ctx echo.Context) error { return h.documentTags(ctx, false) }

// SaveDocumentTags replaces the tag selection of an owned link or note.
func (h *Tag) SaveDocumentTags(ctx echo.Context) error { return h.documentTags(ctx, true) }

func (h *Tag) documentTags(ctx echo.Context, save bool) error {
	id, err := objectUUID(ctx, "item")
	if err != nil {
		return err
	}
	current, err := h.tags.ListTagsOfDocument(ctx.Request().Context(), contextx.User(ctx).ID, id)
	if err != nil {
		return tagError(err)
	}
	if save {
		ids, err := catalogIDs(ctx, "tag")
		if err != nil {
			return err
		}
		if err := h.tags.SetDocumentTags(ctx.Request().Context(), contextx.User(ctx).ID, id, ids); err != nil {
			return tagError(err)
		}
		return showResult(ctx, backOf(ctx), "Saved "+nounCount(len(ids), "tag")+" for this item")
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	picker := documentTagPicker(ctx, id, lib.tags, current, "document-tags")
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading("Add tags"), Body: []webcomponents.Part{{Kind: webcomponents.KindPicker, Component: picker}}})
}

func documentTagPicker(ctx echo.Context, id uuid.UUID, tags, current []*ent.Tag, name string) *webcomponents.Picker {
	checked := map[int]bool{}
	for _, record := range current {
		checked[record.ID] = true
	}
	picker := webcomponents.NewPicker(name, "Add tags", withBack(address(ctx, routenames.DocumentTagsSave, id), backOf(ctx)), "tag", contextx.CSRFToken(ctx))
	for _, record := range tags {
		picker.Add(record.UUID.String(), record.Name, string(record.Color), 0, checked[record.ID])
	}
	return picker
}
