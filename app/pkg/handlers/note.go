package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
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

const noteStaleMessage = "Another tab saved this note. Copy your changes, then reload this page before saving again."

// Note serves note creation, reading, versioned saves, panes and deletion.
type Note struct {
	shell     *shell
	documents adapter.DocumentRepository
	catalogs  adapter.CatalogRepository
	workpods  adapter.WorkpodRepository
	tags      adapter.TagRepository
}

func init() { Register(new(Note)) }

// Init takes the document store, memberships and page shell.
func (h *Note) Init(c *services.Container) error {
	h.shell = newShell(c)
	h.documents = c.Repository.DocumentRepository
	h.catalogs = c.Repository.CatalogRepository
	h.workpods = c.Repository.WorkpodRepository
	h.tags = c.Repository.TagRepository
	return nil
}

// Routes returns the note routes, each requiring a user.
func (h *Note) Routes() []Route {
	one := "/note/:" + paramUUID
	return []Route{
		{Method: http.MethodGet, Path: "/note/new", Name: routenames.NoteNew, Guard: GuardUser, Handler: h.New},
		{Method: http.MethodPost, Path: "/note", Name: routenames.NoteCreate, Guard: GuardUser, Handler: h.Create},
		{Method: http.MethodGet, Path: one, Name: routenames.Note, Guard: GuardUser, Handler: h.Page},
		{Method: http.MethodPost, Path: one + "/save", Name: routenames.NoteSave, Guard: GuardUser, Handler: h.Save},
		{Method: http.MethodPost, Path: one + "/preview", Name: routenames.NotePreview, Guard: GuardUser, Handler: h.Preview},
		{Method: http.MethodGet, Path: one + "/pane", Name: routenames.NotePane, Guard: GuardUser, Handler: h.Pane},
		{Method: http.MethodPost, Path: one + "/delete", Name: routenames.NoteDelete, Guard: GuardUser, Handler: h.Delete},
	}
}

type noteTitleForm struct {
	Title string `form:"title" label:"Title" validate:"max=250"`
}
type noteNewForm struct {
	Title   string `form:"title" label:"Title" validate:"max=250"`
	Content string `form:"content" label:"Markdown" kind:"textarea" validate:"max=50000"`
}
type noteSaveForm struct {
	Title   string `form:"title" label:"Title" validate:"max=250"`
	Version int    `form:"version" label:"Version" validate:"required,min=1"`
}

func noteLimits(title, content string, failed map[string]string) {
	if len(title) > 250 && failed["title"] == "" {
		failed["title"] = "Title is too long. Use fewer characters."
	}
	if len(content) > 50000 {
		failed["content"] = "The note can hold at most 50,000 bytes of Markdown. Shorten it before saving."
	}
}

// New renders the form that creates a note, without changing any data on GET.
func (h *Note) New(ctx echo.Context) error { return h.renderNew(ctx, noteNewForm{}, nil) }

// Create saves a note and opens its editor. Markdown whitespace is kept exactly as submitted.
func (h *Note) Create(ctx echo.Context) error {
	var title noteTitleForm
	submitted, err := form.Submit(ctx, &title)
	if err != nil {
		return domain.NewValidationError("The note could not be read.")
	}
	values := noteNewForm{Title: title.Title, Content: strings.ReplaceAll(strings.ReplaceAll(ctx.FormValue("content"), "\r\n", "\n"), "\r", "\n")}
	failed := submitted.Errors()
	noteLimits(values.Title, values.Content, failed)
	if len(failed) > 0 {
		return h.renderNew(ctx, values, failed)
	}
	record, err := h.documents.CreateNote(ctx.Request().Context(), contextx.User(ctx).ID, domain.NoteParams{Title: values.Title, Content: values.Content})
	if err != nil {
		return tagError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Note, record.UUID)+"?view=edit")
}

func (h *Note) renderNew(ctx echo.Context, values noteNewForm, failed map[string]string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	asked, err := webcomponents.NewForm(address(ctx, routenames.NoteCreate), contextx.CSRFToken(ctx), "Create note").WithCancel("Cancel", address(ctx, routenames.Library)).From(values, failed, nil)
	if err != nil {
		return domain.NewInternalError(err)
	}
	return h.shell.renderStatus(ctx, lib, placeView{Heading: webcomponents.NewHeading("New note"), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: asked}}}, statusOf(failed))
}

func (h *Note) find(ctx echo.Context) (*ent.Document, error) {
	id, err := objectUUID(ctx, "note")
	if err != nil {
		return nil, err
	}
	record, err := h.documents.GetDocumentByUUID(ctx.Request().Context(), contextx.User(ctx).ID, id, domain.DocumentTypeNote)
	if err != nil {
		return nil, tagError(err)
	}
	return record, nil
}

// Page renders the reading view or its editor, both using the existing Note component.
func (h *Note) Page(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	switch ctx.QueryParam("view") {
	case "", "edit":
	default:
		return domain.NewValidationError("This note has no such view.")
	}
	return h.render(ctx, record, ctx.QueryParam("view") == "edit", nil, http.StatusOK)
}

func (h *Note) render(ctx echo.Context, record *ent.Document, editing bool, failed map[string]string, status int) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	title := named(record.Title, webcomponents.NoteUntitled)
	page := address(ctx, routenames.Note, record.UUID)
	trail := webcomponents.NewTrail().Add(filterAll.title, address(ctx, routenames.Library)).Add(title, page)
	note := webcomponents.NewNote("note", record.Title).WithTrail(trail)
	menu := webcomponents.NewMenu(contextx.CSRFToken(ctx)).AddLink("Add to catalog", address(ctx, routenames.DocumentCatalogs, record.UUID), iconCatalog).AddLink("Add tags", address(ctx, routenames.DocumentTags, record.UUID), iconTag)
	addPinMenu(ctx, menu, domain.PinTypeNote, record.UUID)
	menu.AddSeparator().AddDanger("Delete note", address(ctx, routenames.NoteDelete, record.UUID), "trash")
	note.WithActions(webcomponents.NewDropdown(webcomponents.NewButton("More actions").AsSquare("ellipsis-horizontal"), menu))
	if editing {
		menu.EditorModes = true
		note.Preview = address(ctx, routenames.NotePreview, record.UUID)
		note.AsEditing(webcomponents.NewEditor("note-editor", "content", "The note's Markdown", record.Content, strconv.Itoa(record.Version))).WithToggle(page).WithSave(address(ctx, routenames.NoteSave, record.UUID), contextx.CSRFToken(ctx)).WithErrors(failed["title"], failed["content"])
	} else {
		rendered, err := services.RenderMarkdown(record.Content)
		if err != nil {
			return domain.NewInternalError(err)
		}
		var headings []webcomponents.NoteHeading
		for _, heading := range rendered.Headings {
			headings = append(headings, webcomponents.NoteHeading{ID: heading.ID, Label: heading.Label})
		}
		note.WithText(webcomponents.NewMarkdown(rendered.HTML), headings...).WithToggle(page + "?view=edit").WithMeta(fmt.Sprintf("Created %s · Edited %s · %d min read", record.CreatedAt.Format(dateLayout), record.UpdatedAt.Format(dateLayout), rendered.Minutes))
	}
	catalogs, err := h.catalogs.ListCatalogsOfDocument(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID)
	if err != nil {
		return tagError(err)
	}
	for _, catalog := range catalogs {
		note.AddChip(webcomponents.NoteChip{Label: catalog.Name, Href: address(ctx, routenames.LibraryCatalog, catalog.UUID), Color: string(catalog.Color)})
	}
	tags, err := h.tags.ListTagsOfDocument(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID)
	if err != nil {
		return tagError(err)
	}
	for _, tag := range tags {
		note.AddChip(webcomponents.NoteChip{Label: tag.Name, Href: address(ctx, routenames.LibraryTag, tag.UUID), Color: string(tag.Color)})
	}
	return h.shell.renderStatus(ctx, lib, placeView{Heading: webcomponents.NewHeading(title).WithIcon(iconNote, ""), Note: note, Pane: editing}, status)
}

// Save performs an atomic version check. Script requests get JSON; a plain form returns to reading.
func (h *Note) Save(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	var values noteSaveForm
	submitted, err := form.Submit(ctx, &values)
	if err != nil {
		return domain.NewValidationError("The save could not be read.")
	}
	content := strings.ReplaceAll(strings.ReplaceAll(ctx.FormValue("content"), "\r\n", "\n"), "\r", "\n")
	failed := submitted.Errors()
	noteLimits(values.Title, content, failed)
	if failed["version"] != "" {
		failed["content"] = "Reload this note before saving."
		delete(failed, "version")
	}
	status := http.StatusUnprocessableEntity
	if len(failed) == 0 {
		saved, err := h.documents.SaveNote(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, values.Version, values.Title, content)
		switch {
		case errors.Is(err, domain.ErrNoteStale):
			failed["content"] = noteStaleMessage
			status = http.StatusConflict
		case err != nil:
			return tagError(err)
		default:
			if wantsNoteJSON(ctx) {
				return ctx.JSON(http.StatusOK, map[string]any{"version": saved.Version, "title": named(saved.Title, webcomponents.NoteUntitled)})
			}
			return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Note, record.UUID))
		}
	}
	if wantsNoteJSON(ctx) {
		return ctx.JSON(status, map[string]any{"errors": failed})
	}
	record.Title, record.Content, record.Version = values.Title, content, values.Version
	return h.render(ctx, record, true, failed, status)
}

func wantsNoteJSON(ctx echo.Context) bool {
	return strings.Contains(ctx.Request().Header.Get("Accept"), "application/json")
}

// Preview renders the caller's unsaved text through the reading sanitizer, without storing it.
func (h *Note) Preview(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	var title noteTitleForm
	submitted, err := form.Submit(ctx, &title)
	if err != nil {
		return domain.NewValidationError("The preview could not be read.")
	}
	content := ctx.FormValue("content")
	failed := submitted.Errors()
	noteLimits(title.Title, content, failed)
	if len(failed) > 0 {
		return domain.NewValidationError("The preview needs a title under 250 bytes and Markdown under 50,000 bytes.")
	}
	rendered, err := services.RenderMarkdown(content)
	if err != nil {
		return domain.NewInternalError(err)
	}
	paneAddress := address(ctx, routenames.NotePane, record.UUID)
	pane := webcomponents.NewPane(paneID+"-item", "Note", named(title.Title, webcomponents.NoteUntitled), address(ctx, routenames.Note, record.UUID), contextx.CSRFToken(ctx)).WithTabs("read", paneAddress, paneReadAddress(paneAddress)).WithRead(webcomponents.NewMarkdown(rendered.HTML))
	if err := h.shell.renderer.RenderPart(ctx, webcomponents.KindPane, pane); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}

// Pane returns the note's facts and existing catalog and tag pickers as a part.
func (h *Note) Pane(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	paneAddress := withBack(address(ctx, routenames.NotePane, record.UUID), backOf(ctx))
	if paneTab(ctx.QueryParam("tab")) == "read" {
		rendered, err := services.RenderMarkdown(record.Content)
		if err != nil {
			return domain.NewInternalError(err)
		}
		pane := webcomponents.NewPane(paneID+"-item", "Note", named(record.Title, webcomponents.NoteUntitled), address(ctx, routenames.Note, record.UUID), contextx.CSRFToken(ctx)).WithTabs("read", paneAddress, paneReadAddress(paneAddress)).WithRead(webcomponents.NewMarkdown(rendered.HTML))
		if err := h.shell.renderer.RenderPart(ctx, webcomponents.KindPane, pane); err != nil {
			return domain.NewInternalError(err)
		}
		return nil
	}

	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	csrf := contextx.CSRFToken(ctx)
	pane := webcomponents.NewPane(paneID+"-item", "Note", named(record.Title, webcomponents.NoteUntitled), address(ctx, routenames.Note, record.UUID), csrf).WithEdit(address(ctx, routenames.Note, record.UUID)+"?view=edit").WithDelete("Delete note", address(ctx, routenames.NoteDelete, record.UUID)).AddFact("Created", record.CreatedAt.Format(dateLayout)).AddFact("Edited", record.UpdatedAt.Format(dateLayout))
	pane.WithTabs("details", paneAddress, paneReadAddress(paneAddress))
	catalogs, err := h.catalogs.ListCatalogsOfDocument(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID)
	if err != nil {
		return tagError(err)
	}
	var chips []webcomponents.PaneChip
	checked := map[int]bool{}
	for _, catalog := range catalogs {
		checked[catalog.ID] = true
		chips = append(chips, webcomponents.PaneChip{Label: catalog.Name, Href: address(ctx, routenames.LibraryCatalog, catalog.UUID), Color: string(catalog.Color)})
	}
	picker := webcomponents.NewPicker("note-pane-catalogs", "Add to catalog", withBack(address(ctx, routenames.DocumentCatalogsSave, record.UUID), backOf(ctx)), "catalog", csrf)
	labels := catalogLabels(lib.catalogs)
	for _, catalog := range lib.catalogs {
		picker.Add(catalog.UUID.String(), labels[catalog.ID], string(catalog.Color), 0, checked[catalog.ID])
	}
	if err := h.shell.addPanePin(ctx, pane, domain.PinTypeNote, record.UUID); err != nil {
		return err
	}
	pane.AddRelation("Catalogs", chips, webcomponents.NewPickerDropdown(webcomponents.NewButton("Add to…"), picker))
	if err := addWorkpodRelation(ctx, h.workpods, pane, record.UUID); err != nil {
		return err
	}
	tags, err := h.tags.ListTagsOfDocument(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID)
	if err != nil {
		return tagError(err)
	}
	chips = nil
	for _, tag := range tags {
		chips = append(chips, webcomponents.PaneChip{Label: tag.Name, Href: address(ctx, routenames.LibraryTag, tag.UUID), Color: string(tag.Color)})
	}
	pane.AddRelation("Tags", chips, webcomponents.NewPickerDropdown(webcomponents.NewButton("Add to…"), documentTagPicker(ctx, record.UUID, lib.tags, tags, "note-pane-tags")))
	if err := h.shell.renderer.RenderPart(ctx, webcomponents.KindPane, pane); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}

// Delete confirms the named note, then moves it to the Trash without deleting its memberships.
func (h *Note) Delete(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	if ctx.FormValue(fieldConfirmed) == confirmedYes {
		if _, err := h.documents.MarkDeleted(ctx.Request().Context(), contextx.User(ctx).ID, []uuid.UUID{record.UUID}); err != nil {
			return tagError(err)
		}
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Library)+"?deleted="+string(domain.TrashKindNote)+"."+record.UUID.String())
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	asked := webcomponents.NewForm(address(ctx, routenames.NoteDelete, record.UUID), contextx.CSRFToken(ctx), "Delete note").WithHidden(fieldConfirmed, confirmedYes).AsDanger().WithCancel("Keep it", address(ctx, routenames.Note, record.UUID))
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading("Delete note"), Body: []webcomponents.Part{{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage("Delete “"+named(record.Title, webcomponents.NoteUntitled)+"”?", "The note leaves every list, catalog and tag it stands in.").WithVariant(webcomponents.MessageWarning)}, {Kind: webcomponents.KindForm, Component: asked}}})
}
