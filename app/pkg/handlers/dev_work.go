package handlers

import "github.com/wojtek534/linkwy/app/pkg/webcomponents"

// newDevWork builds one mode's samples of the workpods: a workspace's board, the same board arranged, and the
// list of All workpods. The mode ends every id.
func newDevWork(mode, csrf string) []devGroup {
	name := func(id string) string { return id + "-" + mode }
	menu := func(label string) *webcomponents.Dropdown {
		return webcomponents.NewDropdown(webcomponents.NewButton(label).AsSquare("ellipsis-horizontal"),
			webcomponents.NewMenu(csrf).AddLink("Open", "#", "external").AddAction("Remove from the workpod", devToastPath+"?kind=undo", "list-minus")).WithAlignEnd()
	}
	podMenu := func(pod string) *webcomponents.Dropdown {
		return webcomponents.NewDropdown(webcomponents.NewButton("Actions of "+pod).AsSquare("ellipsis-horizontal"),
			webcomponents.NewMenu(csrf).AddLink("Open", "#", "external").AddLink("Rename", "#", "edit").AddAction("Pin to the sidebar", devToastPath, "pin").
				AddSeparator().AddDanger("Delete workpod", devToastPath+"?kind=undo", "trash")).WithAlignEnd()
	}
	add := func(pod string) *webcomponents.Dropdown {
		return webcomponents.NewDropdown(webcomponents.NewButton("Add to "+pod).AsSquare("plus"),
			webcomponents.NewMenu(csrf).AddLink("A link", "#", "link").AddLink("A note", "#", "note").AddLink("A header", "#", "text")).WithAlignEnd()
	}
	line := func(id, kind, label, site string) webcomponents.WorkpodLine {
		return webcomponents.WorkpodLine{ID: name(id), Type: kind, Name: label, Href: "#item-" + id, Site: site, Actions: menu("Actions of " + label)}
	}
	focus := func() *webcomponents.WorkpodCard {
		return webcomponents.NewWorkpodCard(name("pod-focus"), "Focus", "#").WithColor("blue").WithCount("6 documents").AsPinned().
			WithAdd(add("Focus")).WithActions(podMenu("Focus")).
			AddGroup("Fantasy", "text").
			AddLine(line("f1", webcomponents.ItemLink, "The Road to Eldoria: medieval music for focus and calm", "youtube.com")).
			AddLine(line("f2", webcomponents.ItemLink, "The Old Dwarf Returns: music for reading", "youtube.com")).
			AddGroup("Rest", "text").
			AddLine(line("f3", webcomponents.ItemLink, "Relaxing jazz in a corner coffee shop", "youtube.com")).
			AddLine(line("f4", webcomponents.ItemNote, "What to put on for a long session", ""))
	}
	tools := func() *webcomponents.WorkpodCard {
		return webcomponents.NewWorkpodCard(name("pod-tools"), "Tools", "#").WithCount("2 documents").
			WithAdd(add("Tools")).WithActions(podMenu("Tools")).
			AddLine(line("t1", webcomponents.ItemLink, "T3 Chat: an AI assistant", "t3.chat")).
			AddLine(line("t2", webcomponents.ItemLink, "Excalidraw", "excalidraw.com"))
	}
	board := webcomponents.NewWorkspaceBoard(name("board"), "Work's workpods").Add(focus()).Add(tools()).
		Add(webcomponents.NewWorkpodCard(name("pod-later"), "Later", "#").WithColor("orange").WithCount("0 documents").
			WithAdd(add("Later")).WithActions(podMenu("Later")).WithEmpty("Nothing here yet. Add a link, a note or a header.")).
		Add(webcomponents.NewWorkpodCard(name("pod-reading"), "Reading list", "#").WithColor("green").WithCount("4 documents").AsFull().
			WithAdd(add("Reading list")).WithActions(podMenu("Reading list")).
			AddLine(line("r1", webcomponents.ItemLink, "Go 1.27 release notes", "go.dev")).
			AddLine(line("r2", webcomponents.ItemLink, "The Name of the Rose (1986)", "imdb.com")).
			AddLine(line("r3", webcomponents.ItemNote, "Questions for the accountant", "")).
			AddLine(line("r4", webcomponents.ItemLink, "SimpleBench", "simple-bench.com")))
	arranged := webcomponents.NewWorkspaceBoard(name("board-arranged"), "Studio's workpods").
		WithOrder(name("board-order"), devToastPath+"?kind=order", csrf).
		Add(webcomponents.NewWorkpodCard(name("pod-a"), "Inbox", "#").WithColor("gray").WithCount("1 document").WithActions(podMenu("Inbox")).
			AddLine(line("a1", webcomponents.ItemLink, "Excalidraw", "excalidraw.com"))).
		Add(webcomponents.NewWorkpodCard(name("pod-b"), "Launch", "#").WithColor("purple").WithCount("1 document").WithActions(podMenu("Launch")).
			AddLine(line("b1", webcomponents.ItemNote, "Release checklist", "")))
	// A board at each of the six widths, twelve columns to a line; two cards whose limit leaves lines out.
	widths := webcomponents.NewWorkspaceBoard(name("board-widths"), "Desk's workpods")
	for _, pod := range []struct {
		id, label, color, size string
		more                   int
	}{
		{"w1", "Inbox", "gray", webcomponents.CardQuarter, 0},
		{"w2", "Launch", "purple", webcomponents.CardQuarter, 0},
		{"w3", "Focus", "blue", webcomponents.CardHalf, 4},
		{"w4", "Reading", "green", webcomponents.CardThird, 0},
		{"w5", "Tools", "", webcomponents.CardTwoThirds, 0},
		{"w6", "Research", "teal", webcomponents.CardThreeQuarters, 2},
		{"w7", "Later", "orange", webcomponents.CardQuarter, 0},
	} {
		widths.Add(webcomponents.NewWorkpodCard(name("pod-"+pod.id), pod.label, "#").WithColor(pod.color).WithSize(pod.size).WithMore(pod.more).
			WithActions(podMenu(pod.label)).
			AddLine(line(pod.id+"a", webcomponents.ItemLink, "Excalidraw", "excalidraw.com")).
			AddLine(line(pod.id+"b", webcomponents.ItemNote, "Release checklist", "")))
	}
	list := webcomponents.NewWorkpodList(name("workpods"), "All workpods")
	for _, pod := range []struct{ id, label, color, meta, date string }{
		{"agents", "Agents", "teal", "19 documents | 1 tag | in 1 workspace", "13 March 2026"},
		{"ai-tools", "AI Tools", "", "17 documents | 0 tags | in 1 workspace", "24 November 2025"},
		{"backlog", "Backlog: commodity platform", "brown", "1 document | 0 tags | in 2 workspaces", "8 January 2026"},
	} {
		card := webcomponents.NewWorkpodCard(name("row-"+pod.id), pod.label, "#").WithColor(pod.color).WithMeta(pod.meta, pod.date).WithActions(podMenu(pod.label))
		if pod.id == "ai-tools" {
			card.AsPinned()
		}
		list.Add(card)
	}
	return []devGroup{
		{"Workspace board and workpod card", webcomponents.KindWorkspaceBoard, []devSample{
			{"A workspace's board: cards with their headers and lines, one with nothing in it, one across the board", board},
			{"Widths: a quarter, a third, a half, two thirds, three quarters; a card's limit says how many lines it leaves out", widths},
			{"Arranged: drag a card by its handle", arranged},
			{"All workpods: a row a workpod, its counts on one line", list},
			{"A workspace with no workpod", webcomponents.NewWorkspaceBoard(name("board-empty"), "Empty's workpods").
				WithEmpty(webcomponents.NewEmptyState("No workpods yet", "A workpod gathers links and notes for one piece of work.").WithIcon("workpod"))},
		}},
	}
}
