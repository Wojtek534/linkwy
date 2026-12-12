package handlers

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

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
	// Explicit row IDs may only come from one page. Larger sets use a server snapshot.
	bulkMax = domain.DocumentPageSize

	messageNoBulk = "That action on the selected rows could not be read"
)

// backOf returns where an action on a list leads back to: the address sent, where it is a path of this app —
// one slash, then no second slash or backslash, so that it names no other site — and All items otherwise.
func backOf(ctx echo.Context) string {
	return returnTo(ctx, address(ctx, routenames.Library))
}

func returnTo(ctx echo.Context, fallback string) string {
	back := ctx.FormValue(fieldBack)
	if !strings.HasPrefix(back, "/") || strings.HasPrefix(back, "//") || strings.ContainsAny(back, "\\\t\r\n") {
		return fallback
	}
	u, err := url.ParseRequestURI(back)
	if err != nil || u.Host != "" || strings.HasPrefix(u.Path, "//") || strings.Contains(u.Path, "\\") {
		return fallback
	}
	return back
}

func confirmed(ctx echo.Context) bool {
	return ctx.Request().Method == http.MethodPost && ctx.Request().PostFormValue(fieldConfirmed) == confirmedYes
}

func param(path, key, value string) string {
	u, err := url.Parse(path)
	if err != nil {
		return path
	}
	q := u.Query()
	if value == "" {
		q.Del(key)
	} else {
		q.Set(key, value)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// itemsOf reads the rows an action names: 400 for one that is no id, or for more than a page of them.
func (h *Library) itemsOf(ctx echo.Context) ([]uuid.UUID, error) {
	if key := ctx.FormValue("selection"); key != "" {
		return h.selections.lookup(key, contextx.User(ctx).ID, ctx.QueryParam(queryAction) == "undo")
	}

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

// Bulk shows a choice on GET and changes the selected rows only on POST.
func (h *Library) Bulk(ctx echo.Context) error {
	ids, err := h.itemsOf(ctx)
	if err != nil {
		return err
	}
	back := backOf(ctx)
	if len(ids) == 0 {
		return ctx.Redirect(http.StatusSeeOther, back)
	}
	if ctx.Request().Method == http.MethodGet {
		switch ctx.QueryParam(queryAction) {
		case bulkAddCatalog, bulkRemoveCatalog, bulkAddWorkpod, bulkAddTag, bulkRemoveTag:
		default:
			return domain.NewValidationError(messageNoBulk)
		}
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
		n, err := h.links.Refetch(ctx.Request().Context(), owner, ids)
		if err != nil {
			return domain.NewDatabaseError(err)
		}
		return showResult(ctx, back, "Requested a refresh for "+nounCount(n, "link"))
	case bulkDelete:
		batch, err := h.shell.trash.MoveDocuments(ctx.Request().Context(), owner, ids)
		if err != nil {
			return workpodError(err)
		}
		if len(batch) == 0 {
			return showResult(ctx, back, "No items moved")
		}
		undo := withBack(address(ctx, routenames.LibraryBulk)+"?action=undo", back)
		undo = param(undo, "selection", h.selections.keep(owner, batch, true))
		return redirectToast(ctx, back, webcomponents.NewToast(nounCount(len(batch), "item")+" moved to the Trash").WithAction("Undo", undo))
	case "undo":
		if err := h.shell.trash.RestoreDocuments(ctx.Request().Context(), owner, ids); err != nil {
			if errors.Is(err, domain.ErrLinkExists) {
				return domain.NewValidationError("A link already has this address. The selection remains in the Trash.")
			}
			return workpodError(err)
		}
		return showResult(ctx, back, "Restored "+nounCount(len(ids), "item"))
	default:
		return domain.NewValidationError(messageNoBulk)
	}
}

// bulkCatalog asks for a catalog once, carrying the selected rows through the form.
func (h *Library) bulkCatalog(ctx echo.Context, ids []uuid.UUID, back string) error {
	owner := contextx.User(ctx).ID
	selected := ctx.Request().PostFormValue("catalog")
	memberships := make(map[uuid.UUID]int)
	for _, doc := range ids {
		current, err := h.catalogs.ListCatalogsOfDocument(ctx.Request().Context(), owner, doc)
		if err != nil {
			return catalogError(err)
		}
		for _, entry := range current {
			memberships[entry.UUID]++
		}
	}
	if ctx.Request().Method == http.MethodPost && selected != "" {
		id, err := uuid.Parse(selected)
		if err != nil {
			return domain.NewNotFoundError("catalog")
		}
		target, err := h.catalogs.GetCatalogByUUID(ctx.Request().Context(), owner, id)
		if err != nil {
			return catalogError(err)
		}
		if ctx.QueryParam(queryAction) == bulkAddCatalog {
			err = h.catalogs.AddDocuments(ctx.Request().Context(), owner, id, ids)
		} else {
			err = h.catalogs.RemoveDocuments(ctx.Request().Context(), owner, id, ids)
		}
		if err != nil {
			return catalogError(err)
		}
		if ctx.QueryParam(queryAction) == bulkAddCatalog {
			return showResult(ctx, back, "Added "+nounCount(len(ids)-memberships[id], "item")+" to catalog “"+target.Name+"”")
		}
		return showResult(ctx, back, "Removed "+nounCount(memberships[id], "item")+" from catalog “"+target.Name+"”")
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
		if ctx.QueryParam(queryAction) == bulkRemoveCatalog && memberships[record.UUID] == 0 {
			continue
		}
		options = append(options, webcomponents.Option{Value: record.UUID.String(), Label: labels[record.ID]})
	}
	asked := webcomponents.NewForm(address(ctx, routenames.LibraryBulk)+"?action="+ctx.QueryParam(queryAction), contextx.CSRFToken(ctx), title).WithHidden(fieldBack, back).WithCancel("Cancel", back)
	carrySelection(ctx, asked, ids)
	asked.Add(webcomponents.KindSelect, webcomponents.NewSelect(webcomponents.NewField("catalog", "Catalog"), options...))
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading(heading), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: asked}}})
}

// bulkTag carries the selection to a tag choice, then changes all memberships atomically.
func (h *Library) bulkTag(ctx echo.Context, ids []uuid.UUID, back string) error {
	owner := contextx.User(ctx).ID
	selected := ctx.Request().PostFormValue("tag")
	memberships := make(map[uuid.UUID]int)
	for _, doc := range ids {
		current, err := h.tags.ListTagsOfDocument(ctx.Request().Context(), owner, doc)
		if err != nil {
			return tagError(err)
		}
		for _, entry := range current {
			memberships[entry.UUID]++
		}
	}
	if ctx.Request().Method == http.MethodPost && selected != "" {
		id, err := uuid.Parse(selected)
		if err != nil {
			return domain.NewNotFoundError("tag")
		}
		target, err := h.tags.GetTagByUUID(ctx.Request().Context(), owner, id)
		if err != nil {
			return tagError(err)
		}
		if err := h.tags.ChangeDocumentTags(ctx.Request().Context(), owner, ids, id, ctx.QueryParam(queryAction) == bulkAddTag); err != nil {
			return tagError(err)
		}
		if ctx.QueryParam(queryAction) == bulkAddTag {
			return showResult(ctx, back, "Added "+nounCount(len(ids)-memberships[id], "item")+" to tag “"+target.Name+"”")
		}
		return showResult(ctx, back, "Removed "+nounCount(memberships[id], "item")+" from tag “"+target.Name+"”")
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	count := nounCount(len(ids), "item")
	heading := "Add a tag to " + count
	title := "Add tags"
	if ctx.QueryParam(queryAction) == bulkRemoveTag {
		title = "Remove tag"
		heading = "Remove a tag from " + count
	}
	options := []webcomponents.Option{{Value: "", Label: "Choose a tag"}}
	for _, record := range lib.tags {
		if ctx.QueryParam(queryAction) == bulkRemoveTag && memberships[record.UUID] == 0 {
			continue
		}
		options = append(options, webcomponents.Option{Value: record.UUID.String(), Label: record.Name, Color: string(record.Color)})
	}
	asked := webcomponents.NewForm(address(ctx, routenames.LibraryBulk)+"?action="+ctx.QueryParam(queryAction), contextx.CSRFToken(ctx), title).WithHidden(fieldBack, back).WithCancel("Cancel", back)
	carrySelection(ctx, asked, ids)
	asked.Add(webcomponents.KindSelect, webcomponents.NewSelect(webcomponents.NewField("tag", "Tag"), options...))
	return h.shell.render(ctx, lib, placeView{Heading: webcomponents.NewHeading(heading), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: asked}}})
}

// Selection snapshots keep long lists out of query strings and prevent a later
// action from including records added since Select all was pressed.
type selection struct {
	owner   int
	ids     []uuid.UUID
	expires time.Time
	undo    bool
}

type selectionStore struct {
	mu      sync.Mutex
	entries map[string]selection
}

func (s *selectionStore) keep(owner int, ids []uuid.UUID, undo bool) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.entries == nil {
		s.entries = make(map[string]selection)
	}
	now := time.Now()
	var oldest string
	for key, entry := range s.entries {
		if now.After(entry.expires) {
			delete(s.entries, key)
			continue
		}
		if oldest == "" || entry.expires.Before(s.entries[oldest].expires) {
			oldest = key
		}
	}
	if len(s.entries) >= 128 {
		delete(s.entries, oldest)
	}
	key := uuid.NewString()
	s.entries[key] = selection{owner: owner, ids: ids, expires: now.Add(30 * time.Minute), undo: undo}
	return key
}

func (s *selectionStore) lookup(key string, owner int, undo bool) ([]uuid.UUID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.entries[key]
	if !ok || entry.owner != owner || entry.undo != undo || time.Now().After(entry.expires) {
		return nil, domain.NewValidationError("This selection has expired. Select the items again.")
	}
	return entry.ids, nil
}

func (h *Library) renderList(ctx echo.Context, lib *places, view placeView) error {
	if view.selection == nil {
		return h.shell.render(ctx, lib, view)
	}
	owner := contextx.User(ctx).ID
	ids, err := h.documents.MatchingIDs(ctx.Request().Context(), owner, *view.selection)
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	ctx.Response().Header().Set("Cache-Control", "no-store")
	return ctx.JSON(http.StatusOK, map[string]any{"selection": h.selections.keep(owner, ids, false), "count": len(ids)})
}

func carrySelection(ctx echo.Context, asked *webcomponents.Form, ids []uuid.UUID) {
	if key := ctx.FormValue("selection"); key != "" {
		asked.WithHidden("selection", key)
		return
	}
	for _, id := range ids {
		asked.WithHidden(fieldItem, id.String())
	}
}
