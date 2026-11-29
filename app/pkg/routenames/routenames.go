// Package routenames names every route of the program, so that a template or a redirect asks for a route by its
// name and never writes its path.
package routenames

// The routes of the bare program, before the library's screens are built.
const (
	// Home is the program's first page.
	Home = "home"
	// Up answers whether the program runs, to whatever watches it.
	Up = "up"
	// Static is a file built into the program: the stylesheet, a script, the font.
	Static = "static"
)

// The development pages, which a release does not have.
const (
	// DevComponents is the page that shows every component in every state, in both modes.
	DevComponents = "dev.components"
	// DevComponentsSubmit takes the sample form of that page.
	DevComponentsSubmit = "dev.components.submit"
	// DevComponentsSuggest answers the sample autocomplete of that page.
	DevComponentsSuggest = "dev.components.suggest"
	// DevComponentsPane answers with a sample item's detail pane, as the library's rows ask for it.
	DevComponentsPane = "dev.components.pane"
	// DevComponentsSearch answers the sample search palette with what it found.
	DevComponentsSearch = "dev.components.search"
	// DevComponentsToast answers with a sample toast, as an action of that page.
	DevComponentsToast = "dev.components.toast"
	// DevScripts is the page on which every vendored script is set to work.
	DevScripts = "dev.scripts"
	// DevScriptsFragment is the part of that page htmx fetches.
	DevScriptsFragment = "dev.scripts.fragment"
)
