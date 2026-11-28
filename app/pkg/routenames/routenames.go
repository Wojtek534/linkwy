// Package routenames names every route of the program, so that a template or a redirect asks for a route by its
// name and never writes its path.
package routenames

// The routes of the bare program, before the library's screens are built.
const (
	// Home is the program's first page.
	Home = "home"
	// Up answers whether the program runs, to whatever watches it.
	Up = "up"
)
