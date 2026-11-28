package domain

import "slices"

// Edition is the form Linkwy runs in.
type Edition string

// The editions Linkwy runs in.
const (
	EditionDesktop Edition = "desktop"
	EditionServer  Edition = "server"
)

// Editions lists every Edition.
var Editions = []Edition{
	EditionDesktop,
	EditionServer,
}

// IsValid reports whether e is one of the Editions.
func (e Edition) IsValid() bool {
	return slices.Contains(Editions, e)
}

// Values returns every Edition as a plain string, which is how a schema's column lists them.
func (Edition) Values() []string {
	return Values(Editions)
}
