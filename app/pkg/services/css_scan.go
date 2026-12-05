package services

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	// CSSMaxBytes is the most a theme's or a snippet's stylesheet may hold.
	CSSMaxBytes = 512 << 10
	// cssDataMax is the most a data: address inside a stylesheet may hold.
	cssDataMax = 256 << 10

	cssImport = "import"
	cssURL    = "url"
	cssSrc    = "src"
	cssAttr   = "attr"
	cssEscape = '\\'
	cssHexMax = 6 // the most hexadecimal digits an escape holds
)

// ErrCSS is what every refusal of ScanCSS wraps.
var ErrCSS = errors.New("the stylesheet is refused")

// CSSError says why a stylesheet was refused, and on which of its lines.
type CSSError struct {
	// Line is the line the refused part stands on, counted from 1; 0 where the whole file is refused.
	Line int
	// Reason says what is wrong, as a sentence its author can act on.
	Reason string
}

// Error returns the line and the reason.
func (e *CSSError) Error() string {
	if e.Line == 0 {
		return e.Reason
	}
	return fmt.Sprintf("line %d: %s", e.Line, e.Reason)
}

// Unwrap lets a caller match every refusal as ErrCSS.
func (e *CSSError) Unwrap() error {
	return ErrCSS
}

// cssImageFunctions are the functions in which a bare string is an address the browser fetches.
var cssImageFunctions = map[string]bool{"image-set": true, "-webkit-image-set": true, "image": true, "cross-fade": true, "-webkit-cross-fade": true}

// ScanCSS reports why a theme's or a snippet's stylesheet may not be kept or served, or nil. It reads the
// text as a browser splits it into tokens — comments and strings stepped over, escapes resolved first, so
// `\75rl(` is read as `url(` — and refuses whatever could make a page ask another address: an @import,
// whatever it names; a url() or src() that is not a file beside the stylesheet, a fragment or a data: font
// or image; a string inside image-set() and its like that is not such an address; an attr() read as an
// address. It is no parser: it does not check that the stylesheet is valid, only that it reaches nowhere.
func ScanCSS(source string) error {
	switch {
	case len(source) > CSSMaxBytes:
		return &CSSError{Reason: fmt.Sprintf("it holds more than %d KB", CSSMaxBytes>>10)}
	case !utf8.ValidString(source):
		return &CSSError{Reason: "it is not UTF-8 text"}
	case strings.ContainsRune(source, 0):
		return &CSSError{Reason: "it holds a NUL character"}
	}
	s := &cssScanner{source: cssLineBreaks(source), line: 1}
	return s.scan()
}

// cssBreaks makes every line break a stylesheet may hold into the one the scanner reads.
var cssBreaks = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\f", "\n")

// cssLineBreaks returns the text as a browser reads it before its first token: a carriage return with its
// line feed, a carriage return alone and a form feed are each one line feed. A string a browser ends at a
// carriage return must end there for the scanner too, or what follows it is read as the string's and not as
// the rule it is. A line a refusal names stays the author's: a pair counts once.
func cssLineBreaks(source string) string {
	return cssBreaks.Replace(source)
}

// cssScanner walks a stylesheet once, a token at a time.
type cssScanner struct {
	source string
	pos    int
	line   int
	// open is the functions and brackets that are open, innermost last: a function by its name, a bracket
	// by an empty one.
	open []string
}

// refuse returns the refusal of what stands on the current line.
func (s *cssScanner) refuse(line int, reason string) error {
	return &CSSError{Line: line, Reason: reason}
}

// scan reads the tokens to the end of the text.
func (s *cssScanner) scan() error {
	for s.pos < len(s.source) {
		c := s.source[s.pos]
		switch {
		case c == '\n':
			s.line++
			s.pos++
		case c == '/' && s.at(1) == '*':
			s.comment()
		case c == '"' || c == '\'':
			line := s.line
			value := s.quoted()
			if s.inImage() {
				if err := checkCSSAddress(value); err != nil {
					return s.refuse(line, "a string inside "+s.imageName()+"() is an address: "+err.Error())
				}
			}
		case c == '@':
			s.pos++
			if s.startsName() {
				line := s.line
				if strings.EqualFold(s.name(), cssImport) {
					return s.refuse(line, "an @import is not allowed: put the rules in this file")
				}
			}
		case c == '(' || c == '[' || c == '{':
			s.open = append(s.open, "")
			s.pos++
		case c == ')' || c == ']' || c == '}':
			if len(s.open) > 0 {
				s.open = s.open[:len(s.open)-1]
			}
			s.pos++
		case s.startsName():
			if err := s.word(); err != nil {
				return err
			}
		default:
			_, size := utf8.DecodeRuneInString(s.source[s.pos:])
			s.pos += size
		}
	}
	return nil
}

// word reads a name and, where it opens a function, what the function is.
func (s *cssScanner) word() error {
	line := s.line
	name := strings.ToLower(s.name())
	if s.at(0) != '(' {
		if name == cssURL && s.inFunction(cssAttr) {
			return s.refuse(line, "attr() may not be read as an address")
		}
		return nil
	}
	s.pos++ // the bracket
	if name != cssURL && name != cssSrc {
		s.open = append(s.open, name)
		return nil
	}
	s.space()
	var address string
	if c := s.at(0); c == '"' || c == '\'' {
		address = s.quoted()
		s.open = append(s.open, name) // whatever follows the string, to the bracket, is read as tokens
	} else {
		address = s.bare()
	}
	if err := checkCSSAddress(address); err != nil {
		return s.refuse(line, "a "+name+"() "+err.Error())
	}
	return nil
}

// at returns the byte that stands offset bytes on, or 0 past the end.
func (s *cssScanner) at(offset int) byte {
	if s.pos+offset >= len(s.source) {
		return 0
	}
	return s.source[s.pos+offset]
}

// inFunction reports whether the function of that name is open, at any depth.
func (s *cssScanner) inFunction(name string) bool {
	return slices.Contains(s.open, name)
}

// inImage reports whether a function that reads a bare string as an address is open.
func (s *cssScanner) inImage() bool {
	return s.imageName() != ""
}

// imageName returns the innermost open function that reads a bare string as an address, or nothing.
func (s *cssScanner) imageName() string {
	for _, v := range slices.Backward(s.open) {
		if cssImageFunctions[v] {
			return v
		}
	}
	return ""
}

// comment steps over a comment; one that never closes runs to the end of the text.
func (s *cssScanner) comment() {
	end := strings.Index(s.source[s.pos+2:], "*/")
	if end < 0 {
		s.line += strings.Count(s.source[s.pos:], "\n")
		s.pos = len(s.source)
		return
	}
	s.line += strings.Count(s.source[s.pos:s.pos+2+end], "\n")
	s.pos += 2 + end + 2
}

// space steps over white space.
func (s *cssScanner) space() {
	for s.pos < len(s.source) {
		switch s.source[s.pos] {
		case '\n':
			s.line++
		case ' ', '\t', '\r', '\f':
		default:
			return
		}
		s.pos++
	}
}

// startsName reports whether a name starts here: a letter, an underscore, a hyphen, a character outside
// ASCII, or an escape.
func (s *cssScanner) startsName() bool {
	c := s.at(0)
	switch c {
	case cssEscape:
		return s.at(1) != '\n' && s.at(1) != 0
	case '-':
		next := s.at(1)
		return next == '-' || next == '_' || next == cssEscape || next >= utf8.RuneSelf || isASCIILetter(next)
	default:
		return c == '_' || c >= utf8.RuneSelf || isASCIILetter(c)
	}
}

// name reads a name with its escapes resolved.
func (s *cssScanner) name() string {
	var name strings.Builder
	for s.pos < len(s.source) {
		c := s.source[s.pos]
		switch {
		case c == cssEscape && s.at(1) != '\n' && s.at(1) != 0:
			name.WriteRune(s.escape())
		case c == '_' || c == '-' || c >= utf8.RuneSelf || isASCIILetter(c) || (c >= '0' && c <= '9'):
			name.WriteByte(c)
			s.pos++
		default:
			return name.String()
		}
	}
	return name.String()
}

// escape reads one escape — a backslash and up to six hexadecimal digits with one white space after them,
// or a backslash and any other character — and returns the character it stands for.
func (s *cssScanner) escape() rune {
	s.pos++ // the backslash
	digits := 0
	var code rune
	for digits < cssHexMax && s.pos < len(s.source) {
		value, ok := hexValue(s.source[s.pos])
		if !ok {
			break
		}
		code = code<<4 | rune(value)
		digits++
		s.pos++
	}
	if digits == 0 {
		r, size := utf8.DecodeRuneInString(s.source[s.pos:])
		s.pos += size
		return r
	}
	switch s.at(0) {
	case '\n':
		s.line++
		s.pos++
	case ' ', '\t', '\f':
		s.pos++
	case '\r':
		s.pos++
		if s.at(0) == '\n' {
			s.line++
			s.pos++
		}
	}
	if code == 0 || code > utf8.MaxRune || (code >= 0xD800 && code <= 0xDFFF) {
		return utf8.RuneError
	}
	return code
}

// quoted reads a string in quotes and returns what it holds, its escapes resolved. A string a line break
// ends is read to the break, as a browser reads it.
func (s *cssScanner) quoted() string {
	quote := s.source[s.pos]
	s.pos++
	var value strings.Builder
	for s.pos < len(s.source) {
		c := s.source[s.pos]
		switch {
		case c == quote:
			s.pos++
			return value.String()
		case c == '\n':
			return value.String() // the break is the next token's
		case c == cssEscape && s.at(1) == '\n':
			s.line++
			s.pos += 2 // a break after a backslash continues the string
		case c == cssEscape && s.at(1) == 0:
			s.pos++
		case c == cssEscape:
			value.WriteRune(s.escape())
		default:
			value.WriteByte(c)
			s.pos++
		}
	}
	return value.String()
}

// bare reads what stands in a url() without quotes, to its closing bracket, its escapes resolved and the
// white space around it left out.
func (s *cssScanner) bare() string {
	var value strings.Builder
	for s.pos < len(s.source) {
		c := s.source[s.pos]
		switch {
		case c == ')':
			s.pos++
			return strings.TrimSpace(value.String())
		case c == '\n':
			s.line++
			value.WriteByte(' ')
			s.pos++
		case c == cssEscape && s.at(1) != '\n' && s.at(1) != 0:
			value.WriteRune(s.escape())
		default:
			value.WriteByte(c)
			s.pos++
		}
	}
	return strings.TrimSpace(value.String())
}

// checkCSSAddress reports why a stylesheet may not name the address, or nil: nothing at all, a fragment of
// the page, a data: font or image, or a file beside the stylesheet, by its name alone.
func checkCSSAddress(address string) error {
	address = strings.TrimSpace(address)
	switch {
	case address == "" || strings.HasPrefix(address, "#"):
		return nil
	case len(address) >= len("data:") && strings.EqualFold(address[:len("data:")], "data:"):
		return checkCSSData(address)
	}
	name := strings.TrimPrefix(address, "./")
	for _, r := range name {
		// A colon would make a scheme, a slash a folder or another host, a backslash a slash to some
		// browsers, and a percent sign any of them, written in code.
		if r < ' ' || r == 0x7F || strings.ContainsRune(`:/\%?`, r) {
			return errors.New("may name only a file beside the stylesheet, by its name, or hold a data: font or image")
		}
	}
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, ".") {
		return errors.New("may name only a file beside the stylesheet, by its name, or hold a data: font or image")
	}
	return nil
}

// checkCSSData reports why a data: address may not stand in a stylesheet: only a font or an image, of a
// size a stylesheet can carry.
func checkCSSData(address string) error {
	if len(address) > cssDataMax {
		return fmt.Errorf("holds a data: address of more than %d KB", cssDataMax>>10)
	}
	media, _, _ := strings.Cut(address[len("data:"):], ",")
	media, _, _ = strings.Cut(media, ";")
	media = strings.ToLower(strings.TrimSpace(media))
	if strings.HasPrefix(media, "font/") || strings.HasPrefix(media, "image/") || media == "application/font-woff" || media == "application/font-woff2" {
		return nil
	}
	return errors.New("holds a data: address that is neither a font nor an image")
}

// isASCIILetter reports whether c is a letter of the ASCII alphabet.
func isASCIILetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// hexValue returns the value of a hexadecimal digit.
func hexValue(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	default:
		return 0, false
	}
}
