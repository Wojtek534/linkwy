package handlers

import (
	"net/http"
	"strings"
	"sync"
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
	selection *domain.DocumentFilter
	Creator   *webcomponents.Creator
	Toasts    []*webcomponents.Toast
	Search    *sourceSearch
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
	// Settings opens on its first tab. Keep the section name in the heading and Account on the tab.
	if view.Tabs != nil && view.Tabs.Label == "Settings" {
		if len(view.Tabs.Items) > 0 && view.Tabs.Items[0].Current && view.Heading.Title == view.Tabs.Items[0].Label {
			view.Heading.Title = view.Tabs.Label
		}
		view.Heading.AddAction(webcomponents.KindButton, webcomponents.NewButton("Keyboard shortcuts").WithHook("shortcuts", "open"))
	}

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
	toast := takeResult(ctx)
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
	if view.Pane || !sidebar.Admin {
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

// A short-lived receipt keeps private names and the Undo target out of bookmarks.
// Each redirect gets its own key so concurrent tabs cannot consume each other's result.
type receipt struct {
	owner   int
	expires time.Time
	toast   *webcomponents.Toast
}

var results = struct {
	sync.Mutex
	pending map[string]receipt
}{pending: make(map[string]receipt)}

func redirectToast(ctx echo.Context, back string, toast *webcomponents.Toast) error {
	key := uuid.NewString()
	now := time.Now()
	results.Lock()
	for id, r := range results.pending {
		if now.After(r.expires) || len(results.pending) >= 1024 {
			delete(results.pending, id)
		}
	}
	results.pending[key] = receipt{contextx.User(ctx).ID, now.Add(time.Minute), toast}
	results.Unlock()
	return ctx.Redirect(http.StatusSeeOther, param(back, "result", key))
}

func takeResult(ctx echo.Context) *webcomponents.Toast {
	key := ctx.QueryParam("result")
	if key == "" {
		return nil
	}
	results.Lock()
	defer results.Unlock()
	r, ok := results.pending[key]
	if !ok || r.owner != contextx.User(ctx).ID {
		return nil
	}
	delete(results.pending, key)
	if time.Now().After(r.expires) {
		return nil
	}
	return r.toast
}

func showResult(ctx echo.Context, back, message string) error {
	return redirectToast(ctx, back, webcomponents.NewToast(message))
}

func (s *shell) moved(ctx echo.Context, back string, kind domain.TrashKind, id uuid.UUID, children int) error {
	item, err := s.trash.GetDeleted(ctx.Request().Context(), contextx.User(ctx).ID, kind, id)
	if err != nil {
		return workpodError(err)
	}
	name := strings.ToUpper(string(kind)[:1]) + string(kind)[1:] + " “" + item.Name + "”"
	if children > 0 {
		name += " and " + nounCount(children, "subcatalog")
	}
	back = param(back, "item", "")
	undo := withBack(address(ctx, routenames.TrashRestore, string(kind), id), back)
	return redirectToast(ctx, back, webcomponents.NewToast(name+" moved to the Trash").WithAction("Undo", undo))
}
