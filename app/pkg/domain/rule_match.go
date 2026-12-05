package domain

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

// ErrRuleExists says the target already has this normalized pattern.
var ErrRuleExists = errors.New("this target already has the rule")

// RuleTarget identifies a catalog or tag by its public UUID.
type RuleTarget struct {
	Kind RuleType
	UUID uuid.UUID
}

// RuleParams is the pattern and the target of a new rule.
type RuleParams struct {
	Pattern string `validate:"required,max=500"`
	Target  RuleTarget
}

// NormalizePattern removes surrounding space, scheme, www and a trailing slash, as the current app does.
func NormalizePattern(pattern string) string {
	pattern = strings.ToLower(strings.TrimSpace(pattern))
	pattern = strings.TrimPrefix(strings.TrimPrefix(pattern, "https://"), "http://")
	return strings.TrimSuffix(strings.TrimPrefix(pattern, "www."), "/")
}

// RuleKindOf infers the schema's match type from a normalized pattern.
func RuleKindOf(pattern string) RuleMatchType {
	if strings.Contains(NormalizePattern(pattern), "/") {
		return RuleMatchTypeURL
	}
	return RuleMatchTypeDomain
}

// MatchesSite matches an exact site, its subdomains, or a label-boundary wildcard ending in .*.
func MatchesSite(pattern, site string) bool {
	pattern, site = NormalizePattern(pattern), NormalizePattern(site)
	if pattern == "" || site == "" || strings.ContainsAny(pattern+site, "/ \t\r\n") {
		return false
	}
	if base, ok := strings.CutSuffix(pattern, ".*"); ok {
		if base == "" {
			return false
		}
		return site == base || strings.HasPrefix(site, base+".") || strings.HasSuffix(site, "."+base) || strings.Contains(site, "."+base+".")
	}
	return site == pattern || strings.HasSuffix(site, "."+pattern)
}

// MatchesAddress matches the entire normalized address. A star stays within a path segment;
// a double star crosses separators. The dynamic program has bounded, polynomial work and no regex input.
func MatchesAddress(pattern, address string) bool {
	pattern, address = NormalizePattern(pattern), NormalizePattern(address)
	if pattern == "" || len(pattern) > 500 || len(address) > LinkAddressMax {
		return false
	}
	previous := make([]bool, len(address)+1)
	previous[0] = true
	for i := 0; i < len(pattern); i++ {
		current := make([]bool, len(previous))
		if pattern[i] == '*' {
			cross := i+1 < len(pattern) && pattern[i+1] == '*'
			if cross {
				i++
			}
			current[0] = previous[0]
			for j := 1; j < len(current); j++ {
				current[j] = previous[j] || current[j-1] && (cross || address[j-1] != '/')
			}
		} else {
			for j := 1; j < len(current); j++ {
				current[j] = previous[j-1] && pattern[i] == address[j-1]
			}
		}
		previous = current
	}
	return previous[len(address)]
}

// ValidatePattern normalizes and checks the effective pattern used by rule creation and template loading.
func ValidatePattern(raw string) (string, error) {
	pattern := NormalizePattern(raw)
	if pattern == "" || len(pattern) > 500 || strings.ContainsAny(pattern, " \t\r\n\\#") {
		return "", NewValidationError("Enter a site or address pattern, at most 500 characters, without spaces or a fragment.")
	}
	return pattern, nil
}
