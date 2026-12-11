// Package page holds the page a handler fills and the renderer prints: its layout, its template, its title and
// its content, with what the request brought along.
package page

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// The layouts a page can stand in, by their template's name.
const (
	// LayoutBare is the frame of a page that stands alone: a notice, an error.
	LayoutBare = "layouts/bare"
	// LayoutDev is the frame of a development page, with every script a page of the app loads.
	LayoutDev = "layouts/dev"
	// LayoutApp is the frame of a page of the app: the sidebar beside it and the line of links under it.
	LayoutApp = "layouts/app"
)

// headerHTMX is the header htmx sends with a request of its own.
const headerHTMX = "HX-Request"

// Frame is what a page of the app stands in.
type Frame struct {
	// Palette is the global search dialog on every app page.
	Palette *webcomponents.Palette
	// Sidebar is the column of places beside the page: the app's, or the admin area's. At phone width it is
	// a drawer.
	Sidebar *webcomponents.Sidebar
	// Tabs is the bar of the places and notes open in the window, over the main area; the admin area has none.
	Tabs *webcomponents.TabBar
	// Pane is the id of the detail pane's column beside a page that lists links and notes; a page that
	// lists none has no pane.
	Pane string
	// Bar is the bar at the foot of a phone's screen; the admin area has none.
	Bar *webcomponents.BottomBar
	// Footer are the links of the line under the page.
	Footer []*webcomponents.Link
	// Year is the year that line's copyright names.
	Year int
}

// The classes <html> carries, which the tokens of each mode stand under.
const (
	classLight = "theme-light"
	classDark  = "theme-dark"
	modeDark   = "dark"
)

// Look is how a page is shown to its user: the mode, and the stylesheets laid over the app's own. A page
// for nobody has the zero Look: Linkwy Light until its script reads the browser's own choice.
type Look struct {
	// Mode is the account's mode — system, light or dark — or empty where the page is for nobody.
	Mode string
	// Note is the account’s four note display choices.
	Note domain.NoteDisplay
	// Stylesheets are the addresses linked after the app's stylesheet, in the order they apply: the theme's,
	// the quick settings', then each snippet switched on.
	Stylesheets []string
	// Extra are the addresses of stylesheets this page alone links, after those: the swatches of the
	// installed themes, on a page that shows them.
	Extra []string
	// Stamp changes whenever one of the stylesheets does.
	Stamp string
	// Watch is the address a page asks for the stamp again, on the desktop, where a file may change under it.
	Watch string
}

// Class returns the class <html> is printed with: the dark theme's for an account set dark, the light
// theme's for every other, which the page's script corrects where the account follows the device.
func (l Look) Class() string {
	if l.Mode == modeDark {
		return classDark
	}
	return classLight
}

// Page is one answer in HTML.
type Page struct {
	// Layout is the frame the page stands in.
	Layout string
	// Name is the page's template, as pages/home.
	Name string
	// Title is the page's title, which its heading and the browser's tab share.
	Title string
	// StatusCode is the status the page is sent with.
	StatusCode int
	// Data is what the page's own template prints.
	Data any
	// Frame is what the app's layout prints around the page; a page in another layout has none.
	Frame *Frame
	// Look is the mode and the stylesheets the page is shown in.
	Look Look
	// User is who the page is for, or nil where nobody is signed in.
	User *ent.User
	// RequestID is the request's identifier, which an error page shows.
	RequestID string
	// Nonce is what a script element must carry to run under the page's content security policy.
	Nonce string
	// Toasts are the short words on what just happened that the page is printed with.
	Toasts []*webcomponents.Toast
	// CSRF is the request's forgery token, which every form of the page sends back.
	CSRF string
	// IsHTMX says the request came from htmx, which wants the content alone, without its layout.
	IsHTMX bool
}

// New returns a page for the request, in the bare layout and with status 200, carrying what the middleware
// recorded: the user, the request's identifier and the nonce.
func New(ctx echo.Context) Page {
	return Page{
		Layout:     LayoutBare,
		StatusCode: http.StatusOK,
		User:       contextx.User(ctx),
		RequestID:  contextx.RequestID(ctx),
		Nonce:      contextx.Nonce(ctx),
		CSRF:       contextx.CSRFToken(ctx),
		IsHTMX:     ctx.Request().Header.Get(headerHTMX) == "true",
	}
}
