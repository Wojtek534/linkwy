// Package templates holds the pages' templates, built into the program: a layout for each frame a page can
// stand in, and one file for each page.
package templates

import "embed"

// Files holds every template. A file's place is its name: layouts/bare.gohtml is the template "layouts/bare".
//
//go:embed layouts pages
var Files embed.FS
