package handlers

import (
	"cmp"
	"slices"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

const (
	sidebarID = "sidebar"
	// The ids of the two groups the bar at a phone's foot leads to.
	sidebarCatalogs   = sidebarID + "-catalogs"
	sidebarWorkspaces = sidebarID + "-workspaces"
	// sidebarTagsShown is how many tags the sidebar shows before Show n more.
	sidebarTagsShown = 8

	// The icon of each kind of place. An object's own icon, which may come from another pack, is printed
	// once icon packs fall back; until then every object of a kind shows its kind's.
	iconCatalog   = "catalog"
	iconTag       = "tag"
	iconWorkspace = "workspace"
	iconWorkpod   = "workpod"
	iconLink      = "link"
	iconNote      = "note"

	// What a workspace or a workpod is called while it has no name.
	untitledWorkspace = "Untitled workspace"
	untitledWorkpod   = "Untitled workpod"
)

// sidebar builds the app's sidebar for the request's user: the places, the catalogs' tree, the workspaces
// with their workpods, the tags, the filters and the foot, with the open page's place marked. A group with
// nothing in it is left out.
func (s *shell) sidebar(ctx echo.Context, lib *places) *webcomponents.Sidebar {
	here := currentAddress(ctx)
	place := func(id, label, href, icon string) webcomponents.SidebarItem {
		return webcomponents.SidebarItem{
			ID: id, Label: label, Href: href, Icon: icon, Current: href == here,
			SeparatorAfter: id == "place-dashboard" || id == "place-catalogs",
		}
	}
	libraryAddress := address(ctx, routenames.Library)
	sidebar := webcomponents.NewSidebar(sidebarID, paletteID).
		WithAdd(addMenu(ctx, webcomponents.NewButton("Add").WithVariant(webcomponents.ButtonAccent).WithIcon("plus").WithIconAfter("dropdown-arrow"))).
		AddPlace(place("place-dashboard", "Dashboard", address(ctx, routenames.Dashboard), "dashboard")).
		AddPlace(place("place-library", filterAll.title, libraryAddress, "book-open")).
		AddPlace(place("place-catalogs", titleCatalogs, address(ctx, routenames.LibraryCatalogs), iconCatalog)).
		AddPlace(place("place-used", titleUsed, address(ctx, routenames.LibraryUsed), "cron")).
		AddPlace(place("place-added", titleAdded, address(ctx, routenames.LibraryAdded), "calendar")).
		AddPlace(place("place-unsorted", "Unsorted", address(ctx, routenames.LibraryUnsorted), "stream"))

	if len(lib.pinned) > 0 {
		section := webcomponents.SidebarSection{ID: sidebarID + "-pinned", Title: "Pinned", Shown: 6}
		pins := slices.Clone(lib.pinned)
		slices.SortStableFunc(pins, func(a, b adapter.PinnedObject) int {
			if a.SidebarOrder == 0 && b.SidebarOrder != 0 {
				return 1
			}
			if b.SidebarOrder == 0 && a.SidebarOrder != 0 {
				return -1
			}
			return cmp.Compare(a.SidebarOrder, b.SidebarOrder)
		})
		for _, object := range pins {
			href := pinObjectAddress(ctx, object.Kind, object.UUID)
			section.Items = append(section.Items, webcomponents.SidebarItem{OrderID: object.PinUUID.String(), ID: "pinned-" + string(object.Kind) + "-" + object.UUID.String(), Label: named(object.Name, "Untitled "+string(object.Kind)), Href: href, Icon: s.icons.Object(ctx, object.Icon, string(object.Kind)), Color: object.Color})
		}
		sidebar.AddSection(orderedSection(ctx, section, routenames.PinOrder))
	}
	if catalogs := s.catalogItems(ctx, lib.catalogs, here); len(catalogs) > 0 {
		sidebar.AddSection(orderedSection(ctx, webcomponents.SidebarSection{ID: sidebarCatalogs, Title: "Catalogs", Tree: true, Items: catalogs}, routenames.CatalogOrder))
	}
	workspaces := workspaceItems(ctx, lib.workspaces, here)
	workspaces = append(workspaces, place("place-workpods", titleWorkpods, address(ctx, routenames.Workpods), iconWorkpod))
	section := webcomponents.SidebarSection{ID: sidebarWorkspaces, Title: "Workspaces", Tree: true, Items: workspaces}
	if len(lib.workspaces) > 1 {
		section.Order = &webcomponents.TableOrder{ID: "sidebar-order", Action: withBack(address(ctx, routenames.WorkspaceOrder), cleanPlace(ctx)), CSRF: contextx.CSRFToken(ctx)}
		for i, board := range lib.workspaces {
			section.Items[i].OrderID = board.UUID.String()
		}
	}
	sidebar.AddSection(section)
	if tags := s.tagItems(ctx, lib.tags, here); len(tags) > 0 {
		sidebar.AddSection(orderedSection(ctx, webcomponents.SidebarSection{ID: sidebarID + "-tags", Title: "Tags", Shown: sidebarTagsShown, Items: tags}, routenames.TagOrder))
	}
	filters := webcomponents.SidebarSection{ID: sidebarID + "-filters", Title: "Filters"}
	for _, filter := range libraryFilters {
		if filter != filterAll {
			filters.Items = append(filters.Items, place("filter-"+filter.id, filter.title, filter.address(libraryAddress), filter.icon))
		}
	}
	filters.Items = append(filters.Items, place("filter-trash", "Trash", address(ctx, routenames.LibraryTrash), "trash"))
	sidebar.AddSection(filters)

	return s.sidebarFoot(ctx, sidebar)
}

func orderedSection(ctx echo.Context, section webcomponents.SidebarSection, route string) webcomponents.SidebarSection {
	if len(section.Items) > 1 {
		section.Order = &webcomponents.TableOrder{ID: section.ID + "-order", Action: withBack(address(ctx, route), cleanPlace(ctx)), CSRF: contextx.CSRFToken(ctx)}
	} else if len(section.Items) == 1 {
		section.Items[0].OrderID = ""
	}
	return section
}

func (s *shell) sidebarFoot(ctx echo.Context, sidebar *webcomponents.Sidebar) *webcomponents.Sidebar {
	settings := webcomponents.NewLink("Settings", address(ctx, routenames.SettingsAccount)).WithIcon("setting")
	if inSettings(ctx) {
		settings.AsCurrent()
	}
	var admin *webcomponents.Link
	if owner := contextx.User(ctx); !sidebar.Admin && owner != nil && owner.UserRole == domain.UserRoleAdmin {
		admin = webcomponents.NewLink("Admin", address(ctx, routenames.AdminTasks)).WithIcon("king")
	}
	var account *webcomponents.Dropdown
	if logout := address(ctx, routenames.SignOut); logout != "" {
		menu := webcomponents.NewMenu(contextx.CSRFToken(ctx)).AddAction("Sign out", logout, "logout")
		account = webcomponents.NewDropdown(webcomponents.NewButton("Your account").AsSquare("profile"), menu).WithAlignEnd()
	}
	return sidebar.WithFoot(settings, admin, s.modeControl(ctx), account)
}

// adminSidebar builds the admin area's sidebar: Back to the app, then the area's pages in their groups, with
// the open one marked. A page a desktop does not have is left out, and its group with it.
func (s *shell) adminSidebar(ctx echo.Context) *webcomponents.Sidebar {
	here := ctx.Request().URL.Path
	sidebar := webcomponents.NewAdminSidebar(sidebarID, address(ctx, routenames.Library))
	for _, group := range adminGroups {
		section := webcomponents.SidebarSection{Title: group}
		for _, p := range adminPages {
			if p.group == group && p.stands(s.edition) {
				href := address(ctx, p.name)
				section.Items = append(section.Items, webcomponents.SidebarItem{ID: "admin-" + p.id, Label: p.label, Href: href, Icon: p.icon, Current: href == here || strings.HasPrefix(here, href+"/")})
			}
		}
		if len(section.Items) > 0 {
			sidebar.AddSection(section)
		}
	}
	return s.sidebarFoot(ctx, sidebar)
}

// bottomBar links to the catalog index and opens the workspace tree in the drawer.
func bottomBar(ctx echo.Context, sidebar *webcomponents.Sidebar) *webcomponents.BottomBar {
	here := ctx.Request().URL.Path
	library, dashboard := address(ctx, routenames.Library), address(ctx, routenames.Dashboard)
	catalogs := address(ctx, routenames.LibraryCatalogs)
	inCatalogs := here == catalogs || strings.HasPrefix(here, catalogs+"/")
	group := func(id string) string {
		for _, section := range sidebar.Sections {
			if section.ID == id {
				return "#" + id
			}
		}
		return "#" + sidebar.ID
	}
	return webcomponents.NewBottomBar("Phone navigation", addMenu(ctx, webcomponents.NewButton("Add").WithVariant(webcomponents.ButtonAccent).AsSquare("plus"))).
		AddStart(webcomponents.BottomItem{Label: "Library", Href: library, Icon: "book-open", Current: !inCatalogs && (here == library || strings.HasPrefix(here, library+"/"))}).
		AddStart(webcomponents.BottomItem{Label: "Dashboard", Href: dashboard, Icon: "dashboard", Current: here == dashboard}).
		AddEnd(webcomponents.BottomItem{Label: "Catalogs", Href: catalogs, Icon: iconCatalog, Current: inCatalogs}).
		AddEnd(webcomponents.BottomItem{Label: "Workspaces", Href: group(sidebarWorkspaces), Icon: iconWorkspace})
}

// catalogItems returns the catalogs as the sidebar's tree: each root with the catalogs under it, in the order
// they were listed in. A catalog whose parent is not among them stands as a root, so none is hidden.
func (s *shell) catalogItems(ctx echo.Context, catalogs []*ent.Catalog, here string) []webcomponents.SidebarItem {
	listed := make(map[int]bool, len(catalogs))
	for _, catalog := range catalogs {
		listed[catalog.ID] = true
	}
	children := map[int][]*ent.Catalog{}
	var roots []*ent.Catalog
	for _, catalog := range catalogs {
		if parent := catalog.ParentCatalogID; parent != nil && listed[*parent] {
			children[*parent] = append(children[*parent], catalog)
		} else {
			roots = append(roots, catalog)
		}
	}
	var item func(catalog *ent.Catalog) webcomponents.SidebarItem
	item = func(catalog *ent.Catalog) webcomponents.SidebarItem {
		href := address(ctx, routenames.LibraryCatalog, catalog.UUID)
		out := webcomponents.SidebarItem{ID: "catalog-" + catalog.UUID.String(), Label: catalog.Name, Href: href, Icon: s.icons.Object(ctx, catalog.Icon, iconCatalog), Color: string(catalog.Color), Current: href == here}
		for _, child := range children[catalog.ID] {
			out.Children = append(out.Children, item(child))
		}
		return out
	}
	items := make([]webcomponents.SidebarItem, 0, len(roots))
	for _, root := range roots {
		entry := item(root)
		entry.OrderID = root.UUID.String()
		items = append(items, entry)
	}
	return items
}

// workspaceItems returns the workspaces as the sidebar's tree, each with the workpods on its board.
func workspaceItems(ctx echo.Context, workspaces []*ent.Workspace, here string) []webcomponents.SidebarItem {
	items := make([]webcomponents.SidebarItem, 0, len(workspaces)+1)
	for _, workspace := range workspaces {
		id := "workspace-" + workspace.UUID.String()
		href := address(ctx, routenames.Workspace, workspace.UUID)
		item := webcomponents.SidebarItem{ID: id, Label: named(workspace.Name, untitledWorkspace), Href: href, Icon: iconWorkspace, Color: string(workspace.Color), Current: href == here}
		for _, card := range workspace.Edges.WorkpodLinks {
			workpod := card.Edges.Workpod
			if workpod == nil {
				continue
			}
			childHref := address(ctx, routenames.Workpod, workpod.UUID)
			item.Children = append(item.Children, webcomponents.SidebarItem{
				ID: id + "-workpod-" + workpod.UUID.String(), Label: named(workpod.Name, untitledWorkpod), Href: childHref,
				Icon: iconWorkpod, Color: string(workpod.Color), Current: childHref == here,
			})
		}
		items = append(items, item)
	}
	return items
}

// tagItems returns the tags in their saved order.
func (s *shell) tagItems(ctx echo.Context, tags []*ent.Tag, here string) []webcomponents.SidebarItem {
	items := make([]webcomponents.SidebarItem, 0, len(tags))
	for _, tag := range tags {
		href := address(ctx, routenames.LibraryTag, tag.UUID)
		items = append(items, webcomponents.SidebarItem{OrderID: tag.UUID.String(), ID: "tag-" + tag.UUID.String(), Label: tag.Name, Href: href, Icon: s.icons.Object(ctx, tag.Icon, iconTag), Color: string(tag.Color), Current: href == here})
	}
	return items
}

// named returns the name, or the fallback where the object has none yet.
func named(name, fallback string) string {
	if name == "" {
		return fallback
	}
	return name
}

// modeControl builds the Mode control of a sidebar's foot, on the account's mode, with the address a choice
// is kept at.
func (s *shell) modeControl(ctx echo.Context) *webcomponents.ModeControl {
	return webcomponents.NewModeControl(sidebarID+"-mode", s.look.of(ctx).Mode).
		AsCompact().
		WithSave(address(ctx, routenames.SettingsAppearanceMode), contextx.CSRFToken(ctx))
}
