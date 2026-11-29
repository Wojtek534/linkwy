// Package static holds the files the program serves as they are: the compiled CSS, the app's own scripts, the
// scripts of other projects and the font. All of it is built into the program.
package static

import "embed"

// Files holds every file a page loads. css/ is compiled by `make css` and tracked nowhere, so the program is
// built after it; vendor/ holds other projects' files, each at the release the README names.
//
//go:embed css font js vendor
var Files embed.FS
