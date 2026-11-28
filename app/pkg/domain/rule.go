package domain

import "slices"

// RuleType is what a rule sorts a matching link into: a catalog or a tag.
type RuleType string

// The targets a rule can have.
const (
	RuleTypeCatalog RuleType = "catalog"
	RuleTypeTag     RuleType = "tag"
)

// RuleTypes lists every RuleType.
var RuleTypes = []RuleType{
	RuleTypeCatalog,
	RuleTypeTag,
}

// IsValid reports whether t is one of the RuleTypes.
func (t RuleType) IsValid() bool {
	return slices.Contains(RuleTypes, t)
}

// Values returns every RuleType as a plain string, which is how a schema's column lists them.
func (RuleType) Values() []string {
	return Values(RuleTypes)
}

// RuleMatchType is what a rule's pattern is read against: a link's site or its whole address.
type RuleMatchType string

// The things a rule's pattern can be read against.
const (
	RuleMatchTypeDomain RuleMatchType = "domain"
	RuleMatchTypeURL    RuleMatchType = "url"
)

// RuleMatchTypes lists every RuleMatchType.
var RuleMatchTypes = []RuleMatchType{
	RuleMatchTypeDomain,
	RuleMatchTypeURL,
}

// IsValid reports whether t is one of the RuleMatchTypes.
func (t RuleMatchType) IsValid() bool {
	return slices.Contains(RuleMatchTypes, t)
}

// Values returns every RuleMatchType as a plain string, which is how a schema's column lists them.
func (RuleMatchType) Values() []string {
	return Values(RuleMatchTypes)
}
