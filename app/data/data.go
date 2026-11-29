// Package data holds what Linkwy ships with and reads at its start: the built-in icon pack.
package data

import "embed"

// Files holds the built-in data. icons/linkwy is the Linkwy icon pack: one drawing a file, its manifest, and
// the origin of each drawing.
//
//go:embed icons
var Files embed.FS
