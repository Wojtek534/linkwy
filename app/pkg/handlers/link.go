package handlers

import (
	"errors"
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

const (
	fieldAddress   = "address"
	fieldConfirmed = "confirmed"
	confirmedYes   = "1"

	// waitSeconds is how long a waiting link's page lets its fetch run before it looks again.
	waitSeconds = 3

	titleNewLink  = "New link"
	messageNoLink = "That link could not be read"
)

// linkNewForm is what saving a link asks: its address, and nothing else — the rest is fetched.
type linkNewForm struct {
	Address string `form:"address" label:"Address" kind:"url" validate:"required,max=2000" help:"The page the link opens. Its title, its description and its site's icon are fetched for you." placeholder:"https://example.com" autocomplete:"url"`
}

// linkEditForm is what its user may write of a link, in place of what its page said.
type linkEditForm struct {
	Title       string `form:"title" label:"Title" validate:"max=250" help:"Left empty, the link is named by its address."`
	Description string `form:"description" label:"Description" kind:"textarea" validate:"max=2000"`
}

// Link serves what is done with one link: the page it is saved on, its own page, its pane, its edit, and the
// actions on it. Every route that names a link finds it for the request's user alone.
type Link struct {
	shell     *shell
	documents adapter.DocumentRepository
	links     *services.Links
	catalogs  adapter.CatalogRepository
	workpods  adapter.WorkpodRepository
	tags      adapter.TagRepository
}

func init() {
	Register(new(Link))
}

// Init takes what the handler needs from the container.
func (h *Link) Init(c *services.Container) error {
	h.shell = newShell(c)
	h.documents = c.Repository.DocumentRepository
	h.links = c.Links
	h.catalogs = c.Repository.CatalogRepository
	h.workpods = c.Repository.WorkpodRepository
	h.tags = c.Repository.TagRepository
	return nil
}

// Routes returns the handler's rows of the route table.
func (h *Link) Routes() []Route {
	one := "/link/:" + paramUUID
	return []Route{
		{Method: http.MethodGet, Path: "/link/new", Name: routenames.LinkNew, Guard: GuardUser, Handler: h.New},
		{Method: http.MethodPost, Path: "/link", Name: routenames.LinkCreate, Guard: GuardUser, Handler: h.Create},
		{Method: http.MethodGet, Path: one, Name: routenames.Link, Guard: GuardUser, Handler: h.Page},
		{Method: http.MethodGet, Path: one + "/pane", Name: routenames.LinkPane, Guard: GuardUser, Handler: h.Pane},
		{Method: http.MethodGet, Path: one + "/edit", Name: routenames.LinkEdit, Guard: GuardUser, Handler: h.Edit},
		{Method: http.MethodPost, Path: one, Name: routenames.LinkUpdate, Guard: GuardUser, Handler: h.Update},
		{Method: http.MethodPost, Path: one + "/refetch", Name: routenames.LinkRefetch, Guard: GuardUser, Handler: h.Refetch},
		{Method: http.MethodPost, Path: one + "/used", Name: routenames.LinkUsed, Guard: GuardUser, Handler: h.Used},
		{Method: http.MethodPost, Path: one + "/delete", Name: routenames.LinkDelete, Guard: GuardUser, Handler: h.Delete},
	}
}

// New renders the page a link is saved on.
func (h *Link) New(ctx echo.Context) error {
	return h.renderNew(ctx, linkNewForm{}, nil)
}

// Create saves a link from the address sent and leads to its page, where its title shows once it is fetched.
// An address that is none, is already saved or is reported as harmful comes back with that said beside it.
func (h *Link) Create(ctx echo.Context) error {
	var sent linkNewForm
	submission, err := form.Submit(ctx, &sent)
	if err != nil {
		return domain.NewValidationError(messageNoLink)
	}
	if !submission.Valid() {
		return h.renderNew(ctx, sent, submission.Errors())
	}
	id, err := h.links.Save(ctx.Request().Context(), contextx.User(ctx).ID, sent.Address, domain.DocumentSourceDefault)
	switch {
	case errors.Is(err, domain.ErrAddressInvalid):
		submission.SetError(fieldAddress, "Enter a web address, as https://example.com.")
	case errors.Is(err, domain.ErrLinkExists):
		submission.SetError(fieldAddress, "This address is already saved.")
	case errors.Is(err, services.ErrLinkBlocked):
		submission.SetError(fieldAddress, "Safe Browsing reports this address as harmful, so it was not saved.")
	case err != nil:
		return domain.NewDatabaseError(err)
	default:
		return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Link, id))
	}
	return h.renderNew(ctx, sent, submission.Errors())
}

// renderNew prints the page a link is saved on, with what was typed and what was wrong with it.
func (h *Link) renderNew(ctx echo.Context, values linkNewForm, failed map[string]string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	asked, err := webcomponents.NewForm(address(ctx, routenames.LinkCreate), contextx.CSRFToken(ctx), "Save link").
		WithCancel("Cancel", address(ctx, routenames.Library)).
		From(values, failed, nil)
	if err != nil {
		return domain.NewInternalError(err)
	}
	view := placeView{Heading: webcomponents.NewHeading(titleNewLink), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: asked}}}
	return h.shell.renderStatus(ctx, lib, view, statusOf(failed))
}

// statusOf returns the status a form's page is sent with: unprocessable where something in it was wrong.
func statusOf(failed map[string]string) int {
	if len(failed) > 0 {
		return http.StatusUnprocessableEntity
	}
	return http.StatusOK
}

// find returns the link the request's address names, for the request's user: 404 where the user has none.
func (h *Link) find(ctx echo.Context) (*ent.Document, error) {
	id, err := objectUUID(ctx, string(domain.DocumentTypeLink))
	if err != nil {
		return nil, err
	}
	record, err := h.documents.GetDocumentByUUID(ctx.Request().Context(), contextx.User(ctx).ID, id, domain.DocumentTypeLink)
	if ent.IsNotFound(err) {
		return nil, domain.NewNotFoundError(string(domain.DocumentTypeLink))
	}
	if err != nil {
		return nil, domain.NewDatabaseError(err)
	}
	return record, nil
}

// heading returns the head of a page about a link, under the trail that ends on the link.
func (h *Link) heading(ctx echo.Context, record *ent.Document, title string) *webcomponents.Heading {
	name := named(record.Title, record.URL)
	trail := webcomponents.NewTrail().Add(filterAll.title, address(ctx, routenames.Library)).Add(name, address(ctx, routenames.Link, record.UUID))
	if title != name {
		trail.Add(title, ctx.Request().URL.Path)
	}
	return webcomponents.NewHeading(title).WithIcon(iconLink, "").WithTrail(trail)
}

// Page renders one link's own page: what was fetched of it or written for it, and what is done with it.
func (h *Link) Page(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	csrf := contextx.CSRFToken(ctx)
	page := address(ctx, routenames.Link, record.UUID)
	current := paneTab(ctx.QueryParam("view"))
	if current == "read" {
		pane, err := h.readPane(ctx, record, page, true)
		if err != nil {
			return err
		}
		if ctx.QueryParam("part") == "read" {
			return h.shell.renderer.RenderPart(ctx, webcomponents.KindPane, pane)
		}
		return h.shell.render(ctx, lib, placeView{Heading: h.heading(ctx, record, named(record.Title, record.URL)), Body: []webcomponents.Part{{Kind: webcomponents.KindPane, Component: pane}}})
	}
	heading := h.heading(ctx, record, named(record.Title, record.URL))
	if err := h.shell.addPagePin(ctx, heading, domain.PinTypeLink, record.UUID); err != nil {
		return err
	}
	heading.AddAction(webcomponents.KindLink, webcomponents.NewLink("Add to catalog", address(ctx, routenames.DocumentCatalogs, record.UUID)).AsButton())
	heading.AddAction(webcomponents.KindLink, webcomponents.NewLink(actionEdit, address(ctx, routenames.LinkEdit, record.UUID)).AsButton())
	heading.AddAction(webcomponents.KindDropdown, webcomponents.NewDropdown(webcomponents.NewButton("More actions").AsSquare("ellipsis-horizontal"),
		webcomponents.NewMenu(csrf).
			AddLink("Add tags", address(ctx, routenames.DocumentTags, record.UUID), iconTag).
			AddAction(actionRefetch, address(ctx, routenames.LinkRefetch, record.UUID), "refresh").
			AddSeparator().
			AddDanger(actionDelete, address(ctx, routenames.LinkDelete, record.UUID), "trash")).WithAlignEnd())
	opens := webcomponents.NewLink(record.URL, record.URL).AsExternal().WithUsed(address(ctx, routenames.LinkUsed, record.UUID), csrf)
	facts := webcomponents.NewKeyValue().AtMeasure().
		AddControl("Address", "", webcomponents.KindLink, opens).
		Add("Site", siteWords(record)).
		Add("Description", named(record.Description, "None")).
		Add("First heading", named(record.Header, "None")).
		Add("Saved", record.CreatedAt.Format(dateLayout)).
		Add("Last opened", day(record.LastUsedAt))
	view := placeView{Heading: heading, Body: []webcomponents.Part{{Kind: webcomponents.KindTabs, Component: webcomponents.NewTabs("Item views").AsSegmented().Add("Details", page).Add("Read", page+"?view=read").WithCurrent(page)}}}
	if record.DocumentState == domain.DocumentStateProcessing {
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage(
			"Fetching its page", "The title and the description show here once the page has answered; this page looks again by itself.").WithReload(waitSeconds)})
	}
	view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindKeyValue, Component: facts})
	return h.shell.render(ctx, lib, view)
}

// siteWords names a link's site, and says so where it is on the list of trusted sites.
func siteWords(record *ent.Document) string {
	if record.IsTrusted {
		return record.Domain + " — a trusted site"
	}
	return record.Domain
}

// Pane answers a row's request for its link's detail pane, as a part of the page.
func (h *Link) Pane(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	paneAddress := withBack(address(ctx, routenames.LinkPane, record.UUID), backOf(ctx))
	if paneTab(ctx.QueryParam("tab")) == "read" {
		pane, err := h.readPane(ctx, record, paneAddress, false)
		if err != nil {
			return err
		}
		if err := h.shell.renderer.RenderPart(ctx, webcomponents.KindPane, pane); err != nil {
			return domain.NewInternalError(err)
		}
		return nil
	}

	csrf := contextx.CSRFToken(ctx)
	name := named(record.Title, record.URL)
	pane := webcomponents.NewPane(paneID+"-item", "Link", name, address(ctx, routenames.Link, record.UUID), csrf).
		WithSite(record.Domain, record.URL).
		WithUsed(address(ctx, routenames.LinkUsed, record.UUID)).
		WithDescription(record.Description).
		AddFact("Created", record.CreatedAt.Format(dateLayout)).
		AddFact("Last opened", day(record.LastUsedAt)).
		WithEdit(address(ctx, routenames.LinkEdit, record.UUID)).
		WithMore(webcomponents.NewDropdown(webcomponents.NewButton("More actions").AsSquare("ellipsis-horizontal"),
			webcomponents.NewMenu(csrf).AddAction(actionRefetch, address(ctx, routenames.LinkRefetch, record.UUID), "refresh"))).
		WithDelete("Delete link", address(ctx, routenames.LinkDelete, record.UUID))
	pane.WithTabs("details", paneAddress, paneReadAddress(paneAddress))
	catalogs, err := h.catalogs.ListCatalogsOfDocument(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID)
	if err != nil {
		return catalogError(err)
	}

	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	checked := map[int]bool{}
	var chips []webcomponents.PaneChip
	for _, catalog := range catalogs {
		checked[catalog.ID] = true
		chips = append(chips, webcomponents.PaneChip{Label: catalog.Name, Href: address(ctx, routenames.LibraryCatalog, catalog.UUID), Color: string(catalog.Color)})
	}
	picker := webcomponents.NewPicker("pane-catalogs", "Add to catalog", withBack(address(ctx, routenames.DocumentCatalogsSave, record.UUID), backOf(ctx)), "catalog", csrf)
	labels := catalogLabels(lib.catalogs)
	for _, catalog := range lib.catalogs {
		picker.Add(catalog.UUID.String(), labels[catalog.ID], string(catalog.Color), 0, checked[catalog.ID])
	}
	if err := h.shell.addPanePin(ctx, pane, domain.PinTypeLink, record.UUID); err != nil {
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
	var tagChips []webcomponents.PaneChip
	for _, tag := range tags {
		tagChips = append(tagChips, webcomponents.PaneChip{Label: tag.Name, Href: address(ctx, routenames.LibraryTag, tag.UUID), Color: string(tag.Color)})
	}
	pane.AddRelation("Tags", tagChips, webcomponents.NewPickerDropdown(webcomponents.NewButton("Add to…"), documentTagPicker(ctx, record.UUID, lib.tags, tags, "pane-tags")))

	if err := h.shell.renderer.RenderPart(ctx, webcomponents.KindPane, pane); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}

// Edit renders the page a link's words are edited on.
func (h *Link) Edit(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.renderEdit(ctx, record, linkEditForm{Title: record.Title, Description: record.Description}, nil)
}

// Update saves a link's words as its user wrote them and leads back to its page; a later fetch leaves them
// alone. What is too long comes back with that said beside it.
func (h *Link) Update(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	var sent linkEditForm
	submission, err := form.Submit(ctx, &sent)
	if err != nil {
		return domain.NewValidationError(messageNoLink)
	}
	if !submission.Valid() {
		return h.renderEdit(ctx, record, sent, submission.Errors())
	}
	params := domain.LinkUpdateParams{Title: sent.Title, Description: sent.Description}
	if _, err := h.documents.UpdateLink(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID, params); err != nil {
		return domain.NewDatabaseError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Link, record.UUID))
}

// renderEdit prints the page a link's words are edited on, with what was typed and what was wrong with it.
func (h *Link) renderEdit(ctx echo.Context, record *ent.Document, values linkEditForm, failed map[string]string) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	page := address(ctx, routenames.Link, record.UUID)
	asked, err := webcomponents.NewForm(page, contextx.CSRFToken(ctx), "Save").WithCancel("Cancel", page).From(values, failed, nil)
	if err != nil {
		return domain.NewInternalError(err)
	}
	view := placeView{Heading: h.heading(ctx, record, "Edit link"), Body: []webcomponents.Part{{Kind: webcomponents.KindForm, Component: asked}}}
	return h.shell.renderStatus(ctx, lib, view, statusOf(failed))
}

// Refetch queues the fetch of a link's page again and leads back to its page.
func (h *Link) Refetch(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	if _, err := h.links.Refetch(ctx.Request().Context(), contextx.User(ctx).ID, []uuid.UUID{record.UUID}); err != nil {
		return domain.NewDatabaseError(err)
	}
	page := address(ctx, routenames.Link, record.UUID)
	if ctx.QueryParam("view") == "read" {
		page += "?view=read"
	}
	return ctx.Redirect(http.StatusSeeOther, page)
}

// Used records that a link was opened, as the page's script tells it; it answers with no content.
func (h *Link) Used(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	if err := h.documents.MarkUsed(ctx.Request().Context(), contextx.User(ctx).ID, record.UUID); err != nil {
		return domain.NewDatabaseError(err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// Delete asks whether a link is to be deleted, naming it, and deletes it once the answer comes back confirmed;
// it then leads to All items.
func (h *Link) Delete(ctx echo.Context) error {
	record, err := h.find(ctx)
	if err != nil {
		return err
	}
	if ctx.FormValue(fieldConfirmed) != confirmedYes {
		lib, err := h.shell.load(ctx)
		if err != nil {
			return err
		}
		page := address(ctx, routenames.Link, record.UUID)
		asked := webcomponents.NewForm(address(ctx, routenames.LinkDelete, record.UUID), contextx.CSRFToken(ctx), "Delete link").
			WithHidden(fieldConfirmed, confirmedYes).AsDanger().WithCancel("Keep it", page)
		view := placeView{Heading: h.heading(ctx, record, "Delete link"), Body: []webcomponents.Part{
			{Kind: webcomponents.KindMessage, Component: webcomponents.NewMessage("Delete “"+named(record.Title, record.URL)+"”?",
				"The link leaves every list, catalog and tag it stands in.").WithVariant(webcomponents.MessageWarning)},
			{Kind: webcomponents.KindForm, Component: asked},
		}}
		return h.shell.render(ctx, lib, view)
	}
	if _, err := h.documents.MarkDeleted(ctx.Request().Context(), contextx.User(ctx).ID, []uuid.UUID{record.UUID}); err != nil {
		return domain.NewDatabaseError(err)
	}
	return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Library)+"?deleted="+string(domain.TrashKindLink)+"."+record.UUID.String())
}

// paneTab treats an unknown view as Details.
func paneTab(value string) string {
	if value == "read" {
		return value
	}
	return "details"
}

func paneReadAddress(path string) string {
	separator := "?"
	if strings.Contains(path, "?") {
		separator = "&"
	}
	return path + separator + "tab=read"
}

// readPane uses the same sanitiser as notes; no source HTML is trusted by the view.
func (h *Link) readPane(ctx echo.Context, record *ent.Document, path string, standalone bool) (*webcomponents.Pane, error) {
	page := address(ctx, routenames.Link, record.UUID)
	pane := webcomponents.NewPane(paneID+"-item", "Link", named(record.Title, record.URL), page+"?view=read", contextx.CSRFToken(ctx)).WithSite(siteWords(record), record.URL).WithUsed(address(ctx, routenames.LinkUsed, record.UUID))
	pane.WithTabs("read", path, paneReadAddress(path))
	pane.Refetch = address(ctx, routenames.LinkRefetch, record.UUID) + "?view=read"
	pane.Standalone = standalone
	if standalone {
		pane.WithTabs("read", page, page+"?view=read")
		pane.Tabs.AsSegmented()
	}
	if record.DocumentState == domain.DocumentStateProcessing {
		pane.Loading = webcomponents.NewLoading("Fetching its page", 5)
		if standalone {
			pane.Reload = page + "?view=read&part=read"
		} else {
			pane.Reload = paneReadAddress(path)
		}
		attempt, _ := strconv.Atoi(ctx.QueryParam("attempt"))
		if attempt < 0 {
			attempt = 0
		}
		if attempt >= 8 {
			pane.Reload = ""
		} else {
			pane.Reload += "&attempt=" + strconv.Itoa(attempt+1)
		}
	} else if record.Content != "" {
		rendered, err := services.RenderMarkdown(record.Content)
		if err != nil {
			return nil, domain.NewInternalError(err)
		}
		pane.WithRead(webcomponents.NewMarkdown(rendered.HTML))
	}
	return pane, nil
}
