package handlers

import (
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// devSearchPath is the address the sample palettes send what is typed to.
const devSearchPath = "/dev/components/search"

// devCatalogTree are the sample catalogs: the sidebar's tree and the search's third kind.
var devCatalogTree = []webcomponents.SidebarItem{
	{ID: "articles", Label: "Articles", Href: "#", Icon: "catalog", Color: "purple", Count: "5"},
	{ID: "go", Label: "Go", Href: "#", Icon: "catalog", Color: "teal", Count: "41", Children: []webcomponents.SidebarItem{
		{ID: "go-talks", Label: "Talks", Href: "#", Icon: "catalog", Color: "teal", Count: "9"},
		{ID: "go-tools", Label: "Tools", Href: "#", Icon: "catalog", Color: "teal", Count: "12"},
	}},
	{ID: "movies", Label: "Movies", Href: "#", Icon: "catalog", Color: "red", Count: "75", Children: []webcomponents.SidebarItem{
		{ID: "movies-documentaries", Label: "Documentaries", Href: "#", Icon: "catalog", Color: "red", Count: "18", Current: true},
	}},
	{ID: "reading", Label: "Reading", Href: "#", Icon: "catalog", Color: "blue", Count: "112"},
}

// Search answers a sample palette with the sample items and catalogs whose names hold what was typed.
func (h *Dev) Search(ctx echo.Context) error {
	typed := strings.ToLower(strings.TrimSpace(ctx.QueryParam("q")))
	results := webcomponents.PaletteResults{Empty: "Nothing matches “" + strings.TrimSpace(ctx.QueryParam("q")) + "”."}
	if typed == "" {
		results.Empty = "Type a word of a name, a description or an address."
	}
	groups := map[string]*webcomponents.PaletteGroup{
		webcomponents.ItemLink: {ID: "search-links", Title: "Links"},
		webcomponents.ItemNote: {ID: "search-notes", Title: "Notes"},
	}
	catalogs := &webcomponents.PaletteGroup{ID: "search-catalogs", Title: "Catalogs"}
	for _, item := range devItems {
		if typed != "" && strings.Contains(strings.ToLower(item.Name+" "+item.Description+" "+item.Site), typed) {
			icon, meta := "link", item.Site
			if item.Kind == webcomponents.ItemNote {
				icon, meta = "note", item.Date
			}
			group := groups[item.Kind]
			group.Items = append(group.Items, webcomponents.PaletteResult{ID: "search-" + item.ID, Label: item.Name, Href: "#item-" + item.ID, Icon: icon, Meta: meta})
		}
	}
	for _, catalog := range devCatalogTree {
		if typed != "" && strings.Contains(strings.ToLower(catalog.Label), typed) {
			catalogs.Items = append(catalogs.Items, webcomponents.PaletteResult{ID: "search-catalog-" + catalog.ID, Label: catalog.Label, Href: catalog.Href, Icon: "catalog", Color: catalog.Color, Meta: catalog.Count + " items"})
		}
	}
	for _, group := range []*webcomponents.PaletteGroup{groups[webcomponents.ItemLink], groups[webcomponents.ItemNote], catalogs} {
		if len(group.Items) > 0 {
			results.Groups = append(results.Groups, *group)
		}
	}
	if err := h.renderer.RenderPart(ctx, "palette-results", results); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}

// newDevAddMenu builds the menu of the things to make: the sidebar's Add and the bottom bar's.
func newDevAddMenu(trigger *webcomponents.Button, csrf string) *webcomponents.Dropdown {
	return webcomponents.NewDropdown(trigger, webcomponents.NewMenu(csrf).
		AddLink("New link", "#", "link").AddLink("New note", "#", "note").AddLink("New catalog", "#", "catalog").
		AddLink("New workpod", "#", "workpod").AddLink("New workspace", "#", "workspace").AddSeparator().AddLink("Import", "#", "import"))
}

// newDevShell builds one mode's samples of the shell's parts: the two sidebars, the bottom bar, the search
// palette, the mode control, the clipboard and the colour picker. The mode ends every id.
func newDevShell(mode, csrf string) []devGroup {
	name := func(id string) string { return id + "-" + mode }
	var withMode func(items []webcomponents.SidebarItem) []webcomponents.SidebarItem
	withMode = func(items []webcomponents.SidebarItem) []webcomponents.SidebarItem {
		out := make([]webcomponents.SidebarItem, len(items))
		for i, item := range items {
			item.ID = name(item.ID)
			item.Children = withMode(item.Children)
			out[i] = item
		}
		return out
	}
	tags := []webcomponents.SidebarItem{}
	for _, tag := range []struct{ label, color string }{{"Linkwy", "black"}, {"Reading", "blue"}, {"Travel", "orange"}, {"Finance", "green"}, {"Health", "pink"}} {
		tags = append(tags, webcomponents.SidebarItem{ID: name("tag-" + strings.ToLower(tag.label)), Label: tag.label, Href: "#", Icon: "tag", Color: tag.color})
	}
	palette := webcomponents.NewPalette(name("palette"), devSearchPath)
	sidebar := webcomponents.NewSidebar(name("sidebar"), palette.ID).
		WithAdd(newDevAddMenu(webcomponents.NewButton("Add").WithVariant(webcomponents.ButtonAccent).WithIcon("plus").WithIconAfter("dropdown-arrow"), csrf)).
		AddPlace(webcomponents.SidebarItem{ID: name("dashboard"), Label: "Dashboard", Href: "#", Icon: "dashboard"}).
		AddPlace(webcomponents.SidebarItem{ID: name("all"), Label: "All items", Href: "#", Count: "650"}).
		AddPlace(webcomponents.SidebarItem{ID: name("unsorted"), Label: "Unsorted", Href: "#", Icon: "stream", Count: "424"}).
		AddSection(webcomponents.SidebarSection{Title: "Catalogs", Add: webcomponents.NewLink("New catalog", "#"), Tree: true, Items: withMode(devCatalogTree)}).
		AddSection(webcomponents.SidebarSection{Title: "Tags", Shown: 3, Items: tags}).
		AddSection(webcomponents.SidebarSection{Title: "Filters", Items: []webcomponents.SidebarItem{
			{ID: name("links"), Label: "Links", Href: "#", Icon: "link", Count: "605"},
			{ID: name("notes"), Label: "Notes", Href: "#", Icon: "note", Count: "45"},
			{ID: name("trash"), Label: "Trash", Href: "#", Icon: "trash"},
		}}).
		WithFoot(webcomponents.NewLink("Settings", "#").WithIcon("setting"), webcomponents.NewModeControl(name("sidebar-mode"), webcomponents.ModeSystem).AsCompact(),
			webcomponents.NewDropdown(webcomponents.NewButton("Your account").AsSquare("profile"),
				webcomponents.NewMenu(csrf).AddLink("Settings", "#", "setting").AddLink("Admin", "#", "king").AddSeparator().AddAction("Log out", devToastPath, "logout")).WithAlignEnd())
	admin := webcomponents.NewAdminSidebar(name("admin-sidebar"), "#").
		AddSection(webcomponents.SidebarSection{Title: "People", Items: []webcomponents.SidebarItem{{ID: name("admin-users"), Label: "Users", Href: "#", Icon: "users"}}}).
		AddSection(webcomponents.SidebarSection{Title: "Content", Items: []webcomponents.SidebarItem{{ID: name("admin-trusted"), Label: "Trusted domains", Href: "#", Icon: "globe"}}}).
		AddSection(webcomponents.SidebarSection{Title: "System", Items: []webcomponents.SidebarItem{{ID: name("admin-tasks"), Label: "Tasks", Href: "#", Icon: "cron", Current: true}}})
	return append([]devGroup{
		{"Dividers", "divider", []devSample{
			{"Across", webcomponents.NewDivider(name("divider-across"), "Sample width", "across", name("divider-across-region"), "--divider-size", name("lw-dev-width"), 120, 400, 248)},
			{"Down", webcomponents.NewDivider(name("divider-down"), "Sample height", "down", name("divider-down-region"), "--divider-size", name("lw-dev-height"), 80, 320, 160)},
		}},
		{"Title bar", webcomponents.KindTitleBar, []devSample{
			{"The app's: the drawer's button at phone width, the mark, the search with its shortcut, Add", sidebar},
			{"The admin area's: the mark with its badge, no search and no Add", admin},
		}},
		{"Sidebar", webcomponents.KindSidebar, []devSample{
			{"The app's: the places, a tree with the open page's level open, three tags then Show 2 more, the foot", sidebar},
			{"The admin area's: Back to the app first, its groups, no Add", admin},
		}},
		{"Bottom bar", webcomponents.KindBottomBar, []devSample{
			{"A phone's places around the round Add; the layout holds it to the foot below 768 px", webcomponents.NewBottomBar("Main", newDevAddMenu(webcomponents.NewButton("Add").WithVariant(webcomponents.ButtonAccent).AsSquare("plus"), csrf)).
				AddStart(webcomponents.BottomItem{Label: "Library", Href: "#", Icon: "book", Current: true}).AddStart(webcomponents.BottomItem{Label: "Dashboard", Href: "#", Icon: "dashboard"}).
				AddEnd(webcomponents.BottomItem{Label: "Catalogs", Href: "#", Icon: "catalog"}).AddEnd(webcomponents.BottomItem{Label: "Workspaces", Href: "#", Icon: "workspace"})},
		}},
		{"Search palette", "palettesample", []devSample{
			{"Opened by this button, the sidebar's search, or ⌘K and Ctrl+K; type go, rose or movies", palette},
		}},
		{"Mode control", webcomponents.KindModeControl, []devSample{
			{"With its words; the choice applies to this page and stays in the browser", webcomponents.NewModeControl(name("mode"), webcomponents.ModeSystem)},
			{"As thumbnails, on the Appearance page: a form of its own, which the script sends at once and its button sends with no script", webcomponents.NewModeControl(name("mode-thumbnails"), webcomponents.ModeDark).AsThumbnails().WithSave(devToastPath, csrf)},
		}},
		{"Swatch", webcomponents.KindSwatch, []devSample{
			{"A theme with no colours of its own in the stylesheet of swatches: the page's", webcomponents.NewSwatch("Linkwy")},
		}},
		{"Theme select", webcomponents.KindThemeSelect, []devSample{
			{"The theme in use on the button; each entry of the list a form that saves on a press, the one in use checked", webcomponents.NewThemeSelect(name("theme"), "Theme", devToastPath, "theme", csrf).
				Add("Linkwy", true).Add("Catppuccin Latte", false).Add("Nord", false).Add("Rosé Pine Moon", false).Add("Night", false).
				WithHelp("5 installed: Linkwy, 3 that ship with it and 1 of your own.").WithManage("Manage themes", "#themes")},
		}},
		{"Clipboard", webcomponents.KindClipboard, []devSample{
			{"A value shown beside the button that copies it", webcomponents.NewClipboard("Copy the key", "lw_dev_7Kq2NfX9mB4pR8sT").WithValueShown()},
			{"The button alone", webcomponents.NewClipboard("Copy the address", "https://go.dev/doc/go1.27")},
		}},
		{"Colour picker", webcomponents.KindColorPicker, []devSample{
			{"The thirteen colours, Teal chosen", webcomponents.NewColorPicker(name("color"), "color", "Colour", "teal")},
		}},
	}, newDevWork(mode, csrf)...)
}
