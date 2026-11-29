package services

import (
	"encoding/xml"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
)

const (
	iconsDir     = "icons"
	iconSuffix   = ".svg"
	iconOpening  = "<svg "
	iconClass    = "lw-icon" // the hook a stylesheet and a theme reach an icon by
	iconSizeNone = ""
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

// Icon returns the drawing of the name as markup to print inline, marked with the icon's hook, its name and,
// where one is given, its size. It fails on a name the pack does not have and on a size that is none.
func (i *Icons) Icon(name, size string) (template.HTML, error) {
	drawing, ok := i.drawings[name]
	if !ok {
		return "", fmt.Errorf("no icon named %q", name)
	}
	attributes := `class="` + iconClass + `" data-icon="` + name + `" aria-hidden="true" focusable="false" `
	switch size {
	case iconSizeNone:
	case "sm", "lg":
		attributes += `data-size="` + size + `" `
	default:
		return "", fmt.Errorf("the icon %q: %q is no size", name, size)
	}
	// The drawing was checked when the pack was read, and the name is one of the pack's own file names.
	return template.HTML(iconOpening + attributes + drawing), nil // #nosec G203 -- a checked drawing of the pack, never a request's text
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
