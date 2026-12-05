package domain

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// AppearanceMode is whether the interface shows light, dark or as the system does.
type AppearanceMode string

// The modes the interface can show in.
const (
	AppearanceModeSystem AppearanceMode = "system"
	AppearanceModeLight  AppearanceMode = "light"
	AppearanceModeDark   AppearanceMode = "dark"
)

// AppearanceModes lists every AppearanceMode, in display order.
var AppearanceModes = []AppearanceMode{
	AppearanceModeSystem,
	AppearanceModeLight,
	AppearanceModeDark,
}

// IsValid reports whether m is one of the AppearanceModes.
func (m AppearanceMode) IsValid() bool {
	return slices.Contains(AppearanceModes, m)
}

// Values returns every AppearanceMode as a plain string, which is how a schema's column lists them.
func (AppearanceMode) Values() []string {
	return Values(AppearanceModes)
}

// The theme and the icon pack built into the program, which a new user starts on.
const (
	DefaultTheme    = "Linkwy"
	DefaultIconPack = "linkwy"
)

// The limits of a quick setting, which are the schema's own.
const (
	// AppearanceNameMax is the most bytes the name of a theme, a snippet, an icon pack or a font holds.
	AppearanceNameMax = 150
	// AppearanceSnippetsMax bounds how many stylesheets an account may load.
	AppearanceSnippetsMax = 50
	// AppearanceThemesMax, AppearancePacksMax and AppearanceSnippetFilesMax bound how many themes, icon packs
	// and snippets one folder keeps — an account's own, or the installation's — so no account fills the disk.
	AppearanceThemesMax       = 50
	AppearancePacksMax        = 20
	AppearanceSnippetFilesMax = 200
	// FontSizeMin and FontSizeMax are the base sizes, in pixels, a user may set.
	FontSizeMin = 12
	FontSizeMax = 24

	accentMax = 9 // "#rrggbbaa"
)

// The checks a quick setting can fail.
var (
	// ErrAccentColor says the accent is no hexadecimal colour.
	ErrAccentColor = errors.New("the accent colour is not written as #rgb, #rrggbb or #rrggbbaa")
	// ErrFontName says a font's name holds what a name may not.
	ErrFontName = errors.New("a font's name holds letters, digits, spaces and hyphens, 150 bytes at most")
	// ErrFontSize says the size is outside what a user may set.
	ErrFontSize = errors.New("the font size is from 12 to 24 pixels")
)

// AppearanceParams is the quick settings laid over any theme: the accent, the three fonts and the base size.
// An empty value, or a size of zero, leaves the theme's own.
type AppearanceParams struct {
	AccentColor   string
	FontInterface string
	FontText      string
	FontMonospace string
	FontSize      int
}

// Validate reports the first quick setting that is not what it may be. Each check lets through only the
// characters its value is made of, so no value can close a declaration or open a rule in the stylesheet
// QuickCSS writes.
func (p AppearanceParams) Validate() error {
	if p.AccentColor != "" && !isHexColor(p.AccentColor) {
		return ErrAccentColor
	}
	for _, font := range []string{p.FontInterface, p.FontText, p.FontMonospace} {
		if font != "" && !isFontName(font) {
			return ErrFontName
		}
	}
	if p.FontSize != 0 && (p.FontSize < FontSizeMin || p.FontSize > FontSizeMax) {
		return ErrFontSize
	}
	return nil
}

// IsZero reports whether no quick setting is set.
func (p AppearanceParams) IsZero() bool {
	return p == AppearanceParams{}
}

// QuickCSS returns the stylesheet that lays the quick settings over a theme, in both modes, or an empty
// string where none is set. It fails on params that do not pass Validate: the stylesheet is written from
// checked values and from nothing else.
func QuickCSS(p AppearanceParams) (string, error) {
	if err := p.Validate(); err != nil {
		return "", err
	}
	if p.IsZero() {
		return "", nil
	}
	var lines strings.Builder
	if p.AccentColor != "" {
		lines.WriteString("  --color-accent: " + p.AccentColor + ";\n")
		lines.WriteString("  --color-focus: " + p.AccentColor + ";\n")
	}
	for _, font := range []struct{ variable, name, fallback string }{
		{"--font-interface", p.FontInterface, "ui-sans-serif, system-ui, sans-serif"},
		{"--font-text", p.FontText, "ui-sans-serif, system-ui, sans-serif"},
		{"--font-monospace", p.FontMonospace, "ui-monospace, monospace"},
	} {
		if font.name != "" {
			// The name is letters, digits, spaces and hyphens alone, so it cannot end its own quotes.
			lines.WriteString("  " + font.variable + ": \"" + font.name + "\", " + font.fallback + ";\n")
		}
	}
	var css strings.Builder
	if lines.Len() > 0 {
		css.WriteString(".theme-light, .theme-dark {\n" + lines.String() + "}\n")
	}
	if p.FontSize != 0 {
		css.WriteString(":root {\n  font-size: " + strconv.Itoa(p.FontSize) + "px;\n}\n")
	}
	return css.String(), nil
}

// isHexColor reports whether value is # and three, six or eight hexadecimal digits.
func isHexColor(value string) bool {
	if len(value) > accentMax || !strings.HasPrefix(value, "#") {
		return false
	}
	digits := value[1:]
	if len(digits) != 3 && len(digits) != 6 && len(digits) != 8 {
		return false
	}
	for _, r := range digits {
		if !unicode.Is(unicode.ASCII_Hex_Digit, r) {
			return false
		}
	}
	return true
}

// isFontName reports whether value is a font's name: ASCII letters and digits, with single spaces and
// hyphens between them.
func isFontName(value string) bool {
	if len(value) > AppearanceNameMax || strings.TrimSpace(value) != value {
		return false
	}
	for _, r := range value {
		letter := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if !letter && r != ' ' && r != '-' {
			return false
		}
	}
	return true
}
