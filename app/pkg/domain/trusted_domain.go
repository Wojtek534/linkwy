package domain

import "slices"

// TrustedDomainSource is where an entry of the trusted sites comes from.
type TrustedDomainSource string

// The sources an entry of the trusted sites can have.
const (
	TrustedDomainSourceTranco TrustedDomainSource = "tranco"
	TrustedDomainSourceManual TrustedDomainSource = "manual"
	TrustedDomainSourceGoogle TrustedDomainSource = "google"
)

// TrustedDomainSources lists every TrustedDomainSource.
var TrustedDomainSources = []TrustedDomainSource{
	TrustedDomainSourceTranco,
	TrustedDomainSourceManual,
	TrustedDomainSourceGoogle,
}

// IsValid reports whether s is one of the TrustedDomainSources.
func (s TrustedDomainSource) IsValid() bool {
	return slices.Contains(TrustedDomainSources, s)
}

// Values returns every TrustedDomainSource as a plain string, which is how a schema's column lists them.
func (TrustedDomainSource) Values() []string {
	return Values(TrustedDomainSources)
}

// TrustedDomainTrustLevel is how far a site is trusted.
type TrustedDomainTrustLevel string

// The levels a site can be trusted at.
const (
	TrustedDomainTrustLevelHigh     TrustedDomainTrustLevel = "high"
	TrustedDomainTrustLevelMedium   TrustedDomainTrustLevel = "medium"
	TrustedDomainTrustLevelVerified TrustedDomainTrustLevel = "verified"
)

// TrustedDomainTrustLevels lists every TrustedDomainTrustLevel.
var TrustedDomainTrustLevels = []TrustedDomainTrustLevel{
	TrustedDomainTrustLevelHigh,
	TrustedDomainTrustLevelMedium,
	TrustedDomainTrustLevelVerified,
}

// IsValid reports whether l is one of the TrustedDomainTrustLevels.
func (l TrustedDomainTrustLevel) IsValid() bool {
	return slices.Contains(TrustedDomainTrustLevels, l)
}

// Values returns every TrustedDomainTrustLevel as a plain string, which is how a schema's column lists them.
func (TrustedDomainTrustLevel) Values() []string {
	return Values(TrustedDomainTrustLevels)
}

// TrustedDomainState says whether an entry adds a site to the built-in list or takes one out of it.
type TrustedDomainState string

// The states an entry of the trusted sites can take: active adds the site, deleted takes it out.
const (
	TrustedDomainStateActive  TrustedDomainState = "active"
	TrustedDomainStateDeleted TrustedDomainState = "deleted"
)

// TrustedDomainStates lists every TrustedDomainState.
var TrustedDomainStates = []TrustedDomainState{
	TrustedDomainStateActive,
	TrustedDomainStateDeleted,
}

// IsValid reports whether s is one of the TrustedDomainStates.
func (s TrustedDomainState) IsValid() bool {
	return slices.Contains(TrustedDomainStates, s)
}

// Values returns every TrustedDomainState as a plain string, which is how a schema's column lists them.
func (TrustedDomainState) Values() []string {
	return Values(TrustedDomainStates)
}
