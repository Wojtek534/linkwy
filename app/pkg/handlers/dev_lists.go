package handlers

import (
	"slices"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// devPanePath is the address the sample rows ask for their detail pane at.
const devPanePath = "/dev/components/pane"

// devItem is one sample link or note of the library.
type devItem struct {
	ID, Kind, Name, Description, Site, Date string
	Pinned                                  bool
	Catalogs, Tags                          []webcomponents.PaneChip
}

// devItems are the sample items, as a library would list them.
var devItems = []devItem{
	{ID: "1", Kind: webcomponents.ItemLink, Name: "Go 1.27 release notes", Site: "go.dev", Date: "23 November 2026",
		Description: "What changed in the toolchain, the runtime and the standard library in Go 1.27.",
		Catalogs:    []webcomponents.PaneChip{{Label: "Go", Href: "#", Color: "teal"}}, Tags: []webcomponents.PaneChip{{Label: "Reading", Href: "#", Color: "blue"}}},
	{ID: "2", Kind: webcomponents.ItemLink, Name: "The Name of the Rose (1986)", Site: "imdb.com", Date: "31 October 2026", Pinned: true,
		Description: "An intellectually nonconformist friar investigates a series of mysterious deaths in an isolated abbey.",
		Catalogs:    []webcomponents.PaneChip{{Label: "Movies", Href: "#", Color: "red"}}},
	{ID: "3", Kind: webcomponents.ItemNote, Name: "Questions for the accountant", Date: "27 October 2026",
		Description: "The invoice numbering, the VAT on the studio's software, and when the next return is due."},
	{ID: "4", Kind: webcomponents.ItemLink, Name: "Typefully: Best social media tool for creators and businesses", Site: "typefully.com", Date: "4 November 2026",
		Description: "Create, schedule, and publish social media posts on X, LinkedIn, Threads, Bluesky, and more. Grow faster with analytics, tools and automations.",
		Tags: []webcomponents.PaneChip{{Label: "Marketing", Href: "#", Color: "orange"}, {Label: "Tools", Href: "#", Color: "gray"}, {Label: "Writing", Href: "#", Color: "green"},
			{Label: "Reading", Href: "#", Color: "blue"}, {Label: "Buy ideas", Href: "#", Color: "red"}}},
	{ID: "5", Kind: webcomponents.ItemLink, Name: "SimpleBench", Site: "simple-bench.com", Date: "22 November 2026"},
}

// Pane answers a sample row's request for its detail pane, as a part of the page.
func (h *Dev) Pane(ctx echo.Context) error {
	id, mode := ctx.QueryParam("id"), ctx.QueryParam("mode")
	index := slices.IndexFunc(devItems, func(item devItem) bool { return item.ID == id })
	if index < 0 || (mode != "light" && mode != "dark") {
		return domain.NewNotFoundError("sample item")
	}
	csrf := contextx.CSRFToken(ctx)
	if err := h.renderer.RenderPart(ctx, webcomponents.KindPane, newDevPane(devItems[index], mode, csrf)); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}

// newDevLists builds one mode's samples of the lists: the library's bar, the library in its three modes and empty, the detail
// pane, the picker, a drag order, the tags' table and a catalog's rules.
func newDevLists(mode, csrf string) []devGroup {
	name := func(id string) string { return id + "-" + mode }
	region := name("pane-region")
	rows := func(count int) []*webcomponents.Row {
		out := make([]*webcomponents.Row, 0, count)
		for _, item := range devItems[:count] {
			out = append(out, newDevRow(item, mode, csrf))
		}
		return out
	}
	headlines := webcomponents.NewLibrary(name("library-headlines"), "All items").WithPane("#" + region).
		WithPagination(webcomponents.NewPagination(1, 50, 650).WithNext("#page-2"))
	for i, row := range rows(len(devItems)) {
		if i == 0 {
			row.AsCurrent()
		}
		headlines.Add(row)
	}
	list := webcomponents.NewLibrary(name("library-list"), "Movies").WithMode(webcomponents.ModeList)
	cards := webcomponents.NewLibrary(name("library-cards"), "Reading").WithMode(webcomponents.ModeCards)
	for _, row := range rows(3) {
		list.Add(row)
	}
	for _, row := range rows(3) {
		cards.Add(row)
	}
	// A workpod's page: its links and notes in its order, under the headers that part them.
	workpod := func(id, mode string) *webcomponents.Library {
		lines := webcomponents.NewLibrary(name(id), "Release").WithMode(mode)
		header := func(hid, title, description string) *webcomponents.Row {
			menu := webcomponents.NewDropdown(webcomponents.NewButton("Actions of "+title).AsSquare("ellipsis-horizontal"),
				webcomponents.NewMenu(csrf).AddLink("Edit header", "#", "edit").AddAction("Remove from the workpod", devToastPath, "list-minus")).WithAlignEnd()
			return webcomponents.NewHeaderRow(name(id+"-"+hid), title, description).WithActions(menu)
		}
		items := rows(4)
		for i, item := range devItems[:4] {
			items[i].WithAddress("https://" + item.Site + "/")
		}
		lines.Add(header("h1", "Read first", "What the release needs settled this week")).Add(items[0]).Add(items[1]).
			Add(header("h2", "Later", "")).Add(items[2]).Add(items[3])
		return lines
	}
	empty := webcomponents.NewLibrary(name("library-empty"), "Unsorted").
		WithEmpty(webcomponents.NewEmptyState("Nothing unsorted", "A link or a note in no catalog shows here.").WithIcon("checkcheck"))
	tags := []webcomponents.TagRow{
		{ID: "t1", Name: "Linkwy", Description: "The app, its extension and the studio's notes on them", Href: "#", Color: "black", UsedBy: "48 links", Rules: 3, Created: "2 March 2025"},
		{ID: "t2", Name: "Reading", Description: "Long reads for the weekend", Href: "#", Color: "blue", UsedBy: "112 links", Rules: 0, Created: "14 May 2025"},
		{ID: "t3", Name: "Travel", Href: "#", Color: "orange", UsedBy: "9 links | 2 notes", Rules: 1, Created: "1 August 2026"},
	}
	rules := webcomponents.NewRulesList(name("rules"), "Rules of Movies", "A link whose address matches one of these rules is filed into Movies when it is saved.", devToastPath, csrf)
	for _, rule := range []webcomponents.Rule{
		{ID: "r1", Pattern: "imdb.com", Match: "Domain", Active: true, Created: "30 October 2025"},
		{ID: "r2", Pattern: "arte.tv", Match: "Domain", Active: true, Created: "27 January 2026"},
		{ID: "r3", Pattern: "youtube.com/*/playlist*", Match: "Path", Created: "27 January 2026"},
	} {
		rule.Edit, rule.Toggle, rule.Delete = "#", devToastPath, devToastPath
		rules.AddRule(rule)
	}
	return []devGroup{
		{"Library bar", webcomponents.KindLibraryBar, []devSample{
			{"The display mode of the list under it, and Details, which shows or hides the pane beside that list", webcomponents.NewLibraryBar(name("library-bar"), headlines.ID).WithPane(region)},
		}},
		{"Item list and item row", webcomponents.KindLibrary, []devSample{
			{"Headlines, the mode a new user sees: the first item open in the pane, the second pinned; a press on a row opens it there", headlines},
			{"List: the name, two lines of description, the site and the day", list},
			{"Cards: a box an item", cards},
			{"A source with nothing in it", empty},
			{"A workpod's lines in Headlines: its links and notes under its headers, each header's one line after it", workpod("workpod-headlines", webcomponents.ModeHeadlines)},
			{"A workpod's lines in Cards: a header across the grid, its cards under it", workpod("workpod-cards", webcomponents.ModeCards)},
		}},
		{"Detail pane", "paneregion", []devSample{
			{"The item open beside the list: what it belongs to, with the picker that adds more; the delete set apart", devPaneRegion{ID: region, Pane: newDevPane(devItems[0], mode, csrf)}},
		}},
		{"Picker", webcomponents.KindPicker, []devSample{
			{"Open: the tags of an item, one ticked; type in the filter to narrow the list", newDevTagPicker(name("picker-tags"), csrf)},
		}},
		{"Sortable", webcomponents.KindSortable, []devSample{
			{"A drag order: drag an item by its handle, or move it from its menu", webcomponents.NewSortable(name("sortable-pinned"), "Pinned, in their order", devToastPath+"?kind=order", csrf).
				Add(webcomponents.SortableItem{ID: "c1", Label: "Reading", Icon: "catalog", Color: "blue", Note: "112"}).
				Add(webcomponents.SortableItem{ID: "w1", Label: "Q4 launch", Icon: "workpod", Color: "green", Note: "18"}).
				Add(webcomponents.SortableItem{ID: "s1", Label: "Studio", Icon: "workspace", Color: "purple", Note: "4"}).
				Add(webcomponents.SortableItem{ID: "c2", Label: "Movies", Icon: "catalog", Color: "red", Note: "75"})},
		}},
		{"Tag row", webcomponents.KindTable, []devSample{
			{"The tags of Settings, a drag order: each row's colour, name and description, its use, its rules, its menu", webcomponents.NewTagTable(name("tags-order"), "Tags", tags, devToastPath+"?kind=order", csrf,
				func(webcomponents.TagRow) string { return "#" }, func(webcomponents.TagRow) string { return devToastPath })},
		}},
		{"Rules list", webcomponents.KindRulesList, []devSample{
			{"A catalog's Rules: what they do, the form that adds one, the rules with their state", rules},
		}},
	}
}

// devPaneRegion is the region a sheet's pane is shown in, with the pane it opens with.
type devPaneRegion struct {
	ID   string
	Pane *webcomponents.Pane
}

// newDevRow builds a sample item's row, which asks for its pane in the mode's region.
func newDevRow(item devItem, mode, csrf string) *webcomponents.Row {
	row := webcomponents.NewRow(item.ID, item.Kind, item.Name, "#item-"+item.ID).
		WithPane(devPanePath + "?id=" + item.ID + "&mode=" + mode).WithDescription(item.Description)
	if item.Site != "" {
		row.WithSite(item.Site, item.Date)
	} else {
		row.WithDate(item.Date)
	}
	for _, tag := range item.Tags {
		row.AddTag(tag.Label, tag.Href, tag.Color)
	}
	pin := "Pin"
	if item.Pinned {
		row.AsPinned()
		pin = "Unpin"
	}
	return row.WithActions(webcomponents.NewDropdown(
		webcomponents.NewButton("Actions of "+item.Name).AsSquare("ellipsis-horizontal"),
		webcomponents.NewMenu(csrf).AddLink("Open its page", "#item-"+item.ID, "external").AddLink("Edit", "#", "edit").
			AddAction(pin, devToastPath, "pin").AddSeparator().AddDanger("Delete", devToastPath+"?kind=undo", "trash")).WithAlignEnd())
}

// newDevPane builds a sample item's detail pane in the mode, its pickers among it.
func newDevPane(item devItem, mode, csrf string) *webcomponents.Pane {
	id := "pane-" + mode
	kind, noun := "Link", "link"
	if item.Kind == webcomponents.ItemNote {
		kind, noun = "Note", "note"
	}
	catalogs := webcomponents.NewPicker(id+"-catalogs", "Add to catalog", devToastPath, "catalog", csrf).
		WithFilter("Find a catalog", "No catalog matches.").
		Add("go", "Go", "teal", 0, len(item.Catalogs) > 0 && item.Catalogs[0].Label == "Go").
		Add("movies", "Movies", "red", 0, len(item.Catalogs) > 0 && item.Catalogs[0].Label == "Movies").
		Add("documentaries", "Documentaries", "red", 1, false).
		Add("reading", "Reading", "blue", 0, false).
		Add("work", "Work", "gray", 0, false)
	pane := webcomponents.NewPane(id, kind, item.Name, "#item-"+item.ID, csrf).WithDescription(item.Description).
		AddRelation("Catalogs", item.Catalogs, webcomponents.NewPickerDropdown(webcomponents.NewButton("Add to catalog").WithIcon("plus"), catalogs)).
		AddRelation("Tags", item.Tags, webcomponents.NewPickerDropdown(webcomponents.NewButton("Add tag").WithIcon("plus"), newDevTagPicker(id+"-tags", csrf))).
		AddRelation("Workpods", nil, nil).
		AddFact("Created", item.Date).AddFact("Source", "Web interface").
		WithPin(devToastPath, item.Pinned).WithEdit("#").
		WithMore(webcomponents.NewDropdown(webcomponents.NewButton("More actions").AsSquare("ellipsis-horizontal"),
			webcomponents.NewMenu(csrf).AddLink("Copy the address", "#", "clipboard").AddAction("Fetch the page again", devToastPath, "refresh"))).
		WithDelete("Delete "+noun, devToastPath+"?kind=undo")
	if item.Site != "" {
		pane.WithSite(item.Site, "https://"+item.Site+"/")
	}
	return pane
}

// newDevTagPicker builds the sample picker of an item's tags.
func newDevTagPicker(id, csrf string) *webcomponents.Picker {
	return webcomponents.NewPicker(id, "Add tag", devToastPath, "tag", csrf).WithFilter("Find a tag", "No tag matches.").
		Add("linkwy", "Linkwy", "black", 0, false).Add("reading", "Reading", "blue", 0, true).
		Add("travel", "Travel", "orange", 0, false).Add("finance", "Finance", "green", 0, false)
}
