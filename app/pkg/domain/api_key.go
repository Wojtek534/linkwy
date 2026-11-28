package domain

import "slices"

// APIKeyStatus is where an API key stands.
type APIKeyStatus string

// The statuses an API key can take.
const (
	APIKeyStatusActive  APIKeyStatus = "active"
	APIKeyStatusRevoked APIKeyStatus = "revoked"
	APIKeyStatusExpired APIKeyStatus = "expired"
)

// APIKeyStatuses lists every APIKeyStatus.
var APIKeyStatuses = []APIKeyStatus{
	APIKeyStatusActive,
	APIKeyStatusRevoked,
	APIKeyStatusExpired,
}

// IsValid reports whether s is one of the APIKeyStatuses.
func (s APIKeyStatus) IsValid() bool {
	return slices.Contains(APIKeyStatuses, s)
}

// Values returns every APIKeyStatus as a plain string, which is how a schema's column lists them.
func (APIKeyStatus) Values() []string {
	return Values(APIKeyStatuses)
}

// APIKeyKind is who an API key was made for.
type APIKeyKind string

// The kinds of API key: one a user makes in Settings, and one made when a browser extension is allowed.
const (
	APIKeyKindStandard  APIKeyKind = "standard"
	APIKeyKindExtension APIKeyKind = "extension"
)

// APIKeyKinds lists every APIKeyKind.
var APIKeyKinds = []APIKeyKind{
	APIKeyKindStandard,
	APIKeyKindExtension,
}

// IsValid reports whether k is one of the APIKeyKinds.
func (k APIKeyKind) IsValid() bool {
	return slices.Contains(APIKeyKinds, k)
}

// Values returns every APIKeyKind as a plain string, which is how a schema's column lists them.
func (APIKeyKind) Values() []string {
	return Values(APIKeyKinds)
}
