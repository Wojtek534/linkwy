package services

import (
	"strings"
)

// The variables a swatch shows a theme by, and the classes a theme sets them under.
const (
	swatchSurface = "--color-surface"
	swatchContent = "--color-content"
	swatchAccent  = "--color-accent"
	classLight    = ".theme-light"
	classDark     = ".theme-dark"
	rootSelector  = ":root"
)

// Swatch is the three colours a theme is shown by in one mode: its surface, its text and its accent, each
// as # and three, six or eight hexadecimal digits, or empty where the theme does not set it so.
type Swatch struct {
	Surface string
	Content string
	Accent  string
}

// IsZero reports whether the swatch holds no colour.
func (s Swatch) IsZero() bool {
	return s == Swatch{}
}

// ThemeSwatch is a theme's swatch in each of the two modes. A mode the theme does not style stays empty,
// and is shown in Linkwy's own colours.
type ThemeSwatch struct {
	Light Swatch
	Dark  Swatch
}

// NamedSwatch is a theme's swatch under the theme's name.
type NamedSwatch struct {
	Name   string
	Swatch ThemeSwatch
}

// ReadSwatch reads the three colours of a theme's swatch from its stylesheet: the values --color-surface,
// --color-content and --color-accent are given in a rule of the stylesheet's top level whose selector names
// .theme-light, .theme-dark or :root. It takes a value only where it is a plain hexadecimal colour — a
// function, a variable or a name is left out — so nothing of a stranger's file reaches a page but digits.
// It is no parser, and what it cannot read it leaves empty.
func ReadSwatch(source string) ThemeSwatch {
	var swatch ThemeSwatch
	if len(source) > CSSMaxBytes {
		return swatch
	}
	text := stripCSSComments(cssLineBreaks(source))
	for len(text) > 0 {
		open := strings.IndexByte(text, '{')
		if open < 0 {
			break
		}
		// A statement with no block — an @charset, an @namespace — ends before the bracket: its text is
		// no part of the selector.
		selector := text[:open]
		if end := strings.LastIndexByte(selector, ';'); end >= 0 {
			selector = selector[end+1:]
		}
		block, rest := cssBlock(text[open+1:])
		text = rest
		selector = strings.ToLower(selector)
		light := hasCSSClass(selector, classLight) || strings.Contains(selector, rootSelector)
		dark := hasCSSClass(selector, classDark) || strings.Contains(selector, rootSelector)
		if (!light && !dark) || strings.ContainsAny(selector, "\\@") {
			continue
		}
		found := swatchOf(block)
		if light {
			swatch.Light = mergeSwatch(swatch.Light, found)
		}
		if dark {
			swatch.Dark = mergeSwatch(swatch.Dark, found)
		}
	}
	return swatch
}

// SwatchCSS returns the stylesheet that gives each named theme's swatch its colours, in each mode: one rule
// a theme and a mode, written from checked names and hexadecimal colours alone. A name that is none the
// store would keep, and a colour that is no hexadecimal one, are left out.
func SwatchCSS(themes []NamedSwatch) string {
	var css strings.Builder
	for _, theme := range themes {
		if CheckAppearanceName(theme.Name) != nil {
			continue
		}
		for _, mode := range []struct {
			class  string
			swatch Swatch
		}{{classLight, theme.Swatch.Light}, {classDark, theme.Swatch.Dark}} {
			var lines strings.Builder
			for _, part := range []struct{ variable, value string }{
				{"--swatch-surface", mode.swatch.Surface},
				{"--swatch-content", mode.swatch.Content},
				{"--swatch-accent", mode.swatch.Accent},
			} {
				if isSwatchColor(part.value) {
					lines.WriteString("  " + part.variable + ": " + part.value + ";\n")
				}
			}
			if lines.Len() > 0 {
				// A checked name holds no quote and no backslash, so it cannot end its own string.
				css.WriteString(mode.class + ` .lw-swatch[data-theme="` + theme.Name + `"] {` + "\n" + lines.String() + "}\n")
			}
		}
	}
	return css.String()
}

// stripCSSComments returns the text without its comments, each left as one space; a string is kept whole.
func stripCSSComments(source string) string {
	var text strings.Builder
	for i := 0; i < len(source); i++ {
		c := source[i]
		switch {
		case c == '/' && i+1 < len(source) && source[i+1] == '*':
			end := strings.Index(source[i+2:], "*/")
			if end < 0 {
				return text.String()
			}
			i += 2 + end + 1
			text.WriteByte(' ')
		case c == '"' || c == '\'':
			end := cssStringEnd(source, i)
			text.WriteString(source[i:end])
			i = end - 1
		default:
			text.WriteByte(c)
		}
	}
	return text.String()
}

// cssStringEnd returns where the string that opens at start ends: past its closing quote, at a line break
// that cuts it short, or at the end of the text.
func cssStringEnd(source string, start int) int {
	quote := source[start]
	for i := start + 1; i < len(source); i++ {
		switch source[i] {
		case '\\':
			i++
		case '\n':
			return i
		case quote:
			return i + 1
		}
	}
	return len(source)
}

// cssBlock splits the text after an opening bracket into what the block holds at its own level — whatever a
// rule nested in it holds is left out — and the text after its closing bracket.
func cssBlock(text string) (block, rest string) {
	var own strings.Builder
	depth := 1
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '"' || c == '\'':
			end := cssStringEnd(text, i)
			if depth == 1 {
				own.WriteString(text[i:end])
			}
			i = end - 1
		case c == '{':
			depth++
		case c == '}':
			depth--
			if depth == 0 {
				return own.String(), text[i+1:]
			}
			if depth == 1 {
				own.WriteByte(';') // what stood before the nested rule was its selector, no declaration
			}
		case depth == 1:
			own.WriteByte(c)
		}
	}
	return own.String(), ""
}

// swatchOf returns the swatch's colours among a block's declarations; of two that set one variable the
// later stands, as in a browser.
func swatchOf(block string) Swatch {
	var swatch Swatch
	for declaration := range strings.SplitSeq(block, ";") {
		name, value, found := strings.Cut(declaration, ":")
		if !found {
			continue
		}
		value = strings.TrimSpace(value)
		if !isSwatchColor(value) {
			continue
		}
		switch strings.TrimSpace(name) {
		case swatchSurface:
			swatch.Surface = value
		case swatchContent:
			swatch.Content = value
		case swatchAccent:
			swatch.Accent = value
		}
	}
	return swatch
}

// mergeSwatch lays the colours found over the ones kept.
func mergeSwatch(kept, found Swatch) Swatch {
	if found.Surface != "" {
		kept.Surface = found.Surface
	}
	if found.Content != "" {
		kept.Content = found.Content
	}
	if found.Accent != "" {
		kept.Accent = found.Accent
	}
	return kept
}

// hasCSSClass reports whether the selector names the class itself, and not a longer one that starts with it.
func hasCSSClass(selector, class string) bool {
	for at := strings.Index(selector, class); at >= 0; {
		end := at + len(class)
		if end == len(selector) || !isCSSNameByte(selector[end]) {
			return true
		}
		next := strings.Index(selector[end:], class)
		if next < 0 {
			return false
		}
		at = end + next
	}
	return false
}

// isCSSNameByte reports whether c may stand inside a class's name.
func isCSSNameByte(c byte) bool {
	return c == '-' || c == '_' || c >= 0x80 || isASCIILetter(c) || (c >= '0' && c <= '9')
}

// isSwatchColor reports whether value is # and three, six or eight hexadecimal digits.
func isSwatchColor(value string) bool {
	if len(value) != 4 && len(value) != 7 && len(value) != 9 {
		return false
	}
	if value[0] != '#' {
		return false
	}
	for i := 1; i < len(value); i++ {
		if _, ok := hexValue(value[i]); !ok {
			return false
		}
	}
	return true
}
