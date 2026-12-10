package repository

import (
	"context"
	"fmt"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/ent/trusteddomain"
	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// DomainOverrides lists the installation's changes to trust in domain order.
func (r *SiteRepository) DomainOverrides(ctx context.Context) ([]*ent.TrustedDomain, error) {
	rows, err := r.orm.TrustedDomain.Query().Order(trusteddomain.ByDomain()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing trusted domain overrides: %w", err)
	}
	return rows, nil
}

// AddDomainOverride uses the unique domain constraint so a conflicting submission cannot overwrite a decision.
func (r *SiteRepository) AddDomainOverride(ctx context.Context, site string, state domain.TrustedDomainState) error {
	if err := r.orm.TrustedDomain.Create().SetDomain(site).SetDomainState(state).Exec(ctx); err != nil {
		return fmt.Errorf("adding a domain override: %w", err)
	}
	return nil
}

// RemoveDomainOverride matches the state as well as the site so a stale confirmation cannot remove an opposite override.
func (r *SiteRepository) RemoveDomainOverride(ctx context.Context, site string, state domain.TrustedDomainState) error {
	n, err := r.orm.TrustedDomain.Delete().Where(trusteddomain.Domain(site), trusteddomain.DomainStateEQ(state)).Exec(ctx)
	if err != nil {
		return fmt.Errorf("removing a domain override: %w", err)
	}
	if n == 0 {
		return &ent.NotFoundError{}
	}
	return nil
}
