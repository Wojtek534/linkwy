package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRuleKindOf_ReadsTheKindFromThePattern(t *testing.T) {
	for _, tt := range []struct {
		pattern string
		want    RuleMatchType
	}{
		{"github.com", RuleMatchTypeDomain}, {"amazon.*", RuleMatchTypeDomain}, {"api.github.com", RuleMatchTypeDomain}, {"example.com/", RuleMatchTypeDomain},
		{"github.com/*/issues/*", RuleMatchTypeURL}, {"youtube.com/playlist*", RuleMatchTypeURL}, {"docs.google.com/document/*", RuleMatchTypeURL}, {"youtube.com/playlist?list=*", RuleMatchTypeURL},
	} {
		assert.Equal(t, tt.want, RuleKindOf(tt.pattern), tt.pattern)
	}
	assert.Equal(t, "example.com/path", NormalizePattern(" HTTPS://WWW.Example.com/Path/ "))
}

func TestMatchesSite_FollowsSitesAndEndings(t *testing.T) {
	for _, tt := range []struct {
		pattern, site string
		want          bool
	}{
		{"github.com", "github.com", true}, {"github.com", "api.github.com", true}, {"github.com", "notgithub.com", false}, {"github.com", "github.com.evil.example", false},
		{"amazon.*", "amazon.com", true}, {"amazon.*", "www.amazon.fr", true}, {"amazon.*", "amazon.co.uk", true}, {"amazon.*", "amazon", true}, {"amazon.*", "shop.amazon", true},
		{"amazon.*", "notamazon.com", false}, {"amazon.*", "amazonian.com", false}, {"", "", false}, {".*", "example.com", false}, {"github.com/path", "github.com", false},
		{" GitHub.COM ", "API.GITHUB.COM", true},
	} {
		assert.Equal(t, tt.want, MatchesSite(tt.pattern, tt.site), "%q vs %q", tt.pattern, tt.site)
	}
}

func TestMatchesAddress_MatchesPartsOfThePath(t *testing.T) {
	for _, tt := range []struct {
		pattern, address string
		want             bool
	}{
		{"github.com/*/issues/*", "https://github.com/project/issues/123", true},
		{"github.com/*/issues/*", "https://github.com/user/repo/issues/123", false},
		{"github.com/**/issues/*", "https://github.com/user/repo/issues/123", true},
		{"youtube.com/playlist*", "https://www.youtube.com/playlist?list=ABC", true},
		{"youtube.com/playlist?list=*", "https://youtube.com/playlist?list=ABC", true},
		{"youtube.com/playlist?list=*", "https://youtube.com/playlistXlist=ABC", false},
		{"docs.google.com/document/*", "https://docs.google.com/document/abc", true},
		{"docs.google.com/document/*", "https://docs.google.com/document/d/abc", false},
		{"docs.google.com/document/**", "https://docs.google.com/document/d/abc", true},
		{"example.com/a.b(1)", "https://example.com/a.b(1)", true},
		{"example.com/a.b(1)", "https://example.com/axb1", false},
		{"example.com/a*end", "https://example.com/a/other/end", false},
		{"example.com/a*end", "https://example.com/alongend", true},
		{"example.com/path", "HTTP://WWW.EXAMPLE.COM/PATH/", true},
		{"example.com/path", "https://evil.example.com/path", false}, {"", "https://example.com", false},
	} {
		assert.Equal(t, tt.want, MatchesAddress(tt.pattern, tt.address), "%q vs %q", tt.pattern, tt.address)
	}
}
