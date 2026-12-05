package handlers

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/adapter"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/page"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

const (
	pagePlace = "pages/place"
	// siteAddress is Linkwy's own site, which the mark and the line under every page lead to.
	siteAddress = "https://linkwy.com"
	// paramUUID is the part of an address that names one object.
	paramUUID = "uuid"
	// libraryID is the id of a page's list of links and notes, and paneID of the detail pane's column beside
	// it; the region an item is opened in takes the column's id and paneRegion.
	libraryID  = "library"
	paneID     = "pane"
	paneRegion = "-region"
	// tabBarID is the id of the bar of the open tabs over the page.
	tabBarID = "tabbar"
)

// tabIcons are the icons a page's heading may carry, which its tab in the tab bar carries too.
var tabIcons = []string{iconCatalog, iconTag, iconWorkspace, iconWorkpod, iconLink, iconNote}

// footerPages are the site's pages the line under every page links, in the line's order.
var footerPages = []struct{ label, path string }{
	{label: "About", path: "/about"},
	{label: "Contact", path: "/contact"},
	{label: "Disclaimer", path: "/disclaimer"},
	{label: "Terms of Service", path: "/terms"},
	{label: "Privacy Policy", path: "/privacy"},
}

// shell builds what every page of the app stands in — the sidebar with its user's places, the line under the
// page — and prints a place in it.
type shell struct {
	trash    adapter.TrashRepository
	pins     adapter.PinRepository
	renderer *services.Renderer
	places   adapter.PlaceRepository
	edition  domain.Edition
	look     *look
	icons    *services.IconPacks
}

// places is what one request reads of its user's library: what the sidebar lists.
type places struct {
	dashboard  []domain.DashboardGroup
	pinned     []adapter.PinnedObject
	catalogs   []*ent.Catalog
	workspaces []*ent.Workspace
	tags       []*ent.Tag
}

// placeView is what the page of a place prints: the head that names it, the tabs of its views where it has
// more than one, and its body. A place that lists links and notes has the detail pane's column beside it.
type placeView struct {
	Creator *webcomponents.Creator
	Toasts  []*webcomponents.Toast
	Search  *sourceSearch
	// Note is the Note component on its dedicated page, which supplies its own H1.
	Note    *webcomponents.Note
	Heading *webcomponents.Heading
	Tabs    *webcomponents.Tabs
	Body    []webcomponents.Part
	Pane    bool
	// Swatches says the page shows themes by their swatches, and links the stylesheet that colours them.
	Swatches bool
	// status is the status the page is sent with where it is not 200.
	status      int
	objectIcons []string
}

// newShell returns the shell on what the container holds.
func newShell(c *services.Container) *shell {
	return &shell{trash: c.Repository.TrashRepository, pins: c.Repository.PinRepository, renderer: c.Renderer, places: c.Repository.PlaceRepository, edition: c.Config.Edition, look: newLook(c), icons: c.IconPacks}
}

// newEmptyPlace returns a place under its head whose body says what belongs here.
func newEmptyPlace(heading *webcomponents.Heading, title, text string) placeView {
	return placeView{Heading: heading, Body: []webcomponents.Part{
		{Kind: webcomponents.KindEmptyState, Component: webcomponents.NewEmptyState(title, text)},
	}}
}

// newLibraryPlaceOf returns a place under its head that lists the links and notes of a source: the bar that
// sets the list's display mode and shows the detail pane, then the list, which with nothing in it says what
// the empty state given says. The source's name is what the browser keeps the list's mode by.
func newLibraryPlaceOf(heading *webcomponents.Heading, source string, empty *webcomponents.EmptyState) placeView {
	list := webcomponents.NewLibrary(libraryID, heading.Title).
		WithSource(source).
		WithPane("#" + paneID + paneRegion).
		WithEmpty(empty)
	bar := webcomponents.NewLibraryBar(libraryID+"-bar", libraryID).WithPane(paneID)
	return placeView{Heading: heading, Pane: true, Body: []webcomponents.Part{
		{Kind: webcomponents.KindLibraryBar, Component: bar},
		{Kind: webcomponents.KindLibrary, Component: list},
	}}
}

// address returns the address of the route of that name, with the parameters put in its path in their order.
func address(ctx echo.Context, name string, params ...any) string {
	return ctx.Echo().Reverse(name, params...)
}

// objectUUID returns the UUID the request's address names; an address that names none finds nothing.
func objectUUID(ctx echo.Context, resource string) (uuid.UUID, error) {
	id, err := uuid.Parse(ctx.Param(paramUUID))
	if err != nil {
		return uuid.Nil, domain.NewNotFoundError(resource)
	}
	return id, nil
}

// load reads what the sidebar lists of the request's user.
func (s *shell) load(ctx echo.Context) (*places, error) {
	owner := contextx.User(ctx)
	if owner == nil {
		return nil, domain.NewAuthenticationError("Please sign in to continue.")
	}
	var (
		lib places
		err error
	)
	if lib.catalogs, err = s.places.ListCatalogs(ctx.Request().Context(), owner.ID); err != nil {
		return nil, domain.NewDatabaseError(err)
	}
	if lib.workspaces, err = s.places.ListWorkspaces(ctx.Request().Context(), owner.ID); err != nil {
		return nil, domain.NewDatabaseError(err)
	}
	if lib.tags, err = s.places.ListTags(ctx.Request().Context(), owner.ID); err != nil {
		return nil, domain.NewDatabaseError(err)
	}
	groups, err := s.pins.GetDashboard(ctx.Request().Context(), owner.ID)
	if err != nil {
		return nil, workpodError(err)
	}

	lib.dashboard = groups
	states, err := s.pins.PinStates(ctx.Request().Context(), owner.ID)
	if err != nil {
		return nil, workpodError(err)
	}
	for _, g := range groups {
		if !g.Visible || g.Kind == domain.PinTypeLink || g.Kind == domain.PinTypeNote {
			continue
		}
		objects, err := s.pins.ListPinned(ctx.Request().Context(), owner.ID, g.Kind)
		if err != nil {
			return nil, workpodError(err)
		}
		lib.pinned = append(lib.pinned, objects...)
	}
	ctx.Set(requestPins, states)

	return &lib, nil
}

// render prints a place of the library beside the sidebar that lists the user's places, under the bar of the
// open tabs, with the bar a phone shows at its foot.
func (s *shell) render(ctx echo.Context, lib *places, view placeView) error {
	for _, record := range lib.catalogs {
		view.objectIcons = append(view.objectIcons, s.icons.Object(ctx, record.Icon, iconCatalog))
	}
	for _, record := range lib.tags {
		view.objectIcons = append(view.objectIcons, s.icons.Object(ctx, record.Icon, iconTag))
	}
	sidebar := s.sidebar(ctx, lib).WithTabs(tabBarID)
	return s.print(ctx, view, sidebar, bottomBar(ctx, sidebar))
}

// renderStatus prints a place as render does, with the status given: a form that came back with something
// wrong in it is sent as unprocessable.
func (s *shell) renderStatus(ctx echo.Context, lib *places, view placeView, status int) error {
	view.status = status
	return s.render(ctx, lib, view)
}

// tabBar returns the bar of the open tabs over a place, which names the place as its tab shows it; a new tab
// opens on All items.
func tabBar(ctx echo.Context, heading *webcomponents.Heading) *webcomponents.TabBar {
	current := webcomponents.OpenTab{Title: heading.Title, Icon: heading.Icon, Color: heading.Color}
	return webcomponents.NewTabBar(tabBarID, current, tabIcons).WithNew(webcomponents.NewLink("New tab", address(ctx, routenames.Library)))
}

// renderAdmin prints a place of the admin area beside the admin area's own sidebar, which is its one way
// around: it has no bar at a phone's foot.
func (s *shell) renderAdmin(ctx echo.Context, view placeView) error {
	return s.print(ctx, view, s.adminSidebar(ctx), nil)
}

// print sends the place in the app's layout, under the title its head carries.
func (s *shell) print(ctx echo.Context, view placeView, sidebar *webcomponents.Sidebar, bar *webcomponents.BottomBar) error {
	p := page.New(ctx)
	p.Layout = page.LayoutApp
	p.Name = pagePlace
	if view.Note != nil {
		p.Name = "pages/note"
	}
	p.Title = view.Heading.Title
	p.Data = view
	p.Look = s.look.of(ctx)
	p.Toasts = append(p.Toasts, view.Toasts...)
	toast, err := s.deletionToast(ctx)
	if err != nil {
		return err
	}
	if toast != nil {
		p.Toasts = append(p.Toasts, toast)
	}

	if view.Swatches {
		p.Look.Extra = append(p.Look.Extra, s.look.swatchesAddress(ctx))
	}
	if view.status != 0 {
		p.StatusCode = view.status
	}
	p.Frame = &page.Frame{Sidebar: sidebar, Bar: bar, Year: time.Now().Year(), Palette: webcomponents.NewPalette(paletteID, address(ctx, routenames.Search))}
	if sidebar.Tabs != "" {
		p.Frame.Tabs = tabBar(ctx, view.Heading)
		p.Frame.Tabs.WithIcons(view.objectIcons...)
	}
	if view.Pane {
		p.Frame.Pane = paneID
	}
	for _, link := range footerPages {
		p.Frame.Footer = append(p.Frame.Footer, webcomponents.NewLink(link.label, siteAddress+link.path).AsExternal())
	}
	if err := s.renderer.RenderPage(ctx, p); err != nil {
		return domain.NewInternalError(err)
	}
	return nil
}

// currentAddress returns the request's address as the sidebar writes a place's: its path, and under All items
// the filter its query names.
func currentAddress(ctx echo.Context) string {
	path := ctx.Request().URL.Path
	if path != address(ctx, routenames.Library) {
		return path
	}
	filter, ok := filterOf(ctx.QueryParams())
	if !ok {
		return path
	}
	return filter.address(path)
}

// inSettings reports whether the request is for a page of Settings.
func inSettings(ctx echo.Context) bool {
	return strings.HasPrefix(ctx.Request().URL.Path, address(ctx, routenames.Settings)+"/")
}

func (s *shell) deletionToast(ctx echo.Context) (*webcomponents.Toast, error) {
	parts := strings.SplitN(ctx.QueryParam("deleted"), ".", 2)
	if len(parts) != 2 {
		return nil, nil
	}
	kind := domain.TrashKind(parts[0])
	id, err := uuid.Parse(parts[1])
	if err != nil || !kind.IsValid() {
		return nil, nil
	}
	_, err = s.trash.GetDeleted(ctx.Request().Context(), contextx.User(ctx).ID, kind, id)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, domain.NewDatabaseError(err)
	}
	return webcomponents.NewToast("Deleted").WithVariant(webcomponents.ToastInfo).WithAction("Undo", address(ctx, routenames.TrashRestore, string(kind), id)), nil
}
