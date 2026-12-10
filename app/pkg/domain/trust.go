package domain

import (
	"errors"
	"net/netip"
	"strings"

	"golang.org/x/net/idna"
	"golang.org/x/net/publicsuffix"
)

// ErrTrustDomain reports a malformed domain or a public suffix.
var ErrTrustDomain = errors.New("invalid trust domain")

// TrustDomain returns the ASCII DNS name shared by trust overrides and link checks.
// A rule covers subdomains, so a public suffix cannot itself be a rule.
func TrustDomain(input string) (string, error) {
	name, err := idna.Lookup.ToASCII(strings.TrimSuffix(strings.TrimSpace(input), "."))
	name = strings.ToLower(name)
	if err != nil || len(name) > 253 {
		return "", ErrTrustDomain
	}
	if _, err := netip.ParseAddr(name); err == nil {
		return "", ErrTrustDomain
	}
	for label := range strings.SplitSeq(name, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", ErrTrustDomain
		}
	}
	if _, err := publicsuffix.EffectiveTLDPlusOne(name); err != nil {
		return "", ErrTrustDomain
	}
	return name, nil
}
