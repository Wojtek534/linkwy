package domain

import (
	"errors"
	"net"
	"net/url"
	"slices"
	"strings"
)

const (
	// LinkAddressMax is the longest address a link may have.
	LinkAddressMax = 2000
	// LinkCopyMax is the most UTF-8 bytes kept of a page as Markdown.
	LinkCopyMax = 2_100
	// LinkTitleMax is the most of a title that is kept.
	LinkTitleMax = 250
	// LinkDescriptionMax is the most of a description that is kept.
	LinkDescriptionMax = 2000

	schemeHTTP  = "http"
	schemeHTTPS = "https"
)

// ErrAddressInvalid reports text that is no web address a link can have.
var ErrAddressInvalid = errors.New("not a web address")

// ErrLinkExists reports an address its user has already saved.
var ErrLinkExists = errors.New("the link is already saved")

// LinkCreateParams is what saving a link takes: its address, already put in order, where it was saved from, and
// whether its site is a trusted one.
type LinkCreateParams struct {
	Filing  Filing
	Address string `validate:"required,http_url,max=2000"`
	Source  DocumentSource
	Trusted bool
}

// LinkUpdateParams is what its user may change of a link: the words fetched for it.
type LinkUpdateParams struct {
	Title       string `validate:"max=250"`
	Description string `validate:"max=2000"`
}

// LinkFacts is what a link's page said of itself when it was fetched.
type LinkFacts struct {
	Title       string
	Description string
	Heading     string
}

// emptyTitles are the titles that say nothing of a page: a site's bare front door, an error's or a robot check's.
var emptyTitles = []string{
	"home", "index", "untitled", "error", "loading...", "403", "404", "forbidden", "403 forbidden", "not found",
	"404 not found", "page not found", "access denied", "just a moment...", "attention required!", "robot check",
	"are you a robot?", "captcha",
}

// NormalizeAddress puts an address in order, so that one page is saved under one address: https:// is added
// where no scheme stands, the scheme and the host are lower case, the fragment is dropped and an empty path is
// "/". It fails with ErrAddressInvalid on what is no http or https address of a named host.
func NormalizeAddress(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	if text == "" || len(text) > LinkAddressMax || strings.ContainsAny(text, " \t\r\n") {
		return "", ErrAddressInvalid
	}
	if !strings.Contains(text, "://") {
		text = schemeHTTPS + "://" + text
	}
	parsed, err := url.Parse(text)
	if err != nil {
		return "", ErrAddressInvalid
	}
	scheme, host := strings.ToLower(parsed.Scheme), strings.ToLower(parsed.Hostname())
	if (scheme != schemeHTTP && scheme != schemeHTTPS) || parsed.User != nil || !isHost(host) {
		return "", ErrAddressInvalid
	}
	port := parsed.Port()
	parsed.Scheme, parsed.Host = scheme, host
	if port != "" {
		parsed.Host = net.JoinHostPort(host, port)
	}
	parsed.Fragment, parsed.RawFragment = "", ""
	if parsed.Path == "" {
		parsed.Path = "/"
	}
	return parsed.String(), nil
}

// isHost reports whether host names a computer: a name with a dot in it, localhost, or an address.
func isHost(host string) bool {
	if host == "" || strings.HasPrefix(host, ".") || strings.HasSuffix(host, ".") {
		return false
	}
	return strings.Contains(host, ".") || host == "localhost" || net.ParseIP(host) != nil
}

// SiteOf returns the site of an address: its host in lower case, without a leading "www.". It is empty for
// what is no address.
func SiteOf(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(parsed.Hostname()), "www.")
}

// TitleSaysNothing reports whether a fetched title is one that names no page, and so is not kept.
func TitleSaysNothing(title string) bool {
	return slices.Contains(emptyTitles, strings.ToLower(strings.TrimSpace(title)))
}

// Clip returns text cut to at most limit characters, on a whole character.
func Clip(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit])
}
