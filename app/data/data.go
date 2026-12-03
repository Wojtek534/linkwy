// Package data holds what Linkwy ships with and reads at its start: the built-in icon pack and the built-in
// list of trusted sites.
package data

import "embed"

// Files holds the built-in data. icons/linkwy is the Linkwy icon pack: one drawing a file, its manifest, and
// the origin of each drawing. trusted/sites.txt is the list of trusted sites, one a line.
//
//go:embed icons trusted
var Files embed.FS
