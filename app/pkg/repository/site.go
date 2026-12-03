package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/attachment"
	"github.com/wojtek534/linkwy/app/ent/trusteddomain"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// iconName is the name every site's icon is kept under; its site tells one from another.
const iconName = "favicon"

// SiteRepository reads and writes, through Ent, what Linkwy keeps about a site for every user alike.
type SiteRepository struct {
	orm *ent.Client
}

// NewSiteRepository returns a SiteRepository on the given client.
func NewSiteRepository(orm *ent.Client) *SiteRepository {
	return &SiteRepository{orm: orm}
}

// HasIcon reports whether the site's icon is kept.
func (r *SiteRepository) HasIcon(ctx context.Context, site string) (bool, error) {
	has, err := r.orm.Attachment.Query().
		Where(attachment.AttachmentTypeEQ(domain.AttachmentTypeFavicon), attachment.Domain(site)).
		Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("looking for the icon of %s: %w", site, err)
	}
	return has, nil
}

// SaveIcon keeps a site's icon and its bytes in one transaction. A site that has an icon keeps the one it has,
// so two fetches at once leave one.
func (r *SiteRepository) SaveIcon(ctx context.Context, site, extension, contentType string, content []byte) (err error) {
	tx, err := r.orm.Tx(ctx)
	if err != nil {
		return fmt.Errorf("keeping the icon of %s: %w", site, err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback() // the first error is the one to report
		}
	}()
	has, err := tx.Attachment.Query().
		Where(attachment.AttachmentTypeEQ(domain.AttachmentTypeFavicon), attachment.Domain(site)).
		Exist(ctx)
	if err != nil {
		return fmt.Errorf("looking for the icon of %s: %w", site, err)
	}
	if !has {
		binary, err := tx.AttachmentBinary.Create().SetBinaryContent(content).Save(ctx)
		if err != nil {
			return fmt.Errorf("keeping the icon of %s: %w", site, err)
		}
		err = tx.Attachment.Create().
			SetBinary(binary).
			SetAttachmentType(domain.AttachmentTypeFavicon).
			SetDomain(site).
			SetName(iconName).
			SetExtension(extension).
			SetContentType(contentType).
			SetSize(len(content)).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("keeping the icon of %s: %w", site, err)
		}
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("keeping the icon of %s: %w", site, err)
	}
	return nil
}

// IconsOf returns the UUID of the icon of each of the sites that has one.
func (r *SiteRepository) IconsOf(ctx context.Context, sites []string) (map[string]uuid.UUID, error) {
	icons := map[string]uuid.UUID{}
	if len(sites) == 0 {
		return icons, nil
	}
	found, err := r.orm.Attachment.Query().
		Where(attachment.AttachmentTypeEQ(domain.AttachmentTypeFavicon), attachment.DomainIn(sites...)).
		Select(attachment.FieldUUID, attachment.FieldDomain).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("finding the icons of %d sites: %w", len(sites), err)
	}
	for _, icon := range found {
		icons[icon.Domain] = icon.UUID
	}
	return icons, nil
}

// GetIcon returns an icon with its bytes; its error wraps Ent's not-found error when there is none.
func (r *SiteRepository) GetIcon(ctx context.Context, id uuid.UUID) (*ent.Attachment, error) {
	icon, err := r.orm.Attachment.Query().
		Where(attachment.UUID(id), attachment.AttachmentTypeEQ(domain.AttachmentTypeFavicon)).
		WithBinary().
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting the icon %s: %w", id, err)
	}
	return icon, nil
}

// TrustChanges returns, of the sites given, those added to the built-in list of trusted sites, as true, and
// those taken out of it, as false.
func (r *SiteRepository) TrustChanges(ctx context.Context, sites []string) (map[string]bool, error) {
	changes := map[string]bool{}
	if len(sites) == 0 {
		return changes, nil
	}
	found, err := r.orm.TrustedDomain.Query().Where(trusteddomain.DomainIn(sites...)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the changes to the trusted sites: %w", err)
	}
	for _, change := range found {
		changes[change.Domain] = change.DomainState == domain.TrustedDomainStateActive
	}
	return changes, nil
}
