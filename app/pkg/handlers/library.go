package handlers

import (
	"net/http"
	"net/url"
	"slices"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

const (
	// The names an address's query is read by.
	titleCatalogs    = "All catalogs"
	queryType        = "type"
	queryWithoutTags = "without_tags"
	queryTab         = "tab"
	// tabRules is the view of a catalog or a tag that holds its rules; its items are the view with no name.
	tabRules = "rules"

	messageNoSuchList = "This list has no such filter."
	messageNoSuchView = "This page has no such view."
	// actionAddRule is the action an empty catalog or tag offers: its Rules view, where a rule fills it.
	actionAddRule = "Add a rule"
	untitledNote  = "Untitled note"
)

// libraryFilter is one way All items is narrowed, with the words of its page.
type libraryFilter struct {
	id         string // names the filter among the sidebar's places
	query      string // what the address carries after All items' own, as type=link
	title      string
	icon       string
	emptyTitle string
	emptyText  string
}

// The filters over All items; the first is All items itself.
var (
	filterAll = libraryFilter{
		id: "all", title: "All items",
		emptyTitle: "No links or notes yet", emptyText: "Every link and note you save shows here, newest first.",
	}
	filterLinks = libraryFilter{
		id: "links", query: queryType + "=" + string(domain.DocumentTypeLink), title: "Links", icon: iconLink,
		emptyTitle: "No links yet", emptyText: "Every link you save shows here.",
	}
	filterNotes = libraryFilter{
		id: "notes", query: queryType + "=" + string(domain.DocumentTypeNote), title: "Notes", icon: iconNote,
		emptyTitle: "No notes yet", emptyText: "Every note you write shows here.",
	}
	filterWithoutTags = libraryFilter{
		id: "without-tags", query: queryWithoutTags + "=1", title: "Without tags", icon: iconTag,
		emptyTitle: "Nothing without a tag", emptyText: "Links and notes that carry no tag show here.",
	}
)

// libraryFilters lists every filter, in the sidebar's order.
var libraryFilters = []libraryFilter{filterAll, filterLinks, filterNotes, filterWithoutTags}

// address returns the filter's address under All items' own.
func (f libraryFilter) address(library string) string {
	if f.query == "" {
		return library
	}
	return library + "?" + f.query
}

// filterOf returns the filter an address's query names, and false where it names a type no list has. What has
// no tag is asked for before a type is, so an address that names both shows what has no tag.
func filterOf(query url.Values) (libraryFilter, bool) {
	if query.Get(queryWithoutTags) == "1" {
		return filterWithoutTags, true
	}
	switch domain.DocumentType(query.Get(queryType)) {
	case "":
		return filterAll, true
	case domain.DocumentTypeLink:
		return filterLinks, true
	case domain.DocumentTypeNote:
		return filterNotes, true
	default:
		return libraryFilter{}, false
	}
}

// Library serves the library's places: All items and its filters, Unsorted, the Trash, a catalog, a tag and a
// note's own page, and takes what is done with the rows ticked in a list. A list holds its user's links and
// notes; the Trash and a note's page answer as their frames until their packages fill them.
type Library struct {
	selections selectionStore
	users      adapter.UserRepository
	shell      *shell
	documents  adapter.DocumentRepository
	sites      adapter.SiteRepository
	links      *services.Links
	workpods   adapter.WorkpodRepository
	catalogs   adapter.CatalogRepository
	tags       adapter.TagRepository
	rules      adapter.RuleRepository
}

func init() {
	Register(new(Library))
}

// Init takes what the handler needs from the container.
func (h *Library) Init(c *services.Container) error {
	h.shell = newShell(c)
	h.users = c.Repository.UserRepository
	h.documents = c.Repository.DocumentRepository
	h.sites = c.Repository.SiteRepository
	h.links = c.Links
	h.workpods = c.Repository.WorkpodRepository
	h.catalogs = c.Repository.CatalogRepository
	h.tags = c.Repository.TagRepository
	h.rules = c.Repository.RuleRepository
	return nil
}

// Routes returns the handler's rows of the route table.
func (h *Library) Routes() []Route {
	return []Route{
		{Method: http.MethodGet, Path: "/library", Name: routenames.Library, Guard: GuardUser, Handler: h.Items},
		{Method: http.MethodGet, Path: "/library/recently-used", Name: routenames.LibraryUsed, Guard: GuardUser, Handler: h.recent},
		{Method: http.MethodGet, Path: "/library/recently-added", Name: routenames.LibraryAdded, Guard: GuardUser, Handler: h.recent},
		{Method: http.MethodGet, Path: "/library/unsorted", Name: routenames.LibraryUnsorted, Guard: GuardUser, Handler: h.Unsorted},

		{Method: http.MethodGet, Path: "/library/catalog", Name: routenames.LibraryCatalogs, Guard: GuardUser, Handler: h.Catalogs},
		{Method: http.MethodGet, Path: "/library/catalog/:" + paramUUID, Name: routenames.LibraryCatalog, Guard: GuardUser, Handler: h.Catalog},
		{Method: http.MethodGet, Path: "/library/tag/:" + paramUUID, Name: routenames.LibraryTag, Guard: GuardUser, Handler: h.Tag},
		{Method: http.MethodGet, Path: "/library/bulk", Name: routenames.LibraryBulk + ".view", Guard: GuardUser, Handler: h.Bulk},
		{Method: http.MethodPost, Path: "/library/bulk", Name: routenames.LibraryBulk, Guard: GuardUser, Handler: h.Bulk},
	}
}

// Items renders All items, or the filter over it that the address's query names: 400 for a type no list has.
func (h *Library) Items(ctx echo.Context) error {
	filter, ok := filterOf(ctx.QueryParams())
	if !ok {
		return domain.NewValidationError(messageNoSuchList)
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	if len(lib.catalogs) == 0 && len(lib.tags) == 0 {
		first, err := h.users.NeedsFirstRun(ctx.Request().Context(), contextx.User(ctx).ID)
		if err != nil {
			return workpodError(err)
		}
		if first && ctx.QueryParam("result") == "" {
			return ctx.Redirect(http.StatusSeeOther, address(ctx, routenames.Start))
		}
	}
	listed := domain.DocumentFilter{WithoutTags: filter.id == filterWithoutTags.id}
	switch filter.id {
	case filterLinks.id:
		listed.Type = domain.DocumentTypeLink
	case filterNotes.id:
		listed.Type = domain.DocumentTypeNote
	}
	heading := webcomponents.NewHeading(filter.title)
	if filter.id == filterAll.id {
		heading.WithIcon("book-open", "")
	}
	view, err := h.fillList(ctx, heading, filter.id, listed, webcomponents.NewEmptyState(filter.emptyTitle, filter.emptyText))
	if err != nil {
		return err
	}
	return h.renderList(ctx, lib, view)
}

const (
	titleUsed  = "Recently used"
	titleAdded = "Recently added"
)

func (h *Library) recent(ctx echo.Context) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	title, source, icon, order := titleAdded, "recent-added", "calendar", domain.DocumentSortNewest
	empty := webcomponents.NewEmptyState("Nothing added yet", "New links and notes appear here.")
	if ctx.Path() == address(ctx, routenames.LibraryUsed) {
		title, source, icon, order = titleUsed, "recent-used", "cron", domain.DocumentSortUsed
		empty = webcomponents.NewEmptyState("No recently used links", "Links you open appear here.")
	}
	docs, err := h.documents.RecentDocuments(ctx.Request().Context(), contextx.User(ctx).ID, order, 8)
	if err != nil {
		return workpodError(err)
	}
	view := newLibraryPlaceOf(webcomponents.NewHeading(title).WithIcon(icon, ""), source, empty)
	list, ok := view.Body[len(view.Body)-1].Component.(*webcomponents.Library)
	if !ok {
		return domain.NewInternalError(nil)
	}
	if len(docs) > 0 {
		view.Heading.AddAction(webcomponents.KindDropdown, bulkMenu(ctx, contextx.CSRFToken(ctx)))
		list.Total = len(docs)
		rows, err := h.documentRows(ctx, docs)
		if err != nil {
			return err
		}
		for _, doc := range docs {
			list.Add(rows[doc.ID])
		}
	}
	return h.shell.render(ctx, lib, view)
}

// Unsorted renders what stands in no catalog.
func (h *Library) Unsorted(ctx echo.Context) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	view, err := h.fillList(ctx, webcomponents.NewHeading("Unsorted"), "unsorted", domain.DocumentFilter{Unsorted: true},
		webcomponents.NewEmptyState("Nothing unsorted", "Links and notes that stand in no catalog show here."))
	if err != nil {
		return err
	}
	return h.renderList(ctx, lib, view)
}

// Catalog renders one catalog under the trail of the catalogs above it: its items, or with tab=rules its
// rules. 404 where the user has no such catalog, 400 for a view the page does not have.
func (h *Library) Catalog(ctx echo.Context) error {
	id, err := objectUUID(ctx, "catalog")
	if err != nil {
		return err
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	byID := make(map[int]*ent.Catalog, len(lib.catalogs))
	var catalog *ent.Catalog
	for _, listed := range lib.catalogs {
		byID[listed.ID] = listed
		if listed.UUID == id {
			catalog = listed
		}
	}
	if catalog == nil {
		return domain.NewNotFoundError("catalog")
	}
	// The catalogs above it, the nearest first; a tree has five levels, so the walk ends there at the latest.
	var above []*ent.Catalog
	for parent := catalog.ParentCatalogID; parent != nil && byID[*parent] != nil && len(above) < domain.CatalogMaxLevel; parent = byID[*parent].ParentCatalogID {
		above = append(above, byID[*parent])
	}
	trail := webcomponents.NewTrail().Add(titleCatalogs, address(ctx, routenames.LibraryCatalogs))
	for _, a := range slices.Backward(above) {
		trail.Add(a.Name, address(ctx, routenames.LibraryCatalog, a.UUID))
	}
	self := address(ctx, routenames.LibraryCatalog, catalog.UUID)
	heading := webcomponents.NewHeading(catalog.Name).WithIcon(h.shell.icons.Object(ctx, catalog.Icon, iconCatalog), string(catalog.Color)).WithTrail(trail.Add(catalog.Name, self))
	view, err := h.sourcePlace(ctx, lib, heading, self, "catalog-"+catalog.UUID.String(), domain.DocumentFilter{CatalogID: catalog.ID},
		[2]string{"No items in this catalog yet", "Links and notes filed in this catalog show here. A rule files every link it matches in this catalog."},
		[2]string{"No rules yet", "A rule files every link it matches in this catalog."})
	if err != nil {
		return err
	}
	menu := catalogMenu(ctx, catalog)
	heading.AddOverflow("More actions", menu)
	return h.renderList(ctx, lib, view)
}

// Tag renders one tag under its trail: its items, or with tab=rules its rules. 404 where the user has no such
// tag, 400 for a view the page does not have.
func (h *Library) Tag(ctx echo.Context) error {
	id, err := objectUUID(ctx, "tag")
	if err != nil {
		return err
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	var tag *ent.Tag
	for _, listed := range lib.tags {
		if listed.UUID == id {
			tag = listed
		}
	}
	if tag == nil {
		return domain.NewNotFoundError("tag")
	}
	self := address(ctx, routenames.LibraryTag, tag.UUID)
	trail := webcomponents.NewTrail().Add(filterAll.title, address(ctx, routenames.Library)).Add(tag.Name, self)
	heading := webcomponents.NewHeading(tag.Name).WithIcon(h.shell.icons.Object(ctx, tag.Icon, iconTag), string(tag.Color)).WithTrail(trail)
	view, err := h.sourcePlace(ctx, lib, heading, self, "tag-"+tag.UUID.String(), domain.DocumentFilter{TagID: tag.ID},
		[2]string{"Nothing carries this tag yet", "Links and notes that carry this tag show here. A rule gives this tag to every link it matches."},
		[2]string{"No rules yet", "A rule gives this tag to every link it matches."})
	if err != nil {
		return err
	}
	menu := webcomponents.NewMenu(contextx.CSRFToken(ctx)).
		AddLink("Edit tag", withBack(address(ctx, routenames.TagEdit, tag.UUID), cleanPlace(ctx)), "edit").
		AddSeparator().AddDangerLink("Delete tag", withBack(address(ctx, routenames.TagDelete, tag.UUID), cleanPlace(ctx)), "trash")
	heading.AddOverflow("More actions", menu)
	return h.renderList(ctx, lib, view)
}

// sourcePlace returns the page of a catalog or a tag at its address: the two views, Items and Rules, as the
// segmented toggle on the heading's row — its items as the list the filter names, kept by the browser under the
// source's name, its rules as what belongs there — with the words of each given as its title and its text. An
// empty list of items offers the rule that fills it. It fails on a view the page lacks.
func (h *Library) sourcePlace(ctx echo.Context, lib *places, heading *webcomponents.Heading, self, source string, filter domain.DocumentFilter, items, rules [2]string) (placeView, error) {
	rulesAddress := self + "?" + queryTab + "=" + tabRules
	var (
		open string
		view placeView
	)
	switch ctx.QueryParam(queryTab) {
	case "":
		empty := webcomponents.NewEmptyState(items[0], items[1]).
			WithAction(webcomponents.KindLink, webcomponents.NewLink(actionAddRule, rulesAddress).AsButton())
		var children []*ent.Catalog
		if filter.CatalogID != 0 {
			for _, child := range lib.catalogs {
				if child.ParentCatalogID != nil && *child.ParentCatalogID == filter.CatalogID {
					children = append(children, child)
				}
			}
		}
		filled, err := h.fillList(ctx, heading, source, filter, empty, children...)
		if err != nil {
			return placeView{}, err
		}
		open, view = self, filled
	case tabRules:
		id, err := objectUUID(ctx, "rule target")
		if err != nil {
			return placeView{}, err
		}
		target := domain.RuleTarget{Kind: domain.RuleTypeTag, UUID: id}
		if filter.CatalogID != 0 {
			target.Kind = domain.RuleTypeCatalog
		}
		list, err := makeRulesList(ctx, h.rules, target, heading.Title+" rules", ruleForm{}, nil)
		if err != nil {
			return placeView{}, err
		}
		open, view = rulesAddress, placeView{Heading: heading, Body: []webcomponents.Part{{Kind: webcomponents.KindRulesList, Component: list}}}
		apply := webcomponents.NewForm(address(ctx, routenames.RuleApply), contextx.CSRFToken(ctx), "Apply to every item").WithHidden("kind", string(target.Kind)).WithHidden("target", target.UUID.String())
		apply.Submit.WithVariant(webcomponents.ButtonNeutral)
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindForm, Component: apply})
		if target.Kind == domain.RuleTypeCatalog {
			fromSites := webcomponents.NewForm(address(ctx, routenames.RulesFromSites, id), contextx.CSRFToken(ctx), "Create rules from sites")
			fromSites.Submit.WithVariant(webcomponents.ButtonNeutral)
			view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindForm, Component: fromSites})
		}
	default:
		return placeView{}, domain.NewValidationError(messageNoSuchView)
	}
	views := webcomponents.NewTabs(heading.Title+" views").AddIcon("Items", self, "stacks").AddIcon("Rules", rulesAddress, "tune").WithCurrent(open)
	heading.AddAction(webcomponents.KindTabs, views.AsSegmented())
	return view, nil
}

// Catalogs lists top-level catalogs. Opening a catalog reveals its immediate children.
func (h *Library) Catalogs(ctx echo.Context) error {
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	heading := webcomponents.NewHeading(titleCatalogs).WithIcon(iconCatalog, "")
	heading.AddAction(webcomponents.KindLink, webcomponents.NewLink("New catalog", withBack(address(ctx, routenames.CatalogNew), cleanPlace(ctx))).WithIcon("plus").AsPrimaryButton())
	empty := webcomponents.NewEmptyState("No catalogs yet", "Create a catalog to group links and notes.")
	var roots []*ent.Catalog
	for _, folder := range lib.catalogs {
		if folder.ParentCatalogID == nil {
			roots = append(roots, folder)
		}
	}
	view, err := h.fillList(ctx, heading, "catalogs", domain.DocumentFilter{}, empty, roots...)
	if err != nil {
		return err
	}
	return h.shell.render(ctx, lib, view)
}

func catalogMenu(ctx echo.Context, catalog *ent.Catalog) *webcomponents.Menu {
	menu := webcomponents.NewMenu(contextx.CSRFToken(ctx))
	menu.AddLink("Edit catalog", withBack(address(ctx, routenames.CatalogEdit, catalog.UUID), cleanPlace(ctx)), "edit")
	addPinMenu(ctx, menu, domain.PinTypeCatalog, catalog.UUID)
	if domain.CatalogMoveFits(catalog.Level+1, 0) {
		menu.AddLink("New catalog", withBack(address(ctx, routenames.CatalogNew)+"?parent="+catalog.UUID.String(), cleanPlace(ctx)), "plus")
	}
	menu.AddLink("Tags", address(ctx, routenames.CatalogTags, catalog.UUID), iconTag).
		AddSeparator().AddDanger("Delete catalog", address(ctx, routenames.CatalogDelete, catalog.UUID), "trash")
	return menu
}
