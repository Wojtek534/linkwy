package services

import (
	"encoding/xml"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	iconsDir     = "icons"
	iconSuffix   = ".svg"
	iconOpening  = "<svg "
	iconClass    = "lw-icon" // the hook a stylesheet and a theme reach an icon by
	iconSizeNone = ""
	// emojiMax is the most bytes one emoji holds: a family of four joined, with its marks.
	emojiMax = 40
)

// BuiltInIconPack is the pack every Linkwy carries, and the one a missing icon of another pack falls back to.
const BuiltInIconPack = "linkwy"

// Icons holds the drawings of one icon pack, each ready to be printed inline in a page.
type Icons struct {
	drawings map[string]string // a drawing by its name, without the opening of its <svg> element
	names    []string
}

// NewIcons reads the pack from files, where it stands in icons/{pack}, one drawing a file. It fails on a file
// that is no plain drawing, so nothing a browser would run is ever printed into a page.
func NewIcons(files fs.FS, pack string) (*Icons, error) {
	dir := path.Join(iconsDir, pack)
	entries, err := fs.ReadDir(files, dir)
	if err != nil {
		return nil, fmt.Errorf("listing the icon pack %s: %w", pack, err)
	}
	icons := &Icons{drawings: make(map[string]string, len(entries))}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), iconSuffix) {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), iconSuffix)
		content, err := fs.ReadFile(files, path.Join(dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("reading the icon %s: %w", name, err)
		}
		drawing := strings.TrimSpace(string(content))
		if err := checkDrawing(drawing); err != nil {
			return nil, fmt.Errorf("the icon %s: %w", name, err)
		}
		icons.drawings[name] = strings.TrimPrefix(drawing, iconOpening)
		icons.names = append(icons.names, name)
	}
	if len(icons.names) == 0 {
		return nil, fmt.Errorf("the icon pack %s holds no drawing", pack)
	}
	slices.Sort(icons.names)
	return icons, nil
}

// Names returns the name of every icon of the pack, in the alphabet's order.
func (i *Icons) Names() []string {
	return slices.Clone(i.names)
}

// Has reports whether the set holds a drawing of that name.
func (i *Icons) Has(name string) bool {
	_, ok := i.drawings[name]
	return ok
}

// Over returns a new set: this one, with each drawing of over in the place of the one of its name, and each
// drawing of extra added where no drawing has its name. Every drawing given was cleaned by CleanSVG. It is
// how an icon pack in use is laid over Linkwy's own, with the other installed packs' drawings behind them.
func (i *Icons) Over(over, extra map[string]string) *Icons {
	set := &Icons{drawings: make(map[string]string, len(i.drawings)+len(over)+len(extra))}
	for name, drawing := range extra {
		set.put(name, drawing)
	}
	maps.Copy(set.drawings, i.drawings)
	for name, drawing := range over {
		set.put(name, drawing)
	}
	for name := range set.drawings {
		set.names = append(set.names, name)
	}
	slices.Sort(set.names)
	return set
}

// put keeps a cleaned drawing under its name, where the name is one an icon can have.
func (i *Icons) put(name, drawing string) {
	if IsIconName(name) && strings.HasPrefix(drawing, iconOpening) {
		i.drawings[name] = strings.TrimPrefix(drawing, iconOpening)
	}
}

// IsIconName reports whether name can be a drawing's: ASCII letters and digits with hyphens, underscores
// and dots between them, as a file is named. An object's icon that is no such name is an emoji.
func IsIconName(name string) bool {
	if name == "" || len(name) > 150 {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
		default:
			return false
		}
	}
	return true
}

// ErrIconChoice is what a refused icon of an object wraps.
var ErrIconChoice = errors.New("the icon is refused")

// IconChoice returns the icon an object keeps from what an icon picker sent: the emoji where one was
// typed, and otherwise the drawing's name, which may be empty — the object then shows its kind's icon. It
// fails with ErrIconChoice on a name no drawing can have and on an emoji that is text: one with a letter or
// a digit of ASCII, a space, a control or markup's own marks, or longer than one emoji is.
func IconChoice(drawing, emoji string) (string, error) {
	emoji = strings.TrimSpace(emoji)
	if emoji == "" {
		if drawing != "" && !IsIconName(drawing) {
			return "", fmt.Errorf("%w: %q is no drawing's name", ErrIconChoice, drawing)
		}
		return drawing, nil
	}
	if len(emoji) > emojiMax || !utf8.ValidString(emoji) {
		return "", fmt.Errorf("%w: an emoji is one sign", ErrIconChoice)
	}
	for _, r := range emoji {
		if r < 0x80 || unicode.IsSpace(r) || unicode.IsControl(r) || unicode.IsLetter(r) {
			return "", fmt.Errorf("%w: an emoji is one sign, not text", ErrIconChoice)
		}
	}
	return emoji, nil
}

// Icon returns the drawing of the name as markup to print inline, marked with the icon's hook, its name and,
// where one is given, its size. A name that is no drawing's name — an object's emoji — is printed as text
// in the icon's box. It fails on a name the set does not have and on a size that is none.
func (i *Icons) Icon(name, size string) (template.HTML, error) {
	attributes := `class="` + iconClass + `" `
	switch size {
	case iconSizeNone:
	case "sm", "lg":
		attributes += `data-size="` + size + `" `
	default:
		return "", fmt.Errorf("the icon %q: %q is no size", name, size)
	}
	if !IsIconName(name) {
		if name == "" || len(name) > emojiMax || !utf8.ValidString(name) {
			return "", fmt.Errorf("no icon named %q", name)
		}
		// The emoji is escaped as any text is: it is a user's own word.
		return template.HTML(`<span ` + attributes + `data-emoji aria-hidden="true">` + template.HTMLEscapeString(name) + `</span>`), nil // #nosec G203 -- escaped text in fixed markup
	}
	drawing, ok := i.drawings[name]
	if !ok {
		return "", fmt.Errorf("no icon named %q", name)
	}
	attributes += `data-icon="` + name + `" aria-hidden="true" focusable="false" `
	// The drawing was checked when the pack was read, or cleaned when it was loaded, and the name is letters,
	// digits, hyphens, underscores and dots alone.
	return template.HTML(iconOpening + attributes + drawing), nil // #nosec G203 -- a checked drawing of a pack, never a request's text
}

// The elements a drawing is made of, and the attributes that would make a browser load or run something.
var (
	drawingElements = []string{"svg", "g", "path", "circle", "ellipse", "line", "polygon", "polyline", "rect"}
	drawingRefused  = []string{"href", "style", "src", "class", "id"}
)

// checkDrawing reports why the markup is not a plain drawing: one <svg> element that holds shapes alone, with
// no script, no link, no style and nothing a browser would act on.
func checkDrawing(drawing string) error {
	if !strings.HasPrefix(drawing, iconOpening) {
		return errors.New("it does not open on an <svg> element")
	}
	decoder := xml.NewDecoder(strings.NewReader(drawing))
	depth, elements := 0, 0
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("it is not well formed: %w", err)
		}
		switch t := token.(type) {
		case xml.StartElement:
			if depth == 0 && elements > 0 {
				return errors.New("it holds more than one element")
			}
			if (depth == 0) != (t.Name.Local == "svg") || !slices.Contains(drawingElements, t.Name.Local) {
				return fmt.Errorf("it holds a <%s> element", t.Name.Local)
			}
			for _, attribute := range t.Attr {
				name := strings.ToLower(attribute.Name.Local)
				if strings.HasPrefix(name, "on") || slices.Contains(drawingRefused, name) {
					return fmt.Errorf("its <%s> carries the attribute %s", t.Name.Local, name)
				}
			}
			depth++
			elements++
		case xml.EndElement:
			depth--
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				return errors.New("it holds text")
			}
		case xml.Comment:
		default:
			return errors.New("it holds what is no element")
		}
	}
	return nil
}
