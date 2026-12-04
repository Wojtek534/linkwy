package domain

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeAddress_PutsAnAddressInOrder(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "no scheme", raw: "go.dev/blog", want: "https://go.dev/blog"},
		{name: "an empty path", raw: "https://go.dev", want: "https://go.dev/"},
		{name: "capitals in the scheme and the host", raw: "HTTPS://Go.Dev/Blog", want: "https://go.dev/Blog"},
		{name: "a fragment", raw: "https://go.dev/doc#install", want: "https://go.dev/doc"},
		{name: "a query is kept", raw: "https://example.com/?q=Go&page=2", want: "https://example.com/?q=Go&page=2"},
		{name: "a port is kept", raw: "http://localhost:3000/admin", want: "http://localhost:3000/admin"},
		{name: "spaces around it", raw: "  example.com  ", want: "https://example.com/"},
		{name: "an address by number", raw: "http://192.168.1.10/", want: "http://192.168.1.10/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeAddress(tt.raw)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNormalizeAddress_RefusesWhatIsNoWebAddress(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{name: "empty", raw: ""},
		{name: "one word", raw: "example"},
		{name: "words", raw: "not an address"},
		{name: "another scheme", raw: "ftp://example.com/file"},
		{name: "a script", raw: "javascript://example.com/%0Aalert(1)"},
		{name: "a file", raw: "file:///etc/passwd"},
		{name: "a name and a password", raw: "https://user:secret@example.com/"},
		{name: "no host", raw: "https:///path"},
		{name: "too long", raw: "https://example.com/" + strings.Repeat("a", LinkAddressMax)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NormalizeAddress(tt.raw)
			assert.ErrorIs(t, err, ErrAddressInvalid)
		})
	}
}

func TestSiteOf_DropsTheWWW(t *testing.T) {
	assert.Equal(t, "go.dev", SiteOf("https://go.dev/blog"))
	assert.Equal(t, "example.com", SiteOf("https://WWW.Example.com:8443/"))
	assert.Equal(t, "news.example.com", SiteOf("https://news.example.com/"))
	assert.Empty(t, SiteOf("://"))
}

func TestTitleSaysNothing_DropsEmptyTitles(t *testing.T) {
	assert.True(t, TitleSaysNothing("Home"))
	assert.True(t, TitleSaysNothing(" Just a moment... "))
	assert.True(t, TitleSaysNothing("404 Not Found"))
	assert.False(t, TitleSaysNothing("The Go Blog"))
	assert.False(t, TitleSaysNothing("Home cooking for four"))
}

func TestClip_CutsOnAWholeCharacter(t *testing.T) {
	assert.Equal(t, "zażó", Clip("zażółć", 4))
	assert.Equal(t, "short", Clip("short", 10))
}
