package handlers

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

const (
	// The names a list's address carries its order and its page by.
	querySort = "sort"
	queryPage = "page"
	// dateLayout writes a day out in full, as 27 November 2026.
	dateLayout = "2 January 2006"

	messageNoSuchSort = "This list has no such order."
	// The words of a row's and a page's actions on a link.
	actionOpenPage = "Open its page"
	actionEdit     = "Edit"
	actionRefetch  = "Fetch the page again"
	actionDelete   = "Delete"
)

// The bulk actions' names, as their forms send them.
const (
	bulkAddWorkpod    = "add-workpod"
	bulkRefetch       = "refetch"
	bulkDelete        = "delete"
	bulkAddCatalog    = "add-catalog"
	bulkRemoveCatalog = "remove-catalog"
	bulkAddTag        = "add-tag"
	bulkRemoveTag     = "remove-tag"
)

// listOf reads what a list's address asks beside its place — its order and its page — into the filter of that
// place: 400 for an order no list has. A page that is no number is the first.
func listOf(ctx echo.Context, filter domain.DocumentFilter) (domain.DocumentFilter, error) {
	filter.Text = ctx.QueryParam("q")
	if sort := domain.DocumentSort(ctx.QueryParam(querySort)); sort != "" {
		if !sort.IsValid() {
			return filter, domain.NewValidationError(messageNoSuchSort)
		}
		filter.Sort = sort
	}
	if page, err := strconv.Atoi(ctx.QueryParam(queryPage)); err == nil && page > 1 {
		filter.Page = page
	}
	return filter, nil
}

// withQuery returns the request's own address with its query changed: a name set to nothing is taken out. A
// change of anything but the page starts from the first page again.
func withQuery(ctx echo.Context, name, value string) string {
	query := url.Values{}
	for key, values := range ctx.QueryParams() {
		if key == "item" || key == "result" || key == "highlight" {
			continue
		}
		if key != queryPage || name == queryPage {
			query[key] = values
		}
	}
	if value == "" {
		query.Del(name)
	} else {
		query.Set(name, value)
	}
	path := ctx.Request().URL.Path
	if len(query) == 0 {
		return path
	}
	return path + "?" + query.Encode()
}

// nounCount writes the number with the singular or plural library noun.
func nounCount(count int, noun string) string {
	if count != 1 {
		noun += "s"
	}
	return strconv.Itoa(count) + " " + noun
}

// countWords writes a list's counts as its head shows them: "650 | 605 links | 45 notes".
func countWords(counts domain.DocumentCounts) string {
	return fmt.Sprintf("%d | %s | %s", counts.Total(), nounCount(counts.Links, "link"), nounCount(counts.Notes, "note"))
}

// fillList reads the list a filter names for the request's user and puts it into a place's view: the counts
// beside the heading, the order's menu and the menu of what is done with the ticked rows among its actions,
// then the bar and the rows, a page at a time. A list with nothing in it says what the empty state given says.
func (h *Library) fillList(ctx echo.Context, heading *webcomponents.Heading, source string, filter domain.DocumentFilter, empty *webcomponents.EmptyState, folders ...*ent.Catalog) (placeView, error) {
	filter, err := listOf(ctx, filter)
	if err != nil {
		return placeView{}, err
	}
	index := source == "catalogs"
	if !index && ctx.Request().Header.Get("X-Linkwy-Selection") == "all" {
		return placeView{selection: &filter}, nil
	}
	var counts domain.DocumentCounts
	if !index {
		counts, err = h.documents.CountDocuments(ctx.Request().Context(), contextx.User(ctx).ID, filter)
		if err != nil {
			return placeView{}, domain.NewDatabaseError(err)
		}
	}
	paths := catalogLabels(folders)
	if filter.Text != "" {
		empty = webcomponents.NewEmptyState("Nothing matches this search", "Try another word or clear the search to see this source again.")
		text := strings.ToLower(filter.Text)
		folders = slices.DeleteFunc(slices.Clone(folders), func(c *ent.Catalog) bool {
			return !strings.Contains(strings.ToLower(paths[c.ID]), text)
		})
	}
	view := newLibraryPlaceOf(heading, source, empty)
	view.Search = searchOf(ctx, filter.Text, heading.Title)
	if index {
		view.Search.Field.Label = "Search catalogs"
		bar := webcomponents.NewLibraryBar(libraryID+"-bar", libraryID)
		bar.CatalogIndex = true
		view.Body[0].Component = bar
	}
	list, ok := view.Body[len(view.Body)-1].Component.(*webcomponents.Library)
	if !ok {
		return placeView{}, domain.NewInternalError(nil)
	}
	list.Mixed = index || filter.CatalogID != 0
	if index {
		list.PaneTarget = ""
	}
	total := counts.Total()
	switch filter.Type {
	case domain.DocumentTypeLink:
		total = counts.Links
	case domain.DocumentTypeNote:
		total = counts.Notes
	case domain.DocumentTypeHeader:
		total = 0
	}
	// Bulk selection counts documents only, even when folders share their page.
	list.Total = total
	total += len(folders)
	if total == 0 {
		return view, nil
	}
	pageRows, err := h.libraryPage(ctx, filter, folders, paths, list.Total)
	if err != nil {
		return placeView{}, err
	}
	if err := h.addLibraryRows(ctx, list, pageRows, paths); err != nil {
		return placeView{}, err
	}
	page := max(filter.Page, 1)
	from := (page-1)*domain.DocumentPageSize + 1
	if total > domain.DocumentPageSize {
		pages := webcomponents.NewPagination(min(from, total), min(from+len(pageRows)-1, total), total)
		if page > 1 {
			pages.WithPrevious(withQuery(ctx, queryPage, strconv.Itoa(page-1)))
		}
		if from+domain.DocumentPageSize <= total {
			pages.WithNext(withQuery(ctx, queryPage, strconv.Itoa(page+1)))
		}
		list.WithPagination(pages)
	}
	csrf := contextx.CSRFToken(ctx)
	switch {
	case index:
		heading.WithCount(nounCount(len(folders), "catalog"))
	case list.Mixed:
		heading.WithCount(nounCount(len(folders), "catalog") + " | " + nounCount(counts.Links, "link") + " | " + nounCount(counts.Notes, "note"))
	default:
		heading.WithCount(countWords(counts))
	}
	heading.AddAction(webcomponents.KindDropdown, sortMenu(ctx, filter.Sort, csrf))
	if !list.CatalogsOnly {
		heading.AddAction(webcomponents.KindDropdown, bulkMenu(ctx, csrf))
	}
	return view, nil
}

func (h *Library) addLibraryRows(ctx echo.Context, list *webcomponents.Library, pageRows []libraryEntry, paths map[int]string) error {
	var documents []*ent.Document
	var folderIDs []int
	for _, entry := range pageRows {
		if entry.folder != nil {
			folderIDs = append(folderIDs, entry.folder.ID)
		}
		if entry.doc != nil {
			documents = append(documents, entry.doc)
		}
	}
	contents, err := h.catalogs.CatalogContents(ctx.Request().Context(), contextx.User(ctx).ID, folderIDs)
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	list.CatalogsOnly = len(documents) == 0
	rows, err := h.documentRows(ctx, documents)
	if err != nil {
		return err
	}
	for _, entry := range pageRows {
		if entry.doc != nil {
			row := rows[entry.doc.ID]
			row.ShowType = list.Mixed
			list.Add(row)
			continue
		}
		folder := entry.folder
		row := webcomponents.NewRow(folder.UUID.String(), webcomponents.ItemCatalog, paths[folder.ID], address(ctx, routenames.LibraryCatalog, folder.UUID))
		row.ShowType = true
		row.CatalogIcon = h.shell.icons.Object(ctx, folder.Icon, iconCatalog)
		row.Color = string(folder.Color)
		counts := contents[folder.ID]
		var parts []string
		if counts.Catalogs > 0 {
			parts = append(parts, nounCount(counts.Catalogs, "catalog"))
		}
		if counts.Links > 0 {
			parts = append(parts, nounCount(counts.Links, "link"))
		}
		if counts.Notes > 0 {
			parts = append(parts, nounCount(counts.Notes, "note"))
		}
		row.Site = named(strings.Join(parts, " · "), "Empty")
		row.Date = folder.CreatedAt.Format(dateLayout)
		row.WithActions(webcomponents.NewDropdown(webcomponents.NewButton("Actions of "+folder.Name).AsSquare("ellipsis-horizontal"), catalogMenu(ctx, folder)).WithAlignEnd())
		list.Add(row)
	}
	return nil
}

func (h *Library) documentRows(ctx echo.Context, documents []*ent.Document) (map[int]*webcomponents.Row, error) {
	rows := make(map[int]*webcomponents.Row, len(documents))
	if len(documents) == 0 {
		return rows, nil
	}
	owner := contextx.User(ctx).ID
	sites := make([]string, 0, len(documents))
	for _, record := range documents {
		if record.Domain != "" {
			sites = append(sites, record.Domain)
		}
	}
	icons, err := h.sites.IconsOf(ctx.Request().Context(), sites)
	if err != nil {
		return nil, domain.NewDatabaseError(err)
	}
	ids := make([]uuid.UUID, 0, len(documents))
	for _, record := range documents {
		ids = append(ids, record.UUID)
	}
	tags, err := h.tags.ListTagsOfDocuments(ctx.Request().Context(), owner, ids)
	if err != nil {
		return nil, tagError(err)
	}
	csrf := contextx.CSRFToken(ctx)
	for _, record := range documents {
		row := documentRow(ctx, record, csrf, len(tags[record.UUID]) > 0)
		for _, tag := range tags[record.UUID] {
			row.AddTag(tag.Name, address(ctx, routenames.LibraryTag, tag.UUID), string(tag.Color))
		}
		if icon, has := icons[record.Domain]; has && record.Domain != "" {
			row.WithIcon(address(ctx, routenames.Icon, icon))
		}
		rows[record.ID] = row
	}
	return rows, nil
}

// libraryEntry is a catalog or a document on a shared page.
type libraryEntry struct {
	folder *ent.Catalog
	doc    *ent.Document
}

// libraryPage reads only document pages that could overlap the mixed page. Each folder
// can displace at most one document. Equal sort keys retain the repository's order.
func (h *Library) libraryPage(ctx echo.Context, filter domain.DocumentFilter, folders []*ent.Catalog, paths map[int]string, documents int) ([]libraryEntry, error) {
	const size = domain.DocumentPageSize
	page := max(1, filter.Page)
	if page > (documents+len(folders)+size-1)/size {
		return nil, nil
	}
	start := (page - 1) * size
	first := max(0, start-len(folders)) / size
	var entries []libraryEntry
	for _, folder := range folders {
		entries = append(entries, libraryEntry{folder: folder})
	}
	for n := first; n < page && n*size < documents; n++ {
		filter.Page = n + 1
		batch, err := h.documents.GetDocuments(ctx.Request().Context(), contextx.User(ctx).ID, filter)
		if err != nil {
			return nil, domain.NewDatabaseError(err)
		}
		for _, doc := range batch {
			entries = append(entries, libraryEntry{doc: doc})
		}
	}
	if len(folders) > 0 {
		slices.SortStableFunc(entries, func(a, b libraryEntry) int { return compareEntries(a, b, filter.Sort, paths) })
	}
	offset := min(start-first*size, len(entries))
	return entries[offset:min(offset+size, len(entries))], nil
}

func compareEntries(a, b libraryEntry, order domain.DocumentSort, paths map[int]string) int {
	keys := func(e libraryEntry) (string, string, time.Time, time.Time) {
		if e.folder != nil {
			return paths[e.folder.ID], "", e.folder.CreatedAt, time.Time{}
		}
		var used time.Time
		if e.doc.LastUsedAt != nil {
			used = *e.doc.LastUsedAt
		}
		return e.doc.Title, e.doc.Domain, e.doc.CreatedAt, used
	}
	an, as, ac, au := keys(a)
	bn, bs, bc, bu := keys(b)
	switch order {
	case domain.DocumentSortOldest:
		return ac.Compare(bc)
	case domain.DocumentSortNameAsc:
		return cmp.Compare(an, bn)
	case domain.DocumentSortNameDesc:
		return cmp.Compare(bn, an)
	case domain.DocumentSortSiteAsc:
		return cmp.Compare(as, bs)
	case domain.DocumentSortSiteDesc:
		return cmp.Compare(bs, as)
	case domain.DocumentSortUsed:
		return bu.Compare(au)
	default:
		return bc.Compare(ac)
	}
}

func sortMenu(ctx echo.Context, current domain.DocumentSort, csrf string) *webcomponents.Dropdown {
	if current == "" {
		current = domain.DocumentSortNewest
	}
	menu := webcomponents.NewMenu(csrf)
	for _, sort := range domain.DocumentSorts {
		if ctx.Path() == address(ctx, routenames.LibraryCatalogs) && (sort == domain.DocumentSortSiteAsc || sort == domain.DocumentSortSiteDesc || sort == domain.DocumentSortUsed) {
			continue
		}
		value := string(sort)
		if sort == domain.DocumentSortNewest {
			value = ""
		}
		if sort == current {
			menu.AddCurrent(sort.Label(), withQuery(ctx, querySort, value), sortIcon(sort))
		} else {
			menu.AddLink(sort.Label(), withQuery(ctx, querySort, value), sortIcon(sort))
		}
		menu.Items[len(menu.Items)-1].IconMark = sortMark(sort)
	}
	trigger := webcomponents.NewButton(current.Label()).WithIcon(sortIcon(current)).WithIconAfter("dropdown-arrow")
	trigger.IconMark = sortMark(current)
	return webcomponents.NewDropdown(trigger, menu).WithAlignEnd()
}

// sortIcon pairs a sort's subject with its direction mark, using the shipped interface set.
func sortIcon(order domain.DocumentSort) string {
	switch order {
	case domain.DocumentSortNameAsc, domain.DocumentSortNameDesc:
		return "arrow-down-a-z"
	case domain.DocumentSortSiteAsc, domain.DocumentSortSiteDesc:
		return "globe"
	case domain.DocumentSortUsed:
		return "cron"
	default:
		return "calendar"
	}
}

func sortMark(order domain.DocumentSort) string {
	switch order {
	case domain.DocumentSortOldest, domain.DocumentSortNameAsc, domain.DocumentSortSiteAsc:
		return "arrowup"
	case domain.DocumentSortUsed:
		return ""
	default:
		return "arrowdown"
	}
}

// bulkMenu returns the menu of what is done with the rows ticked in the list.
func bulkMenu(ctx echo.Context, csrf string) *webcomponents.Dropdown {
	bulk := address(ctx, routenames.LibraryBulk)
	menu := webcomponents.NewMenu(csrf).
		AddBulk("Add to workpod", bulk+"?action="+bulkAddWorkpod, iconWorkpod, false).
		AddBulk("Add to catalog", bulk+"?action="+bulkAddCatalog, iconCatalog, false).
		AddBulk("Remove from catalog", bulk+"?action="+bulkRemoveCatalog, iconCatalog, false).
		AddBulk("Add tags", bulk+"?action="+bulkAddTag, iconTag, false).
		AddBulk("Remove tag", bulk+"?action="+bulkRemoveTag, iconTag, false).
		AddBulk(actionRefetch, bulk+"?action="+bulkRefetch, "refresh", false).
		AddSeparator().
		AddBulk(actionDelete, bulk+"?action="+bulkDelete, "trash", true)
	return webcomponents.NewDropdown(webcomponents.NewButton("Selected").WithIconAfter("dropdown-arrow"), menu).WithAlignEnd()
}

// newRow returns the row of a link or a note in a list: its name, which leads to its own page, its words, its
// site and the day it was saved, and for a link the pane it opens in and the menu of what is done with it.
func newRow(ctx echo.Context, record *ent.Document, csrf string) *webcomponents.Row {
	return documentRow(ctx, record, csrf, false)
}

func documentRow(ctx echo.Context, record *ent.Document, csrf string, tagged bool) *webcomponents.Row {
	saved := record.CreatedAt.Format(dateLayout)
	back := cleanPlace(ctx)
	menu := webcomponents.NewMenu(csrf)
	isNote := record.DocumentType == domain.DocumentTypeNote
	page, edit := address(ctx, routenames.Link, record.UUID), address(ctx, routenames.LinkEdit, record.UUID)
	if isNote {
		page = address(ctx, routenames.Note, record.UUID)
		edit = page + "?view=edit"
	}
	menu.AddLink(actionOpenPage, withBack(page, back), "external").AddLink(actionEdit, withBack(edit, back), "edit")
	addPinMenu(ctx, menu, domain.PinType(record.DocumentType), record.UUID)
	menu.AddLink("Add to workpod", withBack(address(ctx, routenames.DocumentWorkpods, record.UUID), back), iconWorkpod).
		AddLink("Add to catalog", withBack(address(ctx, routenames.DocumentCatalogs, record.UUID), back), iconCatalog).
		AddLink("Add tags", withBack(address(ctx, routenames.DocumentTags, record.UUID), back), iconTag)
	remove := func(action string) string {
		return withBack(address(ctx, routenames.LibraryBulk)+"?action="+action+"&item="+record.UUID.String(), back)
	}
	if len(record.Edges.CatalogLinks) > 0 {
		menu.AddLink("Remove from catalog", remove(bulkRemoveCatalog), iconCatalog)
	}
	if tagged {
		menu.AddLink("Remove tag", remove(bulkRemoveTag), iconTag)
	}
	if isNote {
		name := named(record.Title, untitledNote)
		menu.AddSeparator().AddDanger("Delete note", withBack(address(ctx, routenames.NoteDelete, record.UUID), back), "trash")
		return markRowPin(webcomponents.NewRow(record.UUID.String(), webcomponents.ItemNote, name, address(ctx, routenames.Note, record.UUID)).
			WithDescription(record.Description).WithDate(saved).
			WithPane(withBack(address(ctx, routenames.NotePane, record.UUID), back)).
			WithActions(webcomponents.NewDropdown(webcomponents.NewButton("Actions of "+name).AsSquare("ellipsis-horizontal"), menu)), pinState(ctx, domain.PinTypeNote, record.UUID))
	}
	name := named(record.Title, record.URL)
	menu.AddAction(actionRefetch, withBack(address(ctx, routenames.LinkRefetch, record.UUID), back), "refresh").AddSeparator().AddDanger("Delete link", withBack(address(ctx, routenames.LinkDelete, record.UUID), back), "trash")
	return markRowPin(webcomponents.NewRow(record.UUID.String(), webcomponents.ItemLink, name, page).
		WithPane(withBack(address(ctx, routenames.LinkPane, record.UUID), back)).
		WithDescription(record.Description).WithSite(record.Domain, saved).
		WithActions(webcomponents.NewDropdown(webcomponents.NewButton("Actions of "+name).AsSquare("ellipsis-horizontal"), menu).WithAlignEnd()), pinState(ctx, domain.PinTypeLink, record.UUID))
}

// withBack carries a list address through a pane or picker request, including its filters and order.
func withBack(path, back string) string {
	return param(path, fieldBack, back)
}

// day writes a time as the day it fell on, or as never where there is none.
func day(at *time.Time) string {
	if at == nil {
		return "Never"
	}
	return at.Format(dateLayout)
}
