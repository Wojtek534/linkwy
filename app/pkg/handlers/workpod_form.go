package handlers

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/form"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

type workpodForm struct {
	Name  string `form:"name" label:"Name" validate:"required,max=150"`
	Color string `form:"color" label:"Colour" validate:"required,oneof=gray lightgray darkgray black red green teal blue yellow orange purple pink brown"`
}

type headerForm struct {
	Title       string `form:"title" label:"Title" validate:"required,max=250"`
	Description string `form:"description" label:"Description" validate:"max=2000"`
}

// New renders the form for a workpod's name and colour.
func (h *Workpod) New(ctx echo.Context) error {
	return h.renderForm(ctx, nil, workpodForm{Color: string(domain.ColorGray)}, nil)
}

// Create validates and creates a workpod.
func (h *Workpod) Create(ctx echo.Context) error { return h.save(ctx, nil) }

// Edit renders an owned workpod's form.
func (h *Workpod) Edit(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.renderForm(ctx, record, workpodForm{Name: record.Name, Color: string(record.Color)}, nil)
}

// Update saves an owned workpod's name and colour.
func (h *Workpod) Update(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.save(ctx, record)
}

func (h *Workpod) save(ctx echo.Context, record *ent.Workpod) error {
	var values workpodForm
	submitted, err := form.Submit(ctx, &values)
	if err != nil {
		return domain.NewValidationError("The workpod form could not be read.")
	}
	if strings.TrimSpace(values.Name) == "" {
		submitted.SetError("name", "Give the workpod a name.")
	}
	if len(values.Name) > 150 {
		submitted.SetError("name", "Use at most 150 bytes for the name.")
	}
	if !submitted.Valid() {
		return h.renderForm(ctx, record, values, submitted.Errors())
	}
	params := domain.WorkpodParams{Name: values.Name, Color: domain.Color(values.Color)}
	if record == nil {
		record, err = h.workpods.CreateWorkpod(ctx.Request().Context(), contextx.User(ctx).ID, params)
	} else {
		record, err = h.workpods.UpdateWorkpod(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, params)
	}
	if err != nil {
		return workpodError(err)
	}
	return afterSave(ctx, address(ctx, routenames.Workpod, record.UUID), "Saved workpod “"+record.Name+"”")
}

func (h *Workpod) renderForm(ctx echo.Context, record *ent.Workpod, values workpodForm, failed map[string]string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	title, action, back := "New workpod", address(ctx, routenames.WorkpodCreate), address(ctx, routenames.Workpods)
	if record != nil {
		title, action, back = "Edit workpod", address(ctx, routenames.WorkpodUpdate, record.UUID), address(ctx, routenames.Workpod, record.UUID)
	}
	submit := "Save workpod"
	if record == nil {
		submit = "Create workpod"
	}
	asked, err := webcomponents.NewForm(carry(ctx, action), contextx.CSRFToken(ctx), submit).WithCancel("Cancel", returnTo(ctx, back)).From(struct {
		Name string `form:"name" label:"Name" validate:"required,max=150"`
	}{Name: values.Name}, failed, nil)
	if err != nil {
		return domain.NewInternalError(err)
	}
	addColorPicker(asked, values.Color, failed["color"])
	return h.shell.workForm(ctx, lib, webcomponents.NewHeading(title), asked, failed)
}

// NewHeader renders a new header's form in an owned workpod.
func (h *Workpod) NewHeader(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.renderHeader(ctx, record, nil, headerForm{}, nil)
}

func (h *Workpod) findHeader(ctx echo.Context, record *ent.Workpod) (*ent.Document, error) {
	id, err := uuid.Parse(ctx.Param("header"))
	if err != nil {
		return nil, domain.NewNotFoundError("header")
	}
	lines, err := h.workpods.ListLines(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID)
	if err != nil {
		return nil, workpodError(err)
	}
	for _, line := range lines {
		doc := line.Edges.Document
		if doc.UUID == id && doc.DocumentType == domain.DocumentTypeHeader {
			return doc, nil
		}
	}
	return nil, domain.NewNotFoundError("header")
}

// EditHeader renders a header only after verifying its workpod, owner and kind.
func (h *Workpod) EditHeader(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	header, err := h.findHeader(ctx, record)
	if err != nil {
		return err
	}
	return h.renderHeader(ctx, record, header, headerForm{Title: header.Title, Description: header.Description}, nil)
}

// CreateHeader saves a header and its line atomically.
func (h *Workpod) CreateHeader(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.saveHeader(ctx, record, nil)
}

// UpdateHeader saves only the header of the addressed workpod.
func (h *Workpod) UpdateHeader(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	header, err := h.findHeader(ctx, record)
	if err != nil {
		return err
	}
	return h.saveHeader(ctx, record, header)
}

func (h *Workpod) saveHeader(ctx echo.Context, record *ent.Workpod, header *ent.Document) error {
	var values headerForm
	submitted, err := form.Submit(ctx, &values)
	if err != nil {
		return domain.NewValidationError("The header form could not be read.")
	}
	if strings.TrimSpace(values.Title) == "" {
		submitted.SetError("title", "Give the header a title.")
	}
	if len(values.Title) > 250 {
		submitted.SetError("title", "Use at most 250 bytes for the title.")
	}
	if len(values.Description) > 2000 {
		submitted.SetError("description", "Use at most 2,000 bytes for the description.")
	}
	if !submitted.Valid() {
		return h.renderHeader(ctx, record, header, values, submitted.Errors())
	}
	params := domain.HeaderParams{Title: values.Title, Description: values.Description}
	if header == nil {
		_, err = h.workpods.AddHeader(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, params)
	} else {
		err = h.workpods.UpdateHeader(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, header.UUID, params)
	}
	if err != nil {
		return workpodError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Workpod, record.UUID))
}

func (h *Workpod) renderHeader(ctx echo.Context, record *ent.Workpod, header *ent.Document, values headerForm, failed map[string]string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	title, action := "Add header", address(ctx, routenames.WorkpodHeaderCreate, record.UUID)
	if header != nil {
		title, action = "Edit header", address(ctx, routenames.WorkpodHeaderUpdate, record.UUID, header.UUID)
	}
	asked, err := webcomponents.NewForm(action, contextx.CSRFToken(ctx), "Save header").WithCancel("Cancel", address(ctx, routenames.Workpod, record.UUID)).From(values, failed, nil)
	if err != nil {
		return domain.NewInternalError(err)
	}
	return h.shell.workForm(ctx, lib, webcomponents.NewHeading(title), asked, failed)
}

// Keep the full page for direct navigation and serve the same form to in-page openers.
func (s *shell) workForm(ctx echo.Context, lib *places, heading *webcomponents.Heading, asked *webcomponents.Form, failed map[string]string) error {
	if ctx.Request().Header.Get("X-Linkwy-Dialog") == "1" {
		dialog := webcomponents.NewTaskPane(heading.Title, asked, nil)
		return s.renderer.RenderPart(ctx, "dialog", dialog)
	}
	return s.renderStatus(ctx, lib, placeView{Heading: heading, Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: asked}}}, statusOf(failed))
}
