// Package migrations holds the versioned migrations of Linkwy's database, built into the program: one SQL file a
// change, named by the time it was written, applied in that order and never edited once released.
package migrations

import "embed"

// Files holds every migration, as written by `make migrate` and, for what Ent does not own, by hand.
//
//go:embed *.sql
var Files embed.FS
