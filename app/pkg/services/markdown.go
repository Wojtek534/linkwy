package services

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// MarkdownHeading is one safe, document-local heading in the reading rail.
type MarkdownHeading struct{ ID, Label string }

// RenderedMarkdown is sanitized HTML, the heading list and estimated reading minutes.
type RenderedMarkdown struct {
	HTML     template.HTML
	Headings []MarkdownHeading
	Minutes  int
}

type escapedHTML struct{}

// RegisterFuncs renders raw HTML as visible text rather than allowing it through the Markdown renderer.
func (r *escapedHTML) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindRawHTML, r.render)
	reg.Register(ast.KindHTMLBlock, r.render)
}

func (r *escapedHTML) render(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	var raw []byte
	switch n := node.(type) {
	case *ast.RawHTML:
		raw = n.Segments.Value(source)
	case *ast.HTMLBlock:
		raw = append(raw, n.Lines().Value(source)...)
		if n.HasClosure() {
			raw = append(raw, n.ClosureLine.Value(source)...)
		}
	}
	if _, err := w.WriteString(html.EscapeString(string(raw))); err != nil {
		return ast.WalkStop, fmt.Errorf("escaping Markdown HTML: %w", err)
	}
	return ast.WalkSkipChildren, nil
}

func markdownWords(node ast.Node, source []byte) string {
	var words strings.Builder
	var visit func(ast.Node)
	visit = func(n ast.Node) {
		switch n := n.(type) {
		case *ast.Text:
			words.Write(n.Segment.Value(source))
		case *ast.String:
			words.Write(n.Value)
		case *ast.AutoLink:
			words.Write(n.Label(source))
		}
		for child := n.FirstChild(); child != nil; child = child.NextSibling() {
			visit(child)
		}
	}
	visit(node)
	return words.String()
}

// RenderMarkdown parses GitHub Markdown with raw HTML escaped, replaces images with links, and sanitizes
// the rendered output before crossing the template.HTML boundary. It loads no remote resource.
func RenderMarkdown(source string) (*RenderedMarkdown, error) {
	input := []byte(source)
	md := goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(&escapedHTML{}, 0))))
	document := md.Parser().Parse(text.NewReader(input))
	result := &RenderedMarkdown{Minutes: max(1, (len(strings.Fields(source))+199)/200)}
	var images []*ast.Image
	if err := ast.Walk(document, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if heading, ok := node.(*ast.Heading); ok {
			id := fmt.Sprintf("note-section-%d", len(result.Headings)+1)
			result.Headings = append(result.Headings, MarkdownHeading{ID: id, Label: markdownWords(heading, input)})
			heading.Level = min(heading.Level+1, 6)
			heading.SetAttributeString("id", id)
		}
		if image, ok := node.(*ast.Image); ok {
			images = append(images, image)
		}
		return ast.WalkContinue, nil
	}); err != nil {
		return nil, fmt.Errorf("reading Markdown structure: %w", err)
	}
	for _, image := range images {
		label := "Open image"
		if alt := markdownWords(image, input); alt != "" {
			label += " — " + alt
		}
		link := ast.NewLink()
		link.Destination = image.Destination
		link.AppendChild(link, ast.NewString([]byte(label)))
		image.Parent().ReplaceChild(image.Parent(), image, link)
	}
	var rendered bytes.Buffer
	if err := md.Renderer().Render(&rendered, input, document); err != nil {
		return nil, fmt.Errorf("rendering Markdown: %w", err)
	}
	policy := bluemonday.UGCPolicy()
	policy.AllowElements("input")
	policy.AllowAttrs("type").Matching(regexp.MustCompile(`^checkbox$`)).OnElements("input")
	policy.AllowAttrs("disabled", "checked").OnElements("input")
	policy.AllowAttrs("id").OnElements("h2", "h3", "h4", "h5", "h6")
	safe := policy.SanitizeBytes(rendered.Bytes())
	// #nosec G203 -- only goldmark output with escaped raw HTML, sanitized by the allow-list above, reaches this boundary.
	result.HTML = template.HTML(safe)
	return result, nil
}
