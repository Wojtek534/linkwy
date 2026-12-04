// Package page holds the page a handler fills and the renderer prints: its layout, its template, its title and
// its content, with what the request brought along.
package page

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/contextx"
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
