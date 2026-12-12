package handlers

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// DocumentWorkpods renders the owned document's workpod picker.
func (h *Workpod) DocumentWorkpods(ctx echo.Context) error { return h.documentWorkpods(ctx, false) }

// SaveDocumentWorkpods saves the document's active workpod memberships atomically.
func (h *Workpod) SaveDocumentWorkpods(ctx echo.Context) error { return h.documentWorkpods(ctx, true) }

func (h *Workpod) documentWorkpods(ctx echo.Context, save bool) error {
	id, err := objectUUID(ctx, "item")
	if err != nil {
		return err
	}
	current, err := h.workpods.ListWorkpodsOfDocument(ctx.Request().Context(), contextx.User(ctx).ID, id)
	if err != nil {
		return workpodError(err)
	}
	if save {
		ids, err := catalogIDs(ctx, "workpod")
		if err != nil {
			return err
		}
		if err := h.workpods.SetDocumentWorkpods(ctx.Request().Context(), contextx.User(ctx).ID, id, ids); err != nil {
			return workpodError(err)
		}
		return showResult(ctx, backOf(ctx), "Saved "+nounCount(len(ids), "workpod")+" for this item")
	}
	all, err := h.workpods.WorkpodChoices(ctx.Request().Context(), contextx.User(ctx).ID)
	if err != nil {
		return workpodError(err)
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	picker := documentWorkpodPicker(ctx, id, all, current, "document-workpods")
	return h.shell.assignmentPicker(ctx, lib, picker.WithFilter("Find a workpod", "No matching workpods."))
}

func (s *shell) assignmentPicker(ctx echo.Context, lib *places, picker *webcomponents.Picker) error {
	if ctx.Request().Header.Get("X-Linkwy-Dialog") == "1" {
		return s.renderer.RenderPart(ctx, "dialog", webcomponents.NewTaskPane(picker.Title, nil, picker))
	}
	return s.render(ctx, lib, placeView{Heading: webcomponents.NewHeading(picker.Title), Body: []webcomponents.Part{{Kind: webcomponents.KindPicker, Component: picker}}})
}

func documentWorkpodPicker(ctx echo.Context, id uuid.UUID, all, current []*ent.Workpod, pickerID string) *webcomponents.Picker {
	checked := map[int]bool{}
	for _, record := range current {
		checked[record.ID] = true
	}
	picker := webcomponents.NewPicker(pickerID, "Add to workpod", withBack(address(ctx, routenames.DocumentWorkpodsSave, id), backOf(ctx)), "workpod", contextx.CSRFToken(ctx))
	for _, record := range all {
		picker.Add(record.UUID.String(), record.Name, string(record.Color), 0, checked[record.ID])
	}
	return picker
}

func addWorkpodRelation(ctx echo.Context, repo adapter.WorkpodRepository, pane *webcomponents.Pane, id uuid.UUID) error {
	current, err := repo.ListWorkpodsOfDocument(ctx.Request().Context(), contextx.User(ctx).ID, id)
	if err != nil {
		return workpodError(err)
	}
	all, err := repo.WorkpodChoices(ctx.Request().Context(), contextx.User(ctx).ID)
	if err != nil {
		return workpodError(err)
	}
	var chips []webcomponents.PaneChip
	for _, record := range current {
		chips = append(chips, webcomponents.PaneChip{Label: record.Name, Href: address(ctx, routenames.Workpod, record.UUID), Color: string(record.Color)})
	}
	pane.AddRelation("Workpods", chips, documentWorkpodPicker(ctx, id, all, current, "pane-workpods"))
	return nil
}

func (h *Library) bulkWorkpod(ctx echo.Context, ids []uuid.UUID, back string) error {
	owner := contextx.User(ctx).ID
	all, err := h.workpods.WorkpodChoices(ctx.Request().Context(), owner)
	if err != nil {
		return workpodError(err)
	}
	selected := ctx.Request().PostFormValue("workpod")
	memberships := make(map[uuid.UUID]int)
	for _, doc := range ids {
		current, err := h.workpods.ListWorkpodsOfDocument(ctx.Request().Context(), owner, doc)
		if err != nil {
			return workpodError(err)
		}
		for _, entry := range current {
			memberships[entry.UUID]++
		}
	}
	if ctx.Request().Method == http.MethodPost && selected != "" {
		id, err := uuid.Parse(selected)
		if err != nil {
			return domain.NewNotFoundError("workpod")
		}
		if err := h.workpods.AddDocuments(ctx.Request().Context(), owner, id, ids); err != nil {
			return workpodError(err)
		}
		for _, pod := range all {
			if pod.UUID == id {
				return showResult(ctx, back, "Added "+nounCount(len(ids)-memberships[id], "item")+" to workpod “"+pod.Name+"”")
			}
		}
		return showResult(ctx, back, "Added "+nounCount(len(ids)-memberships[id], "item")+" to the workpod")
	}

	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	options := []webcomponents.Option{{Value: "", Label: "Choose a workpod"}}
	for _, record := range all {
		options = append(options, webcomponents.Option{Value: record.UUID.String(), Label: record.Name, Color: string(record.Color)})
	}
	asked := webcomponents.NewForm(address(ctx, routenames.LibraryBulk)+"?action="+bulkAddWorkpod, contextx.CSRFToken(ctx), "Add to workpod").WithHidden(fieldBack, back).WithCancel("Cancel", back)
	carrySelection(ctx, asked, ids)
	asked.Add(webcomponents.KindSelect, webcomponents.NewSelect(webcomponents.NewField("workpod", "Workpod"), options...))
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading("Add " + nounCount(len(ids), "item") + " to a workpod"), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: asked}}})
}
