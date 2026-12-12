package handlers

import "github.com/wojtek534/linkwy/app/pkg/webcomponents"

// devGroup is one component's samples on the sheet, under the component's name.
type devGroup struct {
	Title     string
	Component string // the kind of the samples: the name of the template that prints each
	Samples   []devSample
}

// newDevStructure builds one mode's samples of the components that give a page its structure: its head, its
// parts and what they hold. The mode ends every id, so that no two elements of the page share one.
func newDevStructure(mode, csrf string) []devGroup {
	name := func(id string) string { return id + "-" + mode }
	return []devGroup{
		{"Heading and trail", "heading", []devSample{
			{"A page with a parent: the trail, the object's icon in its colour, the count, the actions", webcomponents.NewHeading("Movies").
				WithIcon("catalog", "red").WithCount("75 items | 4 rules").
				WithTrail(webcomponents.NewTrail().Add("All items", "#").Add("Movies", "#")).
				AddAction(webcomponents.KindButton, webcomponents.NewButton("Sub-catalog").WithIcon("plus")).
				AddAction(webcomponents.KindDropdown, webcomponents.NewDropdown(
					webcomponents.NewButton("More actions").AsSquare("ellipsis-horizontal"),
					webcomponents.NewMenu(csrf).AddLink("Rename", "#", "edit").AddSeparator().AddDanger("Delete catalog", devToastPath, "trash")).WithAlignEnd())},
		}},
		{"Trail", "trail", []devSample{
			{"Three places deep: the open page is words, the places above it links", webcomponents.NewTrail().Add("All items", "#").Add("Movies", "#").Add("Documentaries", "#")},
		}},
		{"Tabs", webcomponents.KindTabs, []devSample{
			{"Two views of a catalog, each with its count", webcomponents.NewTabs("Movies views").
				AddCounted("Items", "#items", 75).AddCounted("Rules", "#rules", 4).WithCurrent("#rules")},
			{"Six views, the most a set holds", webcomponents.NewTabs("Settings pages").
				Add("Account", "#account").Add("Appearance", "#appearance").AddCounted("Tags", "#tags", 15).
				AddCounted("Rules", "#all-rules", 27).Add("Import & export", "#import").Add("API keys", "#keys").WithCurrent("#account")},
			{"Segmented, on a heading's row: a catalog's two views", webcomponents.NewTabs("Reading views").
				AddIcon("Items", "#seg-items", "stacks").AddIcon("Rules", "#seg-rules", "tune").WithCurrent("#seg-items").AsSegmented()},
		}},
		{"Tab bar", webcomponents.KindTabBar, []devSample{
			{"Three places open, the second in front; Close on it, and under the pointer on the others", webcomponents.NewTabBar(name("tabbar"), webcomponents.OpenTab{}, nil).
				WithNew(webcomponents.NewLink("New tab", "#new-tab")).
				Add(webcomponents.OpenTab{Title: "All items", Href: "#all-items"}).
				Add(webcomponents.OpenTab{Title: "Reading", Icon: "tag", Color: "blue", Href: "#reading", Current: true}).
				Add(webcomponents.OpenTab{Title: "Questions for the accountant", Icon: "note", Href: "#note"})},
			{"A place whose icon is an emoji", webcomponents.NewTabBar(name("tabbar-emoji"), webcomponents.OpenTab{}, nil).
				Add(webcomponents.OpenTab{Title: "Movies", Icon: "🎬", Href: "#movies", Current: true}).
				Add(webcomponents.OpenTab{Title: "Reading", Icon: "tag", Color: "blue", Href: "#reading-again"})},
		}},
		{"Section", webcomponents.KindSection, []devSample{
			{"A part of a page, set apart by space alone", webcomponents.NewSection(name("section-backup"), "Backup").
				WithText("Linkwy writes a copy of your library to a folder of your choice, once a day.").
				Add(webcomponents.KindKeyValue, webcomponents.NewKeyValue().AddMono("Folder", "~/Documents/Linkwy backups").Add("Last backup", "27 November 2026, 09:14"))},
		}},
		{"Columns", webcomponents.KindColumns, newDevColumns(name)},
		{"Panel", webcomponents.KindPanel, []devSample{
			{"A panel whose list is on its way", webcomponents.NewPanel(name("panel-pinned"), "Pinned links").WithIcon("pin").WithCount("19").
				WithMore("All 19 pinned links", "#").Add(webcomponents.KindLoading, webcomponents.NewLoading("Loading pinned links", 3))},
			{"A panel with nothing in it yet", webcomponents.NewPanel(name("panel-notes"), "Pinned notes").WithIcon("note").
				Add(webcomponents.KindEmptyState, webcomponents.NewEmptyState("No pinned notes yet", "Pin a note to keep it on the Dashboard.").WithIcon("pin"))},
		}},
		{"Card and key and value", webcomponents.KindCard, []devSample{
			{"A card of tasks: each row's name, a note on it, and the button that runs it", webcomponents.NewCard(name("card-upkeep"), "Upkeep").
				WithText("Jobs Linkwy runs by itself, which can be run now.").
				Add(webcomponents.KindKeyValue, webcomponents.NewKeyValue().
					AddControl("Backup", "Writes a copy of the database to the backup folder.", webcomponents.KindButton, webcomponents.NewButton("Run backup").WithIcon("activate")).
					AddControl("Trash sweep", "Deletes for good what has been in the trash for 30 days.", webcomponents.KindButton, webcomponents.NewButton("Run trash sweep").WithIcon("activate")))},
			{"A card of facts, with a state as a badge", webcomponents.NewCard(name("card-about"), "This Linkwy").
				Add(webcomponents.KindKeyValue, webcomponents.NewKeyValue().
					Add("Edition", "Desktop").AddMono("Version", "1.2.0").AddMono("Data folder", "~/Library/Application Support/Linkwy").
					AddControl("Update check", "", webcomponents.KindBadge, webcomponents.NewBadge("Up to date").WithVariant(webcomponents.BadgeSuccess).WithIcon("success")))},
		}},
		{"Fold", webcomponents.KindFold, []devSample{
			{"Closed: what few users need, behind its title", webcomponents.NewFold(name("fold-advanced"), "Advanced").
				Add(webcomponents.KindSwitch, webcomponents.NewSwitch(name("fetch-icons"), "Fetch each page's icon").WithOn())},
			{"Open, with its count", webcomponents.NewFold(name("fold-sub"), "Sub-catalogs").WithCount("3").AsOpen().
				Add(webcomponents.KindLink, webcomponents.NewLink("Documentaries", "#").WithIcon("catalog")).
				Add(webcomponents.KindLink, webcomponents.NewLink("Shorts", "#").WithIcon("catalog")).
				Add(webcomponents.KindLink, webcomponents.NewLink("To watch", "#").WithIcon("catalog"))},
		}},
		{"Badge", webcomponents.KindBadge, []devSample{
			{"A fact", webcomponents.NewBadge("Domain")},
			{"Under way", webcomponents.NewBadge("Running").WithVariant(webcomponents.BadgeInfo).WithIcon("info")},
			{"As it should be", webcomponents.NewBadge("Active").WithVariant(webcomponents.BadgeSuccess).WithIcon("success")},
			{"Wants a look", webcomponents.NewBadge("Paused").WithVariant(webcomponents.BadgeWarning).WithIcon("warning")},
			{"Failed", webcomponents.NewBadge("Failed").WithVariant(webcomponents.BadgeDanger).WithIcon("danger")},
		}},
		{"Table and pagination", webcomponents.KindTable, newDevTables(csrf)},
		{"Pagination", webcomponents.KindPagination, []devSample{
			{"The first page: only the way on", webcomponents.NewPagination(1, 50, 128).WithNext("#page-2")},
			{"A page in the middle", webcomponents.NewPagination(51, 100, 128).WithPrevious("#page-1").WithNext("#page-3")},
		}},
		{"Empty state", webcomponents.KindEmptyState, []devSample{
			{"Empty: what belongs here, and the action that fills it", webcomponents.NewEmptyState("No links yet", "Save a page you want to come back to, and it shows here.").
				WithIcon("link").WithAction(webcomponents.KindButton, webcomponents.NewButton("Add a link").WithVariant(webcomponents.ButtonAccent).WithIcon("plus"))},
			{"Failed: what happened, that the work is safe, and what to do next", webcomponents.NewFailedState("The list could not be loaded", "Your links are safe. Try again in a moment.").
				WithAction(webcomponents.KindButton, webcomponents.NewButton("Try again").WithIcon("refresh"))},
		}},
		{"Loading", webcomponents.KindLoading, []devSample{
			{"A skeleton of the rows the block will hold", webcomponents.NewLoading("Loading links", 4)},
		}},
	}
}

// newDevColumns builds the samples of the pair of columns: two halves, and two parts to three.
func newDevColumns(name func(id string) string) []devSample {
	return []devSample{
		{"Two halves from 1024 px, the second under the first below it: what comes in beside what goes out", webcomponents.NewColumns(name("columns-halves")).
			AddStart(webcomponents.KindSection, webcomponents.NewSection(name("columns-in"), "Into Linkwy").
				WithText("A file from a browser, another tool or Linkwy.").
				Add(webcomponents.KindKeyValue, webcomponents.NewKeyValue().Add("Takes", "HTML, CSV, JSON or .zip").Add("At most", "50 MB and 10,000 items"))).
			AddEnd(webcomponents.KindSection, webcomponents.NewSection(name("columns-out"), "Out of Linkwy").
				WithText("A copy for you or another tool.").
				Add(webcomponents.KindKeyValue, webcomponents.NewKeyValue().Add("The archive", "Everything, as one file").AddMono("Backup folder", "~/Documents/Linkwy backups")))},
		{"Two parts to three: what a file makes beside its rows, which narrow and never widen the pair", webcomponents.NewColumns(name("columns-wide-end")).AsWideEnd().
			AddStart(webcomponents.KindSection, webcomponents.NewSection(name("columns-makes"), "What it makes").
				Add(webcomponents.KindKeyValue, webcomponents.NewKeyValue().Add("New links", "198").Add("Already saved", "12").Add("Refused", "4"))).
			AddEnd(webcomponents.KindSection, webcomponents.NewSection(name("columns-rows"), "The first 2 of 214 rows").
				Add(webcomponents.KindKeyValue, webcomponents.NewKeyValue().AddMono("Go by Example", "gobyexample.com").AddMono("The Go Programming Language Specification", "go.dev/ref/spec")))},
	}
}

// newDevTables builds the sample tables: one with rows, sorted by its first column, and one with none.
func newDevTables(csrf string) []devSample {
	actions := func() webcomponents.TableCell {
		return webcomponents.PartCell(webcomponents.KindDropdown, webcomponents.NewDropdown(
			webcomponents.NewButton("More actions").AsSquare("ellipsis-horizontal"),
			webcomponents.NewMenu(csrf).AddLink("Edit", "#", "edit").AddSeparator().AddDanger("Delete rule", devToastPath, "trash")).WithAlignEnd())
	}
	active := func() webcomponents.TableCell {
		return webcomponents.PartCell(webcomponents.KindBadge, webcomponents.NewBadge("Active").WithVariant(webcomponents.BadgeSuccess).WithIcon("success"))
	}
	paused := webcomponents.PartCell(webcomponents.KindBadge, webcomponents.NewBadge("Paused").WithVariant(webcomponents.BadgeWarning).WithIcon("warning"))
	columns := func(caption string) *webcomponents.Table {
		return webcomponents.NewTable(caption).
			AddColumn("Pattern").WithSort("#by-pattern", webcomponents.SortAscending).
			AddColumn("Match").AddColumn("Status").AddNumeric("Links").
			AddColumn("Created").WithSort("#by-created", "").AddActions("Actions")
	}
	return []devSample{
		{"Sorted by its first column; numbers at the end; a row's actions last", columns("Rules of Movies").
			AddRow(webcomponents.MonoCell("35mm.online"), webcomponents.MutedCell("Domain"), active(), webcomponents.TextCell("8"), webcomponents.MutedCell("27 January 2026"), actions()).
			AddRow(webcomponents.MonoCell("arte.tv"), webcomponents.MutedCell("Domain"), active(), webcomponents.TextCell("41"), webcomponents.MutedCell("27 January 2026"), actions()).
			AddRow(webcomponents.MonoCell("youtube.com/watch*"), webcomponents.MutedCell("Path"), paused, webcomponents.TextCell("1,204"), webcomponents.MutedCell("30 October 2025"), actions())},
		{"With no row: the table says so, and offers the action that fills it", columns("Rules of Reading").
			WithEmpty(webcomponents.NewEmptyState("No rules yet", "A rule files a link into this catalog when its site matches.").WithIcon("filter-plus").
				WithAction(webcomponents.KindButton, webcomponents.NewButton("Add a rule").WithIcon("plus")))},
	}
}
