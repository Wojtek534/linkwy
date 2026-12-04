package services

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// SVGMaxBytes is the most a drawing may hold.
	SVGMaxBytes = 256 << 10

	svgNamespace   = "http://www.w3.org/2000/svg"
	svgRoot        = "svg"
	svgTitle       = "title"
	svgMaxDepth    = 32
	svgMaxElements = 5000
	svgAttrID      = "id"
	svgAttrXMLNS   = "xmlns"
)

// ErrSVG is what every refusal of CleanSVG wraps.
var ErrSVG = errors.New("the drawing is refused")

// svgElements are the elements a drawing is made of: shapes, their groups, gradients and a title. Whatever
// else a file holds — a script, a style, a foreignObject, a use, an image, a link — is left out with all
// it holds.
var svgElements = map[string]bool{
	"svg": true, "g": true, "path": true, "rect": true, "circle": true, "ellipse": true, "line": true,
	"polyline": true, "polygon": true, "defs": true, "linearGradient": true, "radialGradient": true,
	"stop": true, "title": true,
}

// svgAttributes are the attributes that say how a shape is drawn. An attribute that is not here is left
// out: every event handler, every href, every style and class among them.
var svgAttributes = map[string]bool{
	"xmlns": true, "viewBox": true, "width": true, "height": true, "preserveAspectRatio": true,
	"d": true, "points": true, "x": true, "y": true, "x1": true, "y1": true, "x2": true, "y2": true,
	"cx": true, "cy": true, "r": true, "rx": true, "ry": true, "fx": true, "fy": true, "transform": true,
	"fill": true, "fill-opacity": true, "fill-rule": true, "clip-rule": true, "opacity": true,
	"stroke": true, "stroke-width": true, "stroke-linecap": true, "stroke-linejoin": true,
	"stroke-miterlimit": true, "stroke-dasharray": true, "stroke-dashoffset": true, "stroke-opacity": true,
	"id": true, "offset": true, "stop-color": true, "stop-opacity": true, "gradientUnits": true,
	"gradientTransform": true, "spreadMethod": true,
}

// svgReference is the one address a drawing's attribute may name: a gradient of the same drawing.
var svgReference = regexp.MustCompile(`^url\(\s*#([A-Za-z][A-Za-z0-9_-]*)\s*\)$`)

// svgName is what an id of a drawing may be.
var svgName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

// CleanSVG returns a drawing with nothing in it but shapes: the elements and the attributes of two fixed
// lists are kept, in their order, and everything else is left out — a script, a style, a foreignObject, a
// use, an image and a link with all they hold; every attribute that handles an event, names an address or
// carries a style; every comment and every text outside a title. An attribute may name only a gradient of
// the drawing itself, as url(#id). Each id, and each such reference, is given the prefix, so that two
// drawings printed into one page share no id; the prefix is letters, digits and hyphens. It refuses what is
// no drawing at all: a file past its limits, one that is not well-formed XML, one with a document type or
// an entity of its own, one whose root is no <svg>.
func CleanSVG(source []byte, prefix string) (string, error) {
	switch {
	case len(source) > SVGMaxBytes:
		return "", fmt.Errorf("%w: it holds more than %d KB", ErrSVG, SVGMaxBytes>>10)
	case !utf8.Valid(source):
		return "", fmt.Errorf("%w: it is not UTF-8 text", ErrSVG)
	case prefix != "" && !svgName.MatchString(prefix):
		return "", fmt.Errorf("%w: its prefix %q is no name", ErrSVG, prefix)
	}
	decoder := xml.NewDecoder(bytes.NewReader(source))
	decoder.Strict = true
	decoder.Entity = nil // only XML's own five entities are read; any other fails the file
	var (
		out      strings.Builder
		open     []string // the kept elements that are open, innermost last
		skipping int      // how deep the reader stands inside an element that is left out
		elements int
		rooted   bool
		closed   bool
	)
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", fmt.Errorf("%w: it is not well-formed XML: %w", ErrSVG, err)
		}
		switch t := token.(type) {
		case xml.Directive:
			return "", fmt.Errorf("%w: it declares a document type or an entity", ErrSVG)
		case xml.StartElement:
			elements++
			if elements > svgMaxElements || len(open)+skipping >= svgMaxDepth {
				return "", fmt.Errorf("%w: it holds more elements, or deeper ones, than a drawing has", ErrSVG)
			}
			if skipping > 0 {
				skipping++
				continue
			}
			name := t.Name.Local
			foreign := t.Name.Space != "" && t.Name.Space != svgNamespace
			if !rooted {
				if closed || name != svgRoot || foreign {
					return "", fmt.Errorf("%w: it does not open on one <svg> element", ErrSVG)
				}
				rooted = true
			} else if len(open) == 0 {
				return "", fmt.Errorf("%w: it holds more than one element at its top", ErrSVG)
			}
			if foreign || !svgElements[name] || (name == svgRoot && len(open) > 0) {
				skipping = 1
				continue
			}
			out.WriteString("<" + name)
			writeSVGAttributes(&out, t.Attr, prefix, len(open) == 0)
			out.WriteString(">")
			open = append(open, name)
		case xml.EndElement:
			if skipping > 0 {
				skipping--
				continue
			}
			name := open[len(open)-1]
			open = open[:len(open)-1]
			out.WriteString("</" + name + ">")
			if len(open) == 0 {
				closed = true
			}
		case xml.CharData:
			// Words stand in a title alone; everywhere else a drawing has none.
			if skipping == 0 && len(open) > 0 && open[len(open)-1] == svgTitle {
				_ = xml.EscapeText(&out, t) // a strings.Builder never fails a write
			}
		case xml.Comment, xml.ProcInst:
			// Neither draws anything.
		}
	}
	if !rooted || !closed {
		return "", fmt.Errorf("%w: it does not open on one <svg> element", ErrSVG)
	}
	return out.String(), nil
}

// writeSVGAttributes writes the attributes of the list that an element carries, in their order, each with
// a value that names nothing outside the drawing. The root is given the SVG namespace where it has none.
func writeSVGAttributes(out *strings.Builder, attributes []xml.Attr, prefix string, root bool) {
	named := false
	for _, attribute := range attributes {
		name, value := attribute.Name.Local, strings.TrimSpace(attribute.Value)
		// An attribute of another namespace — xlink:href, xml:base — is none of the list's. The namespace
		// declaration itself reads as an attribute named xmlns with no namespace, or of the xmlns space.
		declaration := attribute.Name.Space == "" && name == svgAttrXMLNS
		if attribute.Name.Space != "" || !svgAttributes[name] || strings.ContainsFunc(value, unicode.IsControl) {
			continue
		}
		switch {
		case declaration:
			if !root || value != svgNamespace {
				continue
			}
			named = true
		case name == svgAttrID:
			if !svgName.MatchString(value) {
				continue
			}
			value = prefix + value
		case strings.Contains(strings.ToLower(value), "url("):
			reference := svgReference.FindStringSubmatch(value)
			if reference == nil {
				continue
			}
			value = "url(#" + prefix + reference[1] + ")"
		case strings.ContainsAny(value, `\<>`) || strings.Contains(strings.ToLower(value), "javascript:") || strings.Contains(value, "&"):
			continue
		}
		out.WriteString(" " + name + `="`)
		_ = xml.EscapeText(out, []byte(value)) // a strings.Builder never fails a write
		out.WriteString(`"`)
	}
	if root && !named {
		out.WriteString(` ` + svgAttrXMLNS + `="` + svgNamespace + `"`)
	}
}
