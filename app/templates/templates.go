// Package templates holds the pages' templates, built into the program: a layout for each frame a page can
// stand in, one file for each page, and one for each component a page prints.
package templates

import "embed"

// Files holds every template. A layout's or a page's place is its name: layouts/bare.gohtml is the template
// "layouts/bare". A component's file defines the template of its own name: components/button.gohtml defines
// "button", which any page prints with a webcomponents.Button.
//
//go:embed components layouts pages
var Files embed.FS
