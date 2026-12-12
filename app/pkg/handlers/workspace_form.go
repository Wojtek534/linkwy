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

// New renders the workspace creation form.
func (h *Workspace) New(ctx echo.Context) error {
	return h.renderForm(ctx, nil, workpodForm{Color: string(domain.ColorGray)}, nil)
}

// Create validates and creates a workspace.
func (h *Workspace) Create(ctx echo.Context) error { return h.save(ctx, nil) }

// Edit renders an owned workspace's form and sidebar ordering control.
func (h *Workspace) Edit(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.renderForm(ctx, record, workpodForm{Name: record.Name, Color: string(record.Color)}, nil)
}

// Update saves an owned workspace's name and colour.
func (h *Workspace) Update(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.save(ctx, record)
}

func (h *Workspace) save(ctx echo.Context, record *ent.Workspace) error {
	var values workpodForm
	submitted, err := form.Submit(ctx, &values)
	if err != nil {
		return domain.NewValidationError("The workspace form could not be read.")
	}
	if strings.TrimSpace(values.Name) == "" {
		submitted.SetError("name", "Give the workspace a name.")
	}
	if len(values.Name) > 150 {
		submitted.SetError("name", "Use at most 150 bytes for the name.")
	}
	if !submitted.Valid() {
		return h.renderForm(ctx, record, values, submitted.Errors())
	}
	params := domain.WorkspaceParams{Name: values.Name, Color: domain.Color(values.Color)}
	if record == nil {
		record, err = h.workspaces.CreateWorkspace(ctx.Request().Context(), contextx.User(ctx).ID, params)
	} else {
		record, err = h.workspaces.UpdateWorkspace(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, params)
	}
	if err != nil {
		return workpodError(err)
	}
	return afterSave(ctx, address(ctx, routenames.Workspace, record.UUID), "Saved workspace “"+record.Name+"”")
}

func (h *Workspace) renderForm(ctx echo.Context, record *ent.Workspace, values workpodForm, failed map[string]string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	title, action, back := "New workspace", address(ctx, routenames.WorkspaceCreate), address(ctx, routenames.Workpods)
	if record != nil {
		title, action, back = "Edit workspace", address(ctx, routenames.WorkspaceUpdate, record.UUID), address(ctx, routenames.Workspace, record.UUID)
	}
	asked, err := webcomponents.NewForm(carry(ctx, action), contextx.CSRFToken(ctx), "Save workspace").WithCancel("Cancel", returnTo(ctx, back)).From(struct {
		Name string `form:"name" label:"Name" validate:"required,max=150"`
	}{Name: values.Name}, failed, nil)
	if err != nil {
		return domain.NewInternalError(err)
	}
	addColorPicker(asked, values.Color, failed["color"])
	view := placeView{Heading: webcomponents.NewHeading(title), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: asked}}}
	order := webcomponents.NewSortable("workspace-order", "Sidebar workspace order", address(ctx, routenames.WorkspaceOrder), contextx.CSRFToken(ctx))
	for _, board := range lib.workspaces {
		order.Add(webcomponents.SortableItem{ID: board.UUID.String(), Label: named(board.Name, untitledWorkspace), Icon: iconWorkspace, Color: string(board.Color)})
	}
	view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindFold, Component: webcomponents.NewFold("workspace-order-fold", "Change workspace order").Add(webcomponents.KindSortable, order)})
	return h.shell.renderStatus(ctx, lib, view, statusOf(failed))
}

type cardForm struct {
	Size  string `form:"size" label:"Width" kind:"select" validate:"required,oneof=1_4 1_3 1_2 2_3 3_4 full"`
	Limit string `form:"limit" label:"Lines shown" kind:"select" validate:"required,oneof=1 2 3 4 5 6 7 8 9 10 15 20 25 unlimited"`
	Color string `form:"color" label:"Colour" validate:"required,oneof=gray lightgray darkgray black red green teal blue yellow orange purple pink brown"`
}

// UpdateCard asks for a card's settings first, then validates and saves the submitted values.
func (h *Workspace) UpdateCard(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(ctx.Param("workpod"))
	if err != nil {
		return domain.NewNotFoundError("workpod")
	}
	cards, err := h.workspaces.ListCards(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID)
	if err != nil {
		return workpodError(err)
	}
	var card *ent.WorkpodToWorkspace
	for _, item := range cards {
		if item.Edges.Workpod.UUID == id {
			card = item
		}
	}
	if card == nil {
		return domain.NewNotFoundError("card")
	}
	values := cardForm{Size: string(card.WorkpodSize), Limit: string(card.DocumentLimit), Color: string(card.Color)}
	var failed map[string]string
	if ctx.FormValue("size") != "" || ctx.FormValue("limit") != "" || ctx.FormValue("color") != "" {
		submission, err := form.Submit(ctx, &values)
		if err != nil {
			return domain.NewValidationError("The card form could not be read.")
		}
		if submission.Valid() {
			if err := h.workspaces.UpdateCard(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, id, domain.CardParams{Size: domain.WorkpodSize(values.Size), Limit: domain.WorkpodDocumentLimit(values.Limit), Color: domain.Color(values.Color)}); err != nil {
				return workpodError(err)
			}
			return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Workspace, record.UUID))
		}
		failed = submission.Errors()
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	widths := []webcomponents.Option{{Value: "1_4", Label: "Quarter"}, {Value: "1_3", Label: "Third"}, {Value: "1_2", Label: "Half"}, {Value: "2_3", Label: "Two thirds"}, {Value: "3_4", Label: "Three quarters"}, {Value: "full", Label: "Full"}}
	var limits []webcomponents.Option
	for _, limit := range domain.WorkpodDocumentLimits {
		limits = append(limits, webcomponents.Option{Value: string(limit), Label: string(limit)})
	}
	fields := struct {
		Size  string `form:"size" label:"Width" kind:"select"`
		Limit string `form:"limit" label:"Lines shown" kind:"select"`
	}{Size: values.Size, Limit: values.Limit}
	asked, err := webcomponents.NewForm(address(ctx, routenames.WorkspaceCardUpdate, record.UUID, id), contextx.CSRFToken(ctx), "Save card").WithCancel("Cancel", address(ctx, routenames.Workspace, record.UUID)).From(fields, failed, map[string][]webcomponents.Option{"size": widths, "limit": limits})
	if err != nil {
		return domain.NewInternalError(err)
	}
	addColorPicker(asked, values.Color, failed["color"])
	return h.shell.renderStatus(ctx, lib, placeView{Heading: webcomponents.NewHeading("Card settings"), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: asked}}}, statusOf(failed))
}

type workspaceWorkpodForm struct {
	Name string `form:"name" label:"New workpod name" validate:"required,max=150"`
}

func (h *Workspace) createCard(ctx echo.Context, record *ent.Workspace) error {
	var values workspaceWorkpodForm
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
		lib, err := h.shell.load(ctx)
		if err != nil {
			return err
		}
		asked, err := webcomponents.NewForm(address(ctx, routenames.WorkspaceCardAdd, record.UUID)+"?create=1", contextx.CSRFToken(ctx), "Create workpod").WithCancel("Cancel", address(ctx, routenames.Workspace, record.UUID)).From(values, submitted.Errors(), nil)
		if err != nil {
			return domain.NewInternalError(err)
		}
		return h.shell.renderStatus(ctx, lib, placeView{Heading: webcomponents.NewHeading("New workpod on " + named(record.Name, untitledWorkspace)), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: asked}}}, http.StatusUnprocessableEntity)
	}
	if err := h.workspaces.CreateWorkpodCard(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, domain.WorkpodParams{Name: values.Name, Color: record.Color}); err != nil {
		return workpodError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Workspace, record.UUID))
}
