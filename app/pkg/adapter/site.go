package adapter

import (
	"context"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
)

// SiteRepository is what services and handlers may ask of what Linkwy keeps about a site, whoever saved a link
// to it: its icon, and whether the list of trusted sites was changed for it. Neither belongs to a user — an
// icon is fetched once and shared by every link of its site — so these methods take none.
type SiteRepository interface {
	// HasIcon reports whether the site's icon is kept.
	HasIcon(ctx context.Context, site string) (bool, error)
	// SaveIcon keeps a site's icon, with the type its bytes are; a site that has one keeps the one it has.
	SaveIcon(ctx context.Context, site, extension, contentType string, content []byte) error
	// IconsOf returns the UUID of the icon of each of the sites that has one.
	IconsOf(ctx context.Context, sites []string) (map[string]uuid.UUID, error)
	// GetIcon returns an icon with its bytes.
	GetIcon(ctx context.Context, id uuid.UUID) (*ent.Attachment, error)
	// TrustChanges returns the sites added to the built-in list of trusted sites, as true, and those taken
	// out of it, as false.
	TrustChanges(ctx context.Context, sites []string) (map[string]bool, error)
}
